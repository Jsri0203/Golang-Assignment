CREATE DATABASE IF NOT EXISTS go_react_dashboard;
USE go_react_dashboard;

CREATE TABLE IF NOT EXISTS physicians (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS patients (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS physician_patients (
    physician_id INT NOT NULL,
    patient_id INT NOT NULL,
    PRIMARY KEY (physician_id, patient_id),
    CONSTRAINT fk_physician FOREIGN KEY (physician_id)
        REFERENCES physicians(id) ON DELETE CASCADE,
    CONSTRAINT fk_patient FOREIGN KEY (patient_id)
        REFERENCES patients(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS drugs (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS prescriptions (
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
