package model

import (
	"time"
)

type Gender string

const (
	GenderMale   Gender = "M"
	GenderFemale Gender = "F"
	GenderOther  Gender = "O"
)

type Patient struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Hospital     string    `gorm:"not null;index" json:"hospital"`
	HN           string    `gorm:"column:hn;not null;uniqueIndex:idx_hn_hospital" json:"hn"`
	NationalID   *string   `gorm:"column:national_id;index" json:"national_id,omitempty"`
	PassportID   *string   `gorm:"column:passport_id;index" json:"passport_id,omitempty"`
	FirstNameTH  string    `gorm:"column:first_name_th;not null" json:"first_name_th"`
	MiddleNameTH *string   `gorm:"column:middle_name_th" json:"middle_name_th,omitempty"`
	LastNameTH   string    `gorm:"column:last_name_th;not null" json:"last_name_th"`
	FirstNameEN  *string   `gorm:"column:first_name_en" json:"first_name_en,omitempty"`
	MiddleNameEN *string   `gorm:"column:middle_name_en" json:"middle_name_en,omitempty"`
	LastNameEN   *string   `gorm:"column:last_name_en" json:"last_name_en,omitempty"`
	DOB          *string   `gorm:"column:dob" json:"dob,omitempty"`
	Phone        *string   `gorm:"column:phone;index" json:"phone,omitempty"`
	Email        *string   `gorm:"column:email" json:"email,omitempty"`
	Gender       *string   `gorm:"column:gender;type:varchar(1)" json:"gender,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Patient) TableName() string {
	return "patients"
}
