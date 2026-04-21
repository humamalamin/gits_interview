package handler

import (
	"net/http"

	"gits-interview/internal/domain"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	usecase domain.UserUsecase
}

func NewAuthHandler(app *gin.RouterGroup, u domain.UserUsecase) {
	handler := &AuthHandler{
		usecase: u,
	}
	authRoute := app.Group("/auth")
	{
		authRoute.POST("/register", handler.Register)
		authRoute.POST("/login", handler.Login)
	}
}

// Register godoc
// @Summary      Register new user
// @Description  Register a new user with email and password
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body domain.UserRegistrationRequest true "Register User info"
// @Success      201  {object}  domain.SuccessResponse{data=domain.User}
// @Failure      400  {object}  domain.ErrorResponse
// @Failure      409  {object}  domain.ErrorResponse
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req domain.UserRegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendErrorResponse(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}

	user, err := h.usecase.Register(c.Request.Context(), &req)
	if err != nil {
		HandleAppError(c, err)
		return
	}

	SendSuccessResponse(c, http.StatusCreated, "User registered successfully", user, nil, 0)
}

// Login godoc
// @Summary      User Login
// @Description  Login user to get JWT token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body domain.UserLoginRequest true "Login credentials"
// @Success      200  {object}  domain.SuccessResponse{data=domain.UserLoginResponse}
// @Failure      400  {object}  domain.ErrorResponse
// @Failure      401  {object}  domain.ErrorResponse
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req domain.UserLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendErrorResponse(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}

	resp, err := h.usecase.Login(c.Request.Context(), &req)
	if err != nil {
		HandleAppError(c, err)
		return
	}

	SendSuccessResponse(c, http.StatusOK, "Login successful", resp, nil, 0)
}
