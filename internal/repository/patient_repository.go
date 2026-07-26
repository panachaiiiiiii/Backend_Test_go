package repository

import (
	"backendTest/internal/model"

	"gorm.io/gorm"
)

type PatientRepository interface {
	Create(patient *model.Patient) error
	FindByHN(hn, hospital string) (*model.Patient, error)
	FindByNationalID(nationalID, hospital string) (*model.Patient, error)
	FindByPassportID(passportID, hospital string) (*model.Patient, error)
	FindByPhone(phone, hospital string) (*model.Patient, error)
	Search(criteria map[string]string) ([]model.Patient, error)
}

type patientRepository struct {
	db *gorm.DB
}

func NewPatientRepository(db *gorm.DB) PatientRepository {
	return &patientRepository{db: db}
}

func (r *patientRepository) Create(patient *model.Patient) error {
	return r.db.Create(patient).Error
}

func (r *patientRepository) FindByHN(hn, hospital string) (*model.Patient, error) {
	var patient model.Patient
	err := r.db.Where("hn = ? AND hospital = ?", hn, hospital).First(&patient).Error
	if err != nil {
		return nil, err
	}
	return &patient, nil
}

func (r *patientRepository) FindByNationalID(nationalID, hospital string) (*model.Patient, error) {
	var patient model.Patient
	err := r.db.Where("national_id = ? AND hospital = ?", nationalID, hospital).First(&patient).Error
	if err != nil {
		return nil, err
	}
	return &patient, nil
}

func (r *patientRepository) FindByPassportID(passportID, hospital string) (*model.Patient, error) {
	var patient model.Patient
	err := r.db.Where("passport_id = ? AND hospital = ?", passportID, hospital).First(&patient).Error
	if err != nil {
		return nil, err
	}
	return &patient, nil
}

func (r *patientRepository) FindByPhone(phone, hospital string) (*model.Patient, error) {
	var patient model.Patient
	err := r.db.Where("phone = ? AND hospital = ?", phone, hospital).First(&patient).Error
	if err != nil {
		return nil, err
	}
	return &patient, nil
}

func (r *patientRepository) Search(criteria map[string]string) ([]model.Patient, error) {
	var patients []model.Patient
	query := r.db.Model(&model.Patient{})

	if hospital, ok := criteria["hospital"]; ok {
		query = query.Where("hospital = ?", hospital)
	}
	if nationalID, ok := criteria["national_id"]; ok && nationalID != "" {
		query = query.Where("national_id = ?", nationalID)
	}
	if passportID, ok := criteria["passport_id"]; ok && passportID != "" {
		query = query.Where("passport_id = ?", passportID)
	}
	if firstName, ok := criteria["first_name"]; ok && firstName != "" {
		query = query.Where("first_name_th ILIKE ? OR first_name_en ILIKE ?", "%"+firstName+"%", "%"+firstName+"%")
	}
	if lastName, ok := criteria["last_name"]; ok && lastName != "" {
		query = query.Where("last_name_th ILIKE ? OR last_name_en ILIKE ?", "%"+lastName+"%", "%"+lastName+"%")
	}
	if phone, ok := criteria["phone_number"]; ok && phone != "" {
		query = query.Where("phone = ?", phone)
	}

	err := query.Limit(10).Find(&patients).Error
	return patients, err
}
