CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS staffs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    hospital VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(username, hospital)
);

CREATE TABLE IF NOT EXISTS patients (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    first_name_th VARCHAR(255),
    middle_name_th VARCHAR(255),
    last_name_th VARCHAR(255), 
    first_name_en VARCHAR(255),
    middle_name_en VARCHAR(255),
    last_name_en VARCHAR(255),
    date_of_birth DATE,
    patient_hn VARCHAR(255),
    national_id VARCHAR(13),
    passport_id VARCHAR(255),
    phone_number VARCHAR(20),
    email VARCHAR(255),
    gender CHAR(1) CHECK (gender IN ('M', 'F')),
    hospital VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_patients_national_id ON patients(national_id);
CREATE INDEX IF NOT EXISTS idx_patients_passport_id ON patients(passport_id);
CREATE INDEX IF NOT EXISTS idx_patients_hospital ON patients(hospital);
CREATE INDEX IF NOT EXISTS idx_patients_name_en ON patients(first_name_en, last_name_en);
CREATE INDEX IF NOT EXISTS idx_patients_name_th ON patients(first_name_th, last_name_th);
CREATE INDEX IF NOT EXISTS idx_patients_phone ON patients(phone_number);
CREATE INDEX IF NOT EXISTS idx_patients_email ON patients(email);

INSERT INTO staffs (username, password_hash, hospital) VALUES 
('admin', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'Hospital A'),
('doctor1', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'Hospital A')
ON CONFLICT (username, hospital) DO NOTHING;

INSERT INTO patients (
    first_name_th, last_name_th, first_name_en, last_name_en, 
    date_of_birth, patient_hn, national_id, phone_number, email, gender, hospital
) VALUES 
('สมชาย', 'ใจดี', 'Somchai', 'Jaidee', '1990-01-15', 'HN001', '1234567890123', '0812345678', 'somchai@email.com', 'M', 'Hospital A'),
('สมหญิง', 'สวยงาม', 'Somying', 'Suayngam', '1995-05-20', 'HN002', '9876543210987', '0887654321', 'somying@email.com', 'F', 'Hospital A')
ON CONFLICT DO NOTHING;