


DROP DATABASE IF EXISTS go_react_dashboard;


CREATE DATABASE go_react_dashboard;
USE go_react_dashboard;



-- Physicians
CREATE TABLE physicians (
  id INT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(255) NOT NULL
) ENGINE=InnoDB;

-- Patients
CREATE TABLE patients (
  id INT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(255) NOT NULL
) ENGINE=InnoDB;

-- Drugs
CREATE TABLE drugs (
  id INT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(255) NOT NULL UNIQUE
) ENGINE=InnoDB;

-- Physician-Patient relationships
CREATE TABLE physician_patients (
  physician_id INT NOT NULL,
  patient_id INT NOT NULL,
  PRIMARY KEY (physician_id, patient_id),
  CONSTRAINT fk_physician FOREIGN KEY (physician_id) REFERENCES physicians(id) ON DELETE CASCADE,
  CONSTRAINT fk_patient FOREIGN KEY (patient_id) REFERENCES patients(id) ON DELETE CASCADE
) ENGINE=InnoDB;

-- Prescriptions
CREATE TABLE prescriptions (
  id INT AUTO_INCREMENT PRIMARY KEY,
  patient_id INT NOT NULL,
  physician_id INT NOT NULL,
  drug_id INT NOT NULL,
  quantity INT NOT NULL,
  sig VARCHAR(255) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT fk_prescription_patient FOREIGN KEY (patient_id) REFERENCES patients(id),
  CONSTRAINT fk_prescription_physician FOREIGN KEY (physician_id) REFERENCES physicians(id),
  CONSTRAINT fk_prescription_drug FOREIGN KEY (drug_id) REFERENCES drugs(id)
) ENGINE=InnoDB;



-- Physicians
INSERT INTO physicians (name) VALUES 
('Dr. Alice'), 
('Dr. Bob');

-- Patients
INSERT INTO patients (name) VALUES
('Patient One'),
('Patient Two'),
('Patient Three');

-- Drugs
INSERT INTO drugs (name) VALUES
('Aspirin'),
('Amoxicillin'),
('Metformin'),
('Lisinopril');


INSERT INTO physician_patients (physician_id, patient_id) VALUES
(1, 1),
(1, 2),
(2, 3);


INSERT INTO prescriptions (patient_id, physician_id, drug_id, quantity, sig, created_at) VALUES
(1, 1, 1, 10, '1 tab qd', NOW() - INTERVAL 10 DAY),
(2, 1, 2, 20, '1 tab bid', NOW() - INTERVAL 7 DAY),
(1, 1, 2, 5, '1 tab qd', NOW() - INTERVAL 5 DAY),
(3, 2, 3, 30, '2 tab qd', NOW() - INTERVAL 2 DAY),
(1, 1, 1, 15, '1 tab bid', NOW() - INTERVAL 1 DAY);

SELECT DATABASE() AS current_database;
SELECT * FROM physicians;
SELECT * FROM patients;
SELECT * FROM drugs;
SELECT * FROM physician_patients;
SELECT * FROM prescriptions;
