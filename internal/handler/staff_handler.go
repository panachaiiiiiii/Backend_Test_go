package handler

import (
	"backendTest/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type StaffHandler interface {
	CreateStaff(c *gin.Context)
	LoginStaff(c *gin.Context)
}

type staffHandler struct {
	authService service.AuthService
}

func NewStaffHandler(authService service.AuthService) StaffHandler {
	return &staffHandler{authService: authService}
}

type CreateStaffRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6"`
	Hospital string `json:"hospital" binding:"required"`
}

func (h *staffHandler) CreateStaff(c *gin.Context) {
	var req CreateStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	staff, err := h.authService.CreateStaff(req.Username, req.Password, req.Hospital)
	if err != nil {
		if err == service.ErrUsernameExists {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create staff"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":       staff.ID,
		"username": staff.Username,
		"hospital": staff.Hospital,
	})
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Hospital string `json:"hospital" binding:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

func (h *staffHandler) LoginStaff(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := h.authService.LoginStaff(req.Username, req.Password, req.Hospital)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, LoginResponse{Token: token})
}
