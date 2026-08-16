package store

import (
	"firehose/internal/domain"
)

// Store 定义水带及关联数据的存储接口。
type Store interface {
	// CreateHose 创建新水带，若序列号重复返回 ErrHoseAlreadyExists。
	CreateHose(hose *domain.Hose) error
	// GetHose 根据ID获取水带，不存在返回 ErrHoseNotFound。
	GetHose(id string) (*domain.Hose, error)
	// ListHoses 返回所有水带，可按站点和状态筛选（空字符串表示不筛选）。
	ListHoses(stationID string, status domain.HoseStatus) []*domain.Hose
	// UpdateHose 更新水带信息。
	UpdateHose(hose *domain.Hose) error
	// DeleteHose 删除水带（可选，本服务未使用）。
	DeleteHose(id string) error

	// AddTestRecord 添加试验记录。
	AddTestRecord(record *domain.PressureTestRecord) error
	// ListTestRecords 列出指定水带的试验记录。
	ListTestRecords(hoseID string) []*domain.PressureTestRecord

	// AddAssignmentRecord 添加配发记录。
	AddAssignmentRecord(record *domain.AssignmentRecord) error
	// UpdateAssignmentRecord 更新配发记录（如退回信息）。
	UpdateAssignmentRecord(record *domain.AssignmentRecord) error
	// ListAssignmentRecords 列出所有配发记录，可按水带ID筛选。
	ListAssignmentRecords(hoseID string) []*domain.AssignmentRecord
}
