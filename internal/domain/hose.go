package domain

import "time"

// HoseStatus 水带状态。
type HoseStatus string

const (
	// HoseStatusUntested 尚未进行过任何试验
	HoseStatusUntested HoseStatus = "untested"
	// HoseStatusAvailable 可用（试验合格且未过期）
	HoseStatusAvailable HoseStatus = "available"
	// HoseStatusAssigned 已配发到车辆
	HoseStatusAssigned HoseStatus = "assigned"
	// HoseStatusMaintenance 维修中（退回破损或试验不合格）
	HoseStatusMaintenance HoseStatus = "maintenance"
	// HoseStatusDecommissioned 报废
	HoseStatusDecommissioned HoseStatus = "decommissioned"
)

// Hose 消防水带实体。
type Hose struct {
	ID               string     `json:"id"`
	SerialNumber     string     `json:"serialNumber"`
	Model            string     `json:"model"`
	StationID        string     `json:"stationId"`
	Status           HoseStatus `json:"status"`
	ManufactureDate  time.Time  `json:"manufactureDate"`
	LastTestDate     *time.Time `json:"lastTestDate,omitempty"`
	NextTestDate     *time.Time `json:"nextTestDate,omitempty"`
	AssignedVehicleID *string   `json:"assignedVehicleId,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
}

// TestResult 试验结果。
type TestResult string

const (
	TestResultPass TestResult = "pass"
	TestResultFail TestResult = "fail"
)

// PressureTestRecord 压力试验记录。
type PressureTestRecord struct {
	ID          string     `json:"id"`
	HoseID      string     `json:"hoseId"`
	TestDate    time.Time  `json:"testDate"`
	Pressure    float64    `json:"pressure"` // 单位：MPa
	Result      TestResult `json:"result"`
	Notes       string     `json:"notes,omitempty"`
	TestedBy    string     `json:"testedBy"`
	CreatedAt   time.Time  `json:"createdAt"`
}

// ReturnCondition 退回检查结果。
type ReturnCondition string

const (
	ReturnConditionOK      ReturnCondition = "ok"
	ReturnConditionDamaged ReturnCondition = "damaged"
)

// AssignmentRecord 配发记录。
type AssignmentRecord struct {
	ID                string          `json:"id"`
	HoseID            string          `json:"hoseId"`
	VehicleID         string          `json:"vehicleId"`
	AssignedAt        time.Time       `json:"assignedAt"`
	ReturnedAt        *time.Time      `json:"returnedAt,omitempty"`
	ReturnCondition   *ReturnCondition `json:"returnCondition,omitempty"`
	ReturnNotes       string          `json:"returnNotes,omitempty"`
}
