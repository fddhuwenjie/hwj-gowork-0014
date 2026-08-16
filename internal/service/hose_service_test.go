package service

import (
	"sync"
	"testing"
	"time"

	"firehose/internal/domain"
	"firehose/internal/store"
)

// fakeClock 固定时钟
type fakeClock struct {
	t time.Time
}

func (f *fakeClock) Now() time.Time { return f.t }

func newTestService(now time.Time) (*HoseService, *store.MemoryStore) {
	mem := store.NewMemoryStore()
	c := &fakeClock{t: now}
	svc := NewHoseService(mem, c)
	return svc, mem
}

func TestRecordTestPassSetsValidity(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(now)

	hose, err := svc.RegisterHose("SN001", "ModelA", "Station1")
	if err != nil {
		t.Fatal(err)
	}
	if hose.Status != domain.HoseStatusUntested {
		t.Fatalf("初始状态应为 untested，实际 %s", hose.Status)
	}

	hose, err = svc.RecordTest(hose.ID, 1.6, domain.TestResultPass, "", "tester")
	if err != nil {
		t.Fatal(err)
	}
	if hose.Status != domain.HoseStatusAvailable {
		t.Fatalf("试验合格后应为 available，实际 %s", hose.Status)
	}
	if hose.LastTestDate == nil || !hose.LastTestDate.Equal(now) {
		t.Fatalf("LastTestDate 应为 %v", now)
	}
	expectedNext := now.Add(365 * 24 * time.Hour)
	if hose.NextTestDate == nil || !hose.NextTestDate.Equal(expectedNext) {
		t.Fatalf("NextTestDate 应为 %v", expectedNext)
	}
}

func TestExpiredHoseCannotBeAssigned(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(now)

	hose, _ := svc.RegisterHose("SN002", "ModelA", "Station1")
	svc.RecordTest(hose.ID, 1.6, domain.TestResultPass, "", "tester")

	// 将时钟拨到有效期之后
	svc.clock.(*fakeClock).t = now.Add(365*24*time.Hour + time.Hour)
	_, err := svc.AssignToVehicle(hose.ID, "Vehicle1")
	if err != domain.ErrHoseNotAvailable {
		t.Fatalf("过期水带不应可配发，错误应为 ErrHoseNotAvailable，实际 %v", err)
	}
}

func TestDuplicateAssignFails(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(now)

	hose, _ := svc.RegisterHose("SN003", "ModelA", "Station1")
	svc.RecordTest(hose.ID, 1.6, domain.TestResultPass, "", "tester")

	_, err := svc.AssignToVehicle(hose.ID, "Vehicle1")
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.AssignToVehicle(hose.ID, "Vehicle2")
	if err != domain.ErrHoseAlreadyAssigned {
		t.Fatalf("重复配发应返回 ErrHoseAlreadyAssigned，实际 %v", err)
	}
}

func TestReturnDamagedLocksMaintenance(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(now)

	hose, _ := svc.RegisterHose("SN004", "ModelA", "Station1")
	svc.RecordTest(hose.ID, 1.6, domain.TestResultPass, "", "tester")
	svc.AssignToVehicle(hose.ID, "Vehicle1")

	hose, err := svc.ReturnFromVehicle(hose.ID, "Vehicle1", domain.ReturnConditionDamaged, "破损")
	if err != nil {
		t.Fatal(err)
	}
	if hose.Status != domain.HoseStatusMaintenance {
		t.Fatalf("破损退回后应锁定为 maintenance，实际 %s", hose.Status)
	}
	if hose.AssignedVehicleID != nil {
		t.Fatalf("配发车辆ID应清空")
	}
}

func TestReturnOKClearsVehicleAndRecoversAvailable(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(now)

	hose, _ := svc.RegisterHose("SN011", "ModelA", "Station1")
	svc.RecordTest(hose.ID, 1.6, domain.TestResultPass, "", "tester")
	svc.AssignToVehicle(hose.ID, "Vehicle1")

	// 正常退回（仍在有效期内）应解除车辆关联并恢复为 available
	hose, err := svc.ReturnFromVehicle(hose.ID, "Vehicle1", domain.ReturnConditionOK, "")
	if err != nil {
		t.Fatal(err)
	}
	if hose.Status != domain.HoseStatusAvailable {
		t.Fatalf("正常退回应恢复为 available，实际 %s", hose.Status)
	}
	if hose.AssignedVehicleID != nil {
		t.Fatalf("正常退回应清空配发车辆ID")
	}

	// 解除关联后应重新出现在该站可配发列表中
	avail := svc.GetAvailableHosesForStation("Station1")
	found := false
	for _, h := range avail {
		if h.ID == hose.ID {
			found = true
		}
	}
	if !found {
		t.Fatalf("正常退回后水带应出现在可配发列表")
	}

	// 解除关联后应可重新配发给其他车辆
	if _, err := svc.AssignToVehicle(hose.ID, "Vehicle2"); err != nil {
		t.Fatalf("正常退回后应可重新配发，错误 %v", err)
	}
}

