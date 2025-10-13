package main

import (
	
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"
)

// Service holds the store
type Service struct {
	store Store
}

// NewService creates a new service
func NewService(s Store) *Service {
	return &Service{store: s}
}

// getRoleAndUserID extracts role and userID from headers
func getRoleAndUserID(r *http.Request) (role string, userID int, err error) {
	role = r.Header.Get("X-Role")
	if role == "" {
		return "", 0, &APIError{Message: "missing X-Role header", Status: http.StatusBadRequest}
	}
	idStr := r.Header.Get("X-User-ID")
	if idStr == "" {
		return "", 0, &APIError{Message: "missing X-User-ID header", Status: http.StatusBadRequest}
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return "", 0, &APIError{Message: "invalid X-User-ID", Status: http.StatusBadRequest}
	}
	return role, id, nil
}

// APIError represents a JSON error response
type APIError struct {
	Message string `json:"error"`
	Status  int    `json:"-"`
}

func (e *APIError) Error() string {
	return e.Message
}

// sendJSON writes a JSON response
func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// sendError writes a JSON error response
func sendError(w http.ResponseWriter, err error) {
	if apiErr, ok := err.(*APIError); ok {
		sendJSON(w, apiErr.Status, map[string]string{"error": apiErr.Message})
	} else {
		log.Println("Internal server error:", err)
		sendJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}
}

// CreatePrescriptionHandler handles creating prescriptions
func (s *Service) CreatePrescriptionHandler(w http.ResponseWriter, r *http.Request) {
	role, userID, err := getRoleAndUserID(r)
	if err != nil {
		sendError(w, err)
		return
	}

	if role == "patient" {
		sendError(w, &APIError{Message: "patients cannot create prescriptions", Status: http.StatusForbidden})
		return
	}

	var in struct {
		PatientID   int    `json:"patient_id"`
		PhysicianID int    `json:"physician_id"`
		DrugID      int    `json:"drug_id"`
		Quantity    int    `json:"quantity"`
		Sig         string `json:"sig"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		sendError(w, &APIError{Message: "invalid json body", Status: http.StatusBadRequest})
		return
	}

	if in.PatientID == 0 || in.PhysicianID == 0 || in.DrugID == 0 || in.Quantity <= 0 || in.Sig == "" {
		sendError(w, &APIError{Message: "missing or invalid fields", Status: http.StatusBadRequest})
		return
	}

	if role == "physician" {
		if in.PhysicianID != userID {
			sendError(w, &APIError{Message: "physician may only create on behalf of themselves", Status: http.StatusForbidden})
			return
		}
		ok, err := s.store.IsPhysicianOfPatient(r.Context(), userID, in.PatientID)
		if err != nil {
			sendError(w, err)
			return
		}
		if !ok {
			sendError(w, &APIError{Message: "physician is not linked to that patient", Status: http.StatusForbidden})
			return
		}
	}

	p := Prescription{
		PatientID:   in.PatientID,
		PhysicianID: in.PhysicianID,
		DrugID:      in.DrugID,
		Quantity:    in.Quantity,
		Sig:         in.Sig,
	}

	id, err := s.store.CreatePrescription(r.Context(), p)
	if err != nil {
		sendError(w, err)
		return
	}

	sendJSON(w, http.StatusCreated, map[string]interface{}{"id": id})
}

// parseDate parses YYYY-MM-DD
func parseDate(q string) (time.Time, error) {
	return time.Parse("2006-01-02", q)
}

// TopDrugsHandler returns top prescribed drugs
func (s *Service) TopDrugsHandler(w http.ResponseWriter, r *http.Request) {
	role, userID, err := getRoleAndUserID(r)
	if err != nil {
		sendError(w, err)
		return
	}

	q := r.URL.Query()
	fromStr := q.Get("from")
	toStr := q.Get("to")
	limitStr := q.Get("limit")

	if fromStr == "" || toStr == "" {
		sendError(w, &APIError{Message: "from and to query params required (YYYY-MM-DD)", Status: http.StatusBadRequest})
		return
	}

	from, err := parseDate(fromStr)
	if err != nil {
		sendError(w, &APIError{Message: "invalid from date", Status: http.StatusBadRequest})
		return
	}

	to, err := parseDate(toStr)
	if err != nil {
		sendError(w, &APIError{Message: "invalid to date", Status: http.StatusBadRequest})
		return
	}

	limit := 10
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	scope := QueryScope{Role: role, UserID: userID}
	res, err := s.store.TopDrugs(r.Context(), from, to.Add(24*time.Hour), limit, scope)
	if err != nil {
		log.Println("TopDrugsHandler error:", err)
		sendError(w, err)
		return
	}

	sendJSON(w, http.StatusOK, res)
}
