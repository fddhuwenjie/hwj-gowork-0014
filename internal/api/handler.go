package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"firehose/internal/domain"
	"firehose/internal/service"
)

// Handler 持有服务层引用。
type Handler struct {
	svc *service.HoseService
}

func NewHandler(svc *service.HoseService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/hoses", h.handleHosesCollection)
	mux.HandleFunc("/hoses/", h.handleHoseItem)
	mux.HandleFunc("/stations/", h.handleStationAvailableHoses)
}

// 处理 /hoses 集合
func (h *Handler) handleHosesCollection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.registerHose(w, r)
	case http.MethodGet:
		h.listHoses(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// 处理 /hoses/{id} 以及子路径
func (h *Handler) handleHoseItem(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/hoses/")
	parts := strings.Split(path, "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, http.StatusBadRequest, "missing hose id")
		return
	}
	hoseID := parts[0]

	if len(parts) == 1 {
		// GET /hoses/{id}
		if r.Method == http.MethodGet {
			h.getHose(w, r, hoseID)
			return
		}
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// 子路径操作
	switch parts[1] {
	case "tests":
		if r.Method == http.MethodPost && len(parts) == 2 {
			h.recordTest(w, r, hoseID)
			return
		}
	case "assign":
		if r.Method == http.MethodPost && len(parts) == 2 {
			h.assignHose(w, r, hoseID)
			return
		}
	case "return":
		if r.Method == http.MethodPost && len(parts) == 2 {
			h.returnHose(w, r, hoseID)
			return
		}
	}
	writeError(w, http.StatusNotFound, "not found")
}

// 处理 /stations/{stationID}/available-hoses
func (h *Handler) handleStationAvailableHoses(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/stations/")
	parts := strings.Split(path, "/")
	if len(parts) != 2 || parts[1] != "available-hoses" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	stationID := parts[0]
	hoses := h.svc.GetAvailableHosesForStation(stationID)
	writeJSON(w, http.StatusOK, hoses)
}

func (h *Handler) registerHose(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SerialNumber string `json:"serialNumber"`
		Model        string `json:"model"`
		StationID    string `json:"stationId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.SerialNumber == "" || req.StationID == "" {
		writeError(w, http.StatusBadRequest, "serialNumber and stationId are required")
		return
	}
	hose, err := h.svc.RegisterHose(req.SerialNumber, req.Model, req.StationID)
	if err != nil {
		if err == domain.ErrHoseAlreadyExists {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, hose)
}

func (h *Handler) listHoses(w http.ResponseWriter, r *http.Request) {
	stationID := r.URL.Query().Get("stationId")
	statusStr := r.URL.Query().Get("status")
	var status domain.HoseStatus
	if statusStr != "" {
		status = domain.HoseStatus(statusStr)
	}
	hoses := h.svc.ListHoses(stationID, status)
	writeJSON(w, http.StatusOK, hoses)
}

func (h *Handler) getHose(w http.ResponseWriter, r *http.Request, hoseID string) {
	hose, err := h.svc.GetHose(hoseID)
	if err != nil {
		if err == domain.ErrHoseNotFound {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, hose)
}

func (h *Handler) recordTest(w http.ResponseWriter, r *http.Request, hoseID string) {
	var req struct {
		Pressure float64           `json:"pressure"`
		Result   domain.TestResult `json:"result"`
		Notes    string            `json:"notes"`
		TestedBy string            `json:"testedBy"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Result != domain.TestResultPass && req.Result != domain.TestResultFail {
		writeError(w, http.StatusBadRequest, "result must be 'pass' or 'fail'")
		return
	}
	hose, err := h.svc.RecordTest(hoseID, req.Pressure, req.Result, req.Notes, req.TestedBy)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, hose)
}

func (h *Handler) assignHose(w http.ResponseWriter, r *http.Request, hoseID string) {
	var req struct {
		VehicleID string `json:"vehicleId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.VehicleID == "" {
		writeError(w, http.StatusBadRequest, "vehicleId is required")
		return
	}
	hose, err := h.svc.AssignToVehicle(hoseID, req.VehicleID)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, hose)
}

func (h *Handler) returnHose(w http.ResponseWriter, r *http.Request, hoseID string) {
	var req struct {
		VehicleID string                  `json:"vehicleId"`
		Condition domain.ReturnCondition  `json:"condition"`
		Notes     string                  `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.VehicleID == "" {
		writeError(w, http.StatusBadRequest, "vehicleId is required")
		return
	}
	if req.Condition != domain.ReturnConditionOK && req.Condition != domain.ReturnConditionDamaged {
		writeError(w, http.StatusBadRequest, "condition must be 'ok' or 'damaged'")
		return
	}
	hose, err := h.svc.ReturnFromVehicle(hoseID, req.VehicleID, req.Condition, req.Notes)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, hose)
}

func handleServiceError(w http.ResponseWriter, err error) {
	switch err {
	case domain.ErrHoseNotFound:
		writeError(w, http.StatusNotFound, err.Error())
	case domain.ErrHoseNotAvailable:
		writeError(w, http.StatusConflict, err.Error())
	case domain.ErrHoseAlreadyAssigned:
		writeError(w, http.StatusConflict, err.Error())
	case domain.ErrInvalidState:
		writeError(w, http.StatusConflict, err.Error())
	case domain.ErrInvalidTestResult:
		writeError(w, http.StatusBadRequest, err.Error())
	case domain.ErrInvalidReturnCondition:
		writeError(w, http.StatusBadRequest, err.Error())
	case domain.ErrVehicleEmpty:
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
