package main

import (
	"context"
	"database/sql"
	"time"
)

// Store interface
type Store interface {
	CreatePrescription(ctx context.Context, p Prescription) (int, error)
	IsPhysicianOfPatient(ctx context.Context, physicianID, patientID int) (bool, error)
	TopDrugs(ctx context.Context, from, to time.Time, limit int, scope QueryScope) ([]TopDrug, error)
}

// SQLStore implements Store with MySQL
type SQLStore struct {
	db *sql.DB
}

func NewSQLStore(db *sql.DB) *SQLStore {
	return &SQLStore{db: db}
}

// CreatePrescription inserts a prescription and returns its ID
func (s *SQLStore) CreatePrescription(ctx context.Context, p Prescription) (int, error) {
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO prescriptions (patient_id, physician_id, drug_id, quantity, sig)
		VALUES (?,?,?,?,?)
	`, p.PatientID, p.PhysicianID, p.DrugID, p.Quantity, p.Sig)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	return int(id), err
}

// IsPhysicianOfPatient checks if a physician is linked to a patient
func (s *SQLStore) IsPhysicianOfPatient(ctx context.Context, physicianID, patientID int) (bool, error) {
	var exists int
	err := s.db.QueryRowContext(ctx, `
		SELECT 1 FROM physician_patients WHERE physician_id=? AND patient_id=?
	`, physicianID, patientID).Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// TopDrugs returns top prescribed drugs for the given scope and date range
func (s *SQLStore) TopDrugs(ctx context.Context, from, to time.Time, limit int, scope QueryScope) ([]TopDrug, error) {
	args := []interface{}{from, to}
	base := `
SELECT p.drug_id, d.name, SUM(p.quantity) as total
FROM prescriptions p
JOIN drugs d ON d.id = p.drug_id
WHERE p.created_at BETWEEN ? AND ?
`

	if scope.Role == "patient" {
		base += " AND p.patient_id = ?"
		args = append(args, scope.UserID)
	} else if scope.Role == "physician" {
		base += " AND p.physician_id = ?"
		args = append(args, scope.UserID)
	}

	base += " GROUP BY p.drug_id, d.name ORDER BY total DESC LIMIT ?"
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, base, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []TopDrug
	for rows.Next() {
		var t TopDrug
		if err := rows.Scan(&t.DrugID, &t.DrugName, &t.Total); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}
