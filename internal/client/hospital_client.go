package client

import (
	"backendTest/internal/model"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type HospitalAClient interface {
	SearchPatient(idType, idValue string) (*model.Patient, error)
}

type hospitalAClient struct {
	baseURL string
	client  *http.Client
}

func NewHospitalAClient(baseURL string) HospitalAClient {
	return &hospitalAClient{
		baseURL: baseURL,
		client:  &http.Client{},
	}
}

func (c *hospitalAClient) SearchPatient(idType, idValue string) (*model.Patient, error) {
	url := fmt.Sprintf("%s/patient/search/%s", c.baseURL, idValue)

	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to call hospital API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("hospital API returned status %d: %s", resp.StatusCode, string(body))
	}

	var patientResp struct {
		FirstNameTH  string `json:"first_name_th"`
		MiddleNameTH string `json:"middle_name_th"`
		LastNameTH   string `json:"last_name_th"`
		FirstNameEN  string `json:"first_name_en"`
		MiddleNameEN string `json:"middle_name_en"`
		LastNameEN   string `json:"last_name_en"`
		DOB          string `json:"dob"`
		HN           string `json:"hn"`
		NationalID   string `json:"national_id"`
		PassportID   string `json:"passport_id"`
		Phone        string `json:"phone"`
		Email        string `json:"email"`
		Gender       string `json:"gender"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&patientResp); err != nil {
		return nil, fmt.Errorf("failed to parse hospital response: %w", err)
	}

	patient := &model.Patient{
		HN:           patientResp.HN,
		NationalID:   stringPtr(patientResp.NationalID),
		PassportID:   stringPtr(patientResp.PassportID),
		FirstNameTH:  patientResp.FirstNameTH,
		MiddleNameTH: stringPtr(patientResp.MiddleNameTH),
		LastNameTH:   patientResp.LastNameTH,
		FirstNameEN:  stringPtr(patientResp.FirstNameEN),
		MiddleNameEN: stringPtr(patientResp.MiddleNameEN),
		LastNameEN:   stringPtr(patientResp.LastNameEN),
		DOB:          stringPtr(patientResp.DOB),
		Phone:        stringPtr(patientResp.Phone),
		Email:        stringPtr(patientResp.Email),
		Gender:       stringPtr(patientResp.Gender),
	}

	return patient, nil
}

func stringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
