package store

import (
	"fmt"
	"sync"

	"firehose/internal/domain"
)

// MemoryStore 基于内存的并发安全存储实现。
type MemoryStore struct {
	mu               sync.RWMutex
	hoses            map[string]*domain.Hose
	testRecords      map[string][]*domain.PressureTestRecord
	assignmentRecords map[string][]*domain.AssignmentRecord
	seq              int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		hoses:             make(map[string]*domain.Hose),
		testRecords:       make(map[string][]*domain.PressureTestRecord),
		assignmentRecords: make(map[string][]*domain.AssignmentRecord),
		seq:               0,
	}
}

func (s *MemoryStore) nextID(prefix string) string {
	s.seq++
	return fmt.Sprintf("%s-%d", prefix, s.seq)
}

func (s *MemoryStore) CreateHose(hose *domain.Hose) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 检查序列号唯一性
	for _, existing := range s.hoses {
		if existing.SerialNumber == hose.SerialNumber {
			return domain.ErrHoseAlreadyExists
		}
	}
	if hose.ID == "" {
		hose.ID = s.nextID("hose")
	}
	s.hoses[hose.ID] = hose
	return nil
}

func (s *MemoryStore) GetHose(id string) (*domain.Hose, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	h, ok := s.hoses[id]
	if !ok {
		return nil, domain.ErrHoseNotFound
	}
	// 返回副本，避免外部修改
	cp := *h
	return &cp, nil
}

func (s *MemoryStore) ListHoses(stationID string, status domain.HoseStatus) []*domain.Hose {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*domain.Hose, 0, len(s.hoses))
	for _, h := range s.hoses {
		if stationID != "" && h.StationID != stationID {
			continue
		}
		if status != "" && h.Status != status {
			continue
		}
		cp := *h
		result = append(result, &cp)
	}
	return result
}

func (s *MemoryStore) UpdateHose(hose *domain.Hose) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.hoses[hose.ID]; !ok {
		return domain.ErrHoseNotFound
	}
	s.hoses[hose.ID] = hose
	return nil
}

func (s *MemoryStore) DeleteHose(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.hoses[id]; !ok {
		return domain.ErrHoseNotFound
	}
	delete(s.hoses, id)
	return nil
}

func (s *MemoryStore) AddTestRecord(record *domain.PressureTestRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.hoses[record.HoseID]; !ok {
		return domain.ErrHoseNotFound
	}
	if record.ID == "" {
		record.ID = s.nextID("test")
	}
	s.testRecords[record.HoseID] = append(s.testRecords[record.HoseID], record)
	return nil
}

func (s *MemoryStore) ListTestRecords(hoseID string) []*domain.PressureTestRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	records := s.testRecords[hoseID]
	result := make([]*domain.PressureTestRecord, len(records))
	for i, r := range records {
		cp := *r
		result[i] = &cp
	}
	return result
}

func (s *MemoryStore) AddAssignmentRecord(record *domain.AssignmentRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.hoses[record.HoseID]; !ok {
		return domain.ErrHoseNotFound
	}
	if record.ID == "" {
		record.ID = s.nextID("assign")
	}
	s.assignmentRecords[record.HoseID] = append(s.assignmentRecords[record.HoseID], record)
	return nil
}

func (s *MemoryStore) UpdateAssignmentRecord(record *domain.AssignmentRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	list, ok := s.assignmentRecords[record.HoseID]
	if !ok {
		return fmt.Errorf("配发记录不存在")
	}
	for i, r := range list {
		if r.ID == record.ID {
			list[i] = record
			return nil
		}
	}
	return fmt.Errorf("配发记录不存在")
}

func (s *MemoryStore) ListAssignmentRecords(hoseID string) []*domain.AssignmentRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var all []*domain.AssignmentRecord
	if hoseID == "" {
		for _, list := range s.assignmentRecords {
			all = append(all, list...)
		}
	} else {
		all = s.assignmentRecords[hoseID]
	}
	result := make([]*domain.AssignmentRecord, len(all))
	for i, r := range all {
		cp := *r
		result[i] = &cp
	}
	return result
}
