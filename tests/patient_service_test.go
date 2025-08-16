package tests

import (
	"Diagnox/data/models"
	"Diagnox/data/repositories"
	"Diagnox/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
	"testing"
)

func TestRegisterPatient_Success(t *testing.T) {

	type MockPatientRepository struct {
		mock.Mock
	}
	type MockPasswordUtil struct {
		mock.Mock
	}

	var mockRepo MockPatientRepository
	mockRepo.On("FindByEmail", "bola@gmail.com").Return((*models.Patient)(nil), gorm.ErrRecordNotFound)
	mockRepo.On("Create", mock.AnythingOfType("*models.Patient")).Return(nil)

	var mockPasswordUtil MockPasswordUtil
	mockPasswordUtil.On("Password", "bola1234").Return("hashed_password", nil)

	patientService := services.NewPatient(&mockRepo, &mockPasswordUtil)

	err := patientService.RegisterPatient("Bola Bola", "bola@gmail.com", "bola1234")

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
	mockPasswordUtil.AssertExpectations(t)
}