func TestMaintenanceMustRetestBeforeAvailable(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(now)

	hose, _ := svc.RegisterHose("SN005", "ModelA", "Station1")
	svc.RecordTest(hose.ID, 1.6, domain.TestResultPass, "", "tester")
	svc.AssignToVehicle(hose.ID, "Vehicle1")
	svc.ReturnFromVehicle(hose.ID, "Vehicle1", domain.ReturnConditionDamaged, "破损")

	// 维修后未重新试验，直接尝试配发应失败
	_, err := svc.AssignToVehicle(hose.ID, "Vehicle2")
	if err != domain.ErrHoseNotAvailable {
		t.Fatalf("维修后未重新试验不应可配发，实际 %v", err)
	}

	// 重新试验且合格后应变为 available
	hose, err = svc.RecordTest(hose.ID, 1.6, domain.TestResultPass, "", "tester")
	if err != nil {
		t.Fatal(err)
	}
	if hose.Status != domain.HoseStatusAvailable {
		t.Fatalf("重新试验合格后应为 available，实际 %s", hose.Status)
	}
	// 现在可以配发
	_, err = svc.AssignToVehicle(hose.ID, "Vehicle2")
	if err != nil {
		t.Fatalf("重新试验合格后应可配发，错误 %v", err)
	}
}

func TestAvailableHosesExcludesExpired(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(now)

	hose1, _ := svc.RegisterHose("SN006", "ModelA", "Station1")
	svc.RecordTest(hose1.ID, 1.6, domain.TestResultPass, "", "tester")

	hose2, _ := svc.RegisterHose("SN007", "ModelA", "Station1")
	svc.RecordTest(hose2.ID, 1.6, domain.TestResultPass, "", "tester")

	// 将第二个水带设为过期（拨快时钟）
	svc.clock.(*fakeClock).t = now.Add(365*24*time.Hour + time.Hour)
	avail := svc.GetAvailableHosesForStation("Station1")
	if len(avail) != 0 {
		t.Fatalf("所有水带都已过期，可配发列表应为空")
	}
}

func TestInvalidTestResultDoesNotCreateRecord(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, mem := newTestService(now)
	hose, _ := svc.RegisterHose("SN008", "ModelA", "Station1")

	if _, err := svc.RecordTest(hose.ID, 1.6, domain.TestResult("unknown"), "", "tester"); err != domain.ErrInvalidTestResult {
		t.Fatalf("无效试验结果应返回 ErrInvalidTestResult，实际 %v", err)
	}
	if records := mem.ListTestRecords(hose.ID); len(records) != 0 {
		t.Fatalf("无效试验不应留下记录，实际 %d 条", len(records))
	}
}

func TestInvalidReturnConditionDoesNotCloseAssignment(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(now)
	hose, _ := svc.RegisterHose("SN009", "ModelA", "Station1")
	_, _ = svc.RecordTest(hose.ID, 1.6, domain.TestResultPass, "", "tester")
	_, _ = svc.AssignToVehicle(hose.ID, "Vehicle1")

	if _, err := svc.ReturnFromVehicle(hose.ID, "Vehicle1", domain.ReturnCondition("unknown"), ""); err != domain.ErrInvalidReturnCondition {
		t.Fatalf("无效退回结果应返回 ErrInvalidReturnCondition，实际 %v", err)
	}
	if _, err := svc.ReturnFromVehicle(hose.ID, "Vehicle1", domain.ReturnConditionOK, ""); err != nil {
		t.Fatalf("无效请求不应关闭当前配发记录，后续正常退回应成功，实际 %v", err)
	}
}

func TestConcurrentAssignmentHasSingleWinner(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(now)
	hose, _ := svc.RegisterHose("SN010", "ModelA", "Station1")
	_, _ = svc.RecordTest(hose.ID, 1.6, domain.TestResultPass, "", "tester")

	start := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for _, vehicleID := range []string{"Vehicle1", "Vehicle2"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			<-start
			_, err := svc.AssignToVehicle(hose.ID, id)
			errs <- err
		}(vehicleID)
	}
	close(start)
	wg.Wait()
	close(errs)

	successes := 0
	for err := range errs {
		if err == nil {
			successes++
		} else if err != domain.ErrHoseAlreadyAssigned {
			t.Fatalf("竞争失败方应得到 ErrHoseAlreadyAssigned，实际 %v", err)
		}
	}
	if successes != 1 {
		t.Fatalf("并发配发应只有一个成功，实际 %d 个", successes)
	}
}
