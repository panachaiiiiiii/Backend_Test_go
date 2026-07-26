package service

import (
	"backendTest/internal/model"
	"backendTest/internal/repository"
)

type PatientService interface {
	CreatePatient(patient *model.Patient) error
	GetPatientByHN(hn, hospital string) (*model.Patient, error)
}

type patientService struct {
	patientRepo repository.PatientRepository
}

func NewPatientService(patientRepo repository.PatientRepository) PatientService {
	return &patientService{patientRepo: patientRepo}
}

func (s *patientService) CreatePatient(patient *model.Patient) error {
	return s.patientRepo.Create(patient)
}

func (s *patientService) GetPatientByHN(hn, hospital string) (*model.Patient, error) {
	return s.patientRepo.FindByHN(hn, hospital)
}
