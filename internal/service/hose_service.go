package service

import (
	"sync"
	"time"

	"firehose/internal/clock"
	"firehose/internal/domain"
	"firehose/internal/store"
)

// HoseService 消防水带核心业务逻辑。
type HoseService struct {
	store store.Store
	clock clock.Clock
	mu    sync.Mutex
	// testValidityDuration 试验合格后有效期时长，默认 1 年
	testValidityDuration time.Duration
}

// NewHoseService 创建服务实例。
func NewHoseService(s store.Store, c clock.Clock) *HoseService {
	return &HoseService{
		store:                s,
		clock:                c,
		testValidityDuration: 365 * 24 * time.Hour,
	}
}

// RegisterHose 登记新水带，初始状态为 untested。
func (s *HoseService) RegisterHose(serialNumber, model, stationID string) (*domain.Hose, error) {
	now := s.clock.Now().UTC()
	hose := &domain.Hose{
		SerialNumber:    serialNumber,
		Model:           model,
		StationID:       stationID,
		Status:          domain.HoseStatusUntested,
		ManufactureDate: now, // 简化：以登记时间作为制造日期
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	err := s.store.CreateHose(hose)
	if err != nil {
		return nil, err
	}
	return hose, nil
}

// RecordTest 记录压力试验结果。
// 合格：更新最近试验日期和下次试验日期；若原状态为 maintenance，则恢复为 available；否则若为 untested 或 available，保持 available（如果当前已配发则报错，但实际配发状态下不应试验）。
// 不合格：状态锁定为 maintenance。
func (s *HoseService) RecordTest(hoseID string, pressure float64, result domain.TestResult, notes, testedBy string) (*domain.Hose, error) {
	if result != domain.TestResultPass && result != domain.TestResultFail {
		return nil, domain.ErrInvalidTestResult
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	hose, err := s.store.GetHose(hoseID)
	if err != nil {
		return nil, err
	}
	if hose.Status == domain.HoseStatusAssigned {
		return nil, domain.ErrInvalidState
	}
	if hose.Status == domain.HoseStatusDecommissioned {
		return nil, domain.ErrInvalidState
	}

	now := s.clock.Now().UTC()
	record := &domain.PressureTestRecord{
		HoseID:    hoseID,
		TestDate:  now,
		Pressure:  pressure,
		Result:    result,
		Notes:     notes,
		TestedBy:  testedBy,
		CreatedAt: now,
	}
	if err := s.store.AddTestRecord(record); err != nil {
		return nil, err
	}

	hose.LastTestDate = &now
	switch result {
	case domain.TestResultPass:
		next := now.Add(s.testValidityDuration)
		hose.NextTestDate = &next
		if hose.Status == domain.HoseStatusMaintenance || hose.Status == domain.HoseStatusUntested {
			hose.Status = domain.HoseStatusAvailable
		}
		// 若当前状态为 available，保持；若为其他（assigned等已被拒绝），不变。
	case domain.TestResultFail:
		hose.Status = domain.HoseStatusMaintenance
		hose.NextTestDate = nil // 试验不合格，无有效期
	}
	hose.UpdatedAt = now
	if err := s.store.UpdateHose(hose); err != nil {
		return nil, err
	}
	return hose, nil
}

// AssignToVehicle 将水带配发给指定车辆。
// 要求水带状态为 available，且未过期，且未被其他车辆配发。
func (s *HoseService) AssignToVehicle(hoseID, vehicleID string) (*domain.Hose, error) {
	if vehicleID == "" {
		return nil, domain.ErrVehicleEmpty
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	hose, err := s.store.GetHose(hoseID)
	if err != nil {
		return nil, err
	}
	// 检查是否已配发
	if hose.AssignedVehicleID != nil && *hose.AssignedVehicleID != "" {
		return nil, domain.ErrHoseAlreadyAssigned
	}
	if hose.Status != domain.HoseStatusAvailable {
		return nil, domain.ErrHoseNotAvailable
	}
	// 检查有效期
	now := s.clock.Now().UTC()
	if hose.NextTestDate == nil || !now.Before(*hose.NextTestDate) {
		return nil, domain.ErrHoseNotAvailable
	}

	hose.Status = domain.HoseStatusAssigned
	vehicle := vehicleID
	hose.AssignedVehicleID = &vehicle
	hose.UpdatedAt = now
	if err := s.store.UpdateHose(hose); err != nil {
		return nil, err
	}

	// 添加配发记录
	assignRecord := &domain.AssignmentRecord{
		HoseID:     hoseID,
		VehicleID:  vehicleID,
		AssignedAt: now,
	}
	if err := s.store.AddAssignmentRecord(assignRecord); err != nil {
		// 回滚水带状态
		hose.Status = domain.HoseStatusAvailable
		hose.AssignedVehicleID = nil
		hose.UpdatedAt = now
		_ = s.store.UpdateHose(hose)
		return nil, err
	}
	return hose, nil
}

// ReturnFromVehicle 车辆退回水带并检查。
// condition 为 damaged 时锁定为 maintenance；否则若未过期且最近试验合格，恢复为 available。
func (s *HoseService) ReturnFromVehicle(hoseID, vehicleID string, condition domain.ReturnCondition, notes string) (*domain.Hose, error) {
	if condition != domain.ReturnConditionOK && condition != domain.ReturnConditionDamaged {
		return nil, domain.ErrInvalidReturnCondition
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	hose, err := s.store.GetHose(hoseID)
	if err != nil {
		return nil, err
	}
	if hose.Status != domain.HoseStatusAssigned {
		return nil, domain.ErrInvalidState
	}
	if hose.AssignedVehicleID == nil || *hose.AssignedVehicleID != vehicleID {
		return nil, domain.ErrInvalidState
	}

	now := s.clock.Now().UTC()
	// 更新配发记录
	assignments := s.store.ListAssignmentRecords(hoseID)
	var current *domain.AssignmentRecord
	for _, rec := range assignments {
		if rec.ReturnedAt == nil && rec.VehicleID == vehicleID {
			current = rec
			break
		}
	}
	if current == nil {
		return nil, domain.ErrInvalidState
	}
	current.ReturnedAt = &now
	current.ReturnCondition = &condition
	current.ReturnNotes = notes
	if err := s.store.UpdateAssignmentRecord(current); err != nil {
		return nil, err
	}

	// 退回即解除车辆关联：无论是否破损，水带已不再配发到该车辆，
	// 必须清空 AssignedVehicleID，否则详情仍会显示绑定在原车辆上，
	// 且维修后重新试验合格也无法重新配发（assign 会被残留的车辆ID误判为重复配发）。
	hose.AssignedVehicleID = nil

	// 更新水带状态
	switch condition {
	case domain.ReturnConditionDamaged:
		hose.Status = domain.HoseStatusMaintenance
		hose.NextTestDate = nil // 破损后需重新试验，清空有效期
	case domain.ReturnConditionOK:
		// 如果仍然在有效期内且最近试验合格，恢复为 available；否则保持不可用（但状态仍需检查）
		if hose.NextTestDate != nil && now.Before(*hose.NextTestDate) {
			hose.Status = domain.HoseStatusAvailable
		} else {
			hose.Status = domain.HoseStatusMaintenance // 过期视为不可用，需重新试验
			hose.NextTestDate = nil
		}
	}
	hose.UpdatedAt = now
	if err := s.store.UpdateHose(hose); err != nil {
		return nil, err
	}
	return hose, nil
}

// GetAvailableHosesForStation 返回某消防站当前可配发的水带列表。
func (s *HoseService) GetAvailableHosesForStation(stationID string) []*domain.Hose {
	all := s.store.ListHoses(stationID, domain.HoseStatusAvailable)
	now := s.clock.Now().UTC()
	available := make([]*domain.Hose, 0, len(all))
	for _, h := range all {
		if h.NextTestDate != nil && now.Before(*h.NextTestDate) && h.AssignedVehicleID == nil {
			available = append(available, h)
		}
	}
	return available
}

// GetHose 获取水带详情。
func (s *HoseService) GetHose(id string) (*domain.Hose, error) {
	return s.store.GetHose(id)
}

// ListHoses 列出水带，可按站点和状态过滤。
func (s *HoseService) ListHoses(stationID string, status domain.HoseStatus) []*domain.Hose {
	return s.store.ListHoses(stationID, status)
}
