package services

import (
	"Diagnox/data/models"
	"Diagnox/data/repositories"
	"Diagnox/utils"
	"errors"

	"gorm.io/gorm"
)

type PatientService struct {
	patientRepo  *repositories.PatientRepository
	passwordUtil *utils.PasswordUtil
}

func NewPatient(patientRepo *repositories.PatientRepository, passwordUtil *utils.PasswordUtil) *PatientService {
	return &PatientService{
		patientRepo:  patientRepo,
		passwordUtil: passwordUtil,
	}
}

func (s *PatientService) RegisterPatient(name, email, password string) error {
	_, err := s.patientRepo.FindByEmail(email)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	hashedPassword, err := s.passwordUtil.Password(password)
	if err != nil {
		return err
	}

	patient := &models.Patient{
		Name:     name,
		Email:    email,
		Password: hashedPassword,
	}
	return s.patientRepo.Create(patient)
}
