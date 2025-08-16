package repositories

import (
	"Diagnox/data/models"

	"gorm.io/gorm"
)

type PatientRepository struct {
	db *gorm.DB
}

func registerNewPatient(db *gorm.DB) *PatientRepository {
	return &PatientRepository{db: db}
}

func (r *PatientRepository) Create(user *models.Patient) error {
	return r.db.Create(user).Error
}

func (r *PatientRepository) FindByEmail(email string) (*models.Patient, error) {
	var user models.Patient
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *PatientRepository) FindAll() ([]models.Patient, error) {
	var users []models.Patient
	if err := r.db.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}
