package handler

import (
	"backendTest/internal/client"
	"backendTest/internal/model"
	"backendTest/internal/repository"
	"backendTest/internal/service"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type PatientHandler interface {
	SearchPatient(c *gin.Context)
}

type patientHandler struct {
	patientService service.PatientService
	patientRepo    repository.PatientRepository
	hospitalAPIURL string
	hospitalClient client.HospitalAClient
}

func NewPatientHandler(patientService service.PatientService, patientRepo repository.PatientRepository, hospitalAPIURL string, hospitalClient client.HospitalAClient) PatientHandler {
	return &patientHandler{
		patientService: patientService,
		patientRepo:    patientRepo,
		hospitalAPIURL: hospitalAPIURL,
		hospitalClient: hospitalClient,
	}
}

type SearchPatientRequest struct {
	NationalID  string `json:"national_id"`
	PassportID  string `json:"passport_id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	PhoneNumber string `json:"phone_number"`
}

type PatientResponse struct {
	ID           uint   `json:"id"`
	Hospital     string `json:"hospital"`
	HN           string `json:"hn"`
	NationalID   string `json:"national_id,omitempty"`
	PassportID   string `json:"passport_id,omitempty"`
	FirstNameTH  string `json:"first_name_th"`
	MiddleNameTH string `json:"middle_name_th,omitempty"`
	LastNameTH   string `json:"last_name_th"`
	FirstNameEN  string `json:"first_name_en,omitempty"`
	MiddleNameEN string `json:"middle_name_en,omitempty"`
	LastNameEN   string `json:"last_name_en,omitempty"`
	DOB          string `json:"dob,omitempty"`
	Phone        string `json:"phone,omitempty"`
	Email        string `json:"email,omitempty"`
	Gender       string `json:"gender,omitempty"`
}

func toPatientResponse(p *model.Patient) PatientResponse {
	resp := PatientResponse{
		ID:          p.ID,
		Hospital:    p.Hospital,
		HN:          p.HN,
		FirstNameTH: p.FirstNameTH,
		LastNameTH:  p.LastNameTH,
	}

	if p.NationalID != nil {
		resp.NationalID = *p.NationalID
	}
	if p.PassportID != nil {
		resp.PassportID = *p.PassportID
	}
	if p.MiddleNameTH != nil {
		resp.MiddleNameTH = *p.MiddleNameTH
	}
	if p.FirstNameEN != nil {
		resp.FirstNameEN = *p.FirstNameEN
	}
	if p.MiddleNameEN != nil {
		resp.MiddleNameEN = *p.MiddleNameEN
	}
	if p.LastNameEN != nil {
		resp.LastNameEN = *p.LastNameEN
	}
	if p.DOB != nil {
		resp.DOB = *p.DOB
	}
	if p.Phone != nil {
		resp.Phone = *p.Phone
	}
	if p.Email != nil {
		resp.Email = *p.Email
	}
	if p.Gender != nil {
		resp.Gender = *p.Gender
	}

	return resp
}

func (h *patientHandler) SearchPatient(c *gin.Context) {
	hospital := c.GetString("hospital")

	var req SearchPatientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Try to find patient by national_id or passport_id if provided
	var patient *model.Patient
	var err error

	if req.NationalID != "" {
		patient, err = h.patientRepo.FindByNationalID(req.NationalID, hospital)
	} else if req.PassportID != "" {
		patient, err = h.patientRepo.FindByPassportID(req.PassportID, hospital)
	} else if req.PhoneNumber != "" {
		patient, err = h.patientRepo.FindByPhone(req.PhoneNumber, hospital)
	} else {
		// Search by name
		criteria := map[string]string{
			"hospital":     hospital,
			"first_name":   req.FirstName,
			"last_name":    req.LastName,
			"phone_number": req.PhoneNumber,
		}
		patients, err := h.patientRepo.Search(criteria)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search patients"})
			return
		}
		if len(patients) == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "No patients found"})
			return
		}
		var responses []PatientResponse
		for _, p := range patients {
			responses = append(responses, toPatientResponse(&p))
		}
		c.JSON(http.StatusOK, gin.H{"patients": responses})
		return
	}

	if err == nil && patient != nil {
		c.JSON(http.StatusOK, toPatientResponse(patient))
		return
	}

	// Call Hospital A API
	hospitalPatient, err := h.callHospitalAPI(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch patient from hospital"})
		return
	}

	if hospitalPatient == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Patient not found in hospital"})
		return
	}

	// Save to database
	hospitalPatient.Hospital = hospital
	if err := h.patientRepo.Create(hospitalPatient); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save patient"})
		return
	}

	c.JSON(http.StatusOK, toPatientResponse(hospitalPatient))
}

func (h *patientHandler) callHospitalAPI(req SearchPatientRequest) (*model.Patient, error) {
	if h.hospitalClient == nil {
		return nil, fmt.Errorf("hospital client not configured")
	}

	if req.NationalID != "" {
		return h.hospitalClient.SearchPatient("national_id", req.NationalID)
	} else if req.PassportID != "" {
		return h.hospitalClient.SearchPatient("passport_id", req.PassportID)
	} else if req.PhoneNumber != "" {
		return h.hospitalClient.SearchPatient("phone", req.PhoneNumber)
	} else if req.FirstName != "" || req.LastName != "" {
		return h.hospitalClient.SearchPatient("name", req.FirstName+" "+req.LastName)
	}

	return nil, nil
}
