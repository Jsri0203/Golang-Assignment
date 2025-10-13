package main

import "time"

// Prescription represents a prescription record
type Prescription struct {
	ID          int       `json:"id"`
	PatientID   int       `json:"patient_id"`
	PhysicianID int       `json:"physician_id"`
	DrugID      int       `json:"drug_id"`
	Quantity    int       `json:"quantity"`
	Sig         string    `json:"sig"`
	CreatedAt   time.Time `json:"created_at"`
}

// TopDrug represents aggregated prescription data
type TopDrug struct {
	DrugID   int    `json:"drug_id"`
	DrugName string `json:"drug_name"`
	Total    int    `json:"total"`
}

// QueryScope represents user scope for queries
type QueryScope struct {
	Role          string
	UserID        int
	PhysicianOnly bool
}

