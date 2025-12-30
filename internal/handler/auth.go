package handler

import (
	"net/http"
	"regexp"
	"strings"

	"chat-backend/internal/domain"
	"chat-backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type AuthHandler struct {
	authService *service.AuthService
	validator   *validator.Validate
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	validator := validator.New()
	
	// Register custom validators
	validator.RegisterValidation("strong_password", validateStrongPassword)
	validator.RegisterValidation("safe_username", validateSafeUsername)
	
	return &AuthHandler{
		authService: authService,
		validator:   validator,
	}
}

// validateStrongPassword validates password strength
func validateStrongPassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	
	// Minimum 8 characters
	if len(password) < 8 {
		return false
	}
	
	// Maximum 128 characters to prevent DoS
	if len(password) > 128 {
		return false
	}
	
	// Must contain at least one uppercase letter
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	// Must contain at least one lowercase letter
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	// Must contain at least one digit
	hasDigit := regexp.MustCompile(`[0-9]`).MatchString(password)
	// Must contain at least one special character
	hasSpecial := regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]`).MatchString(password)
	
	return hasUpper && hasLower && hasDigit && hasSpecial
}

// validateSafeUsername validates username for security
func validateSafeUsername(fl validator.FieldLevel) bool {
	username := fl.Field().String()
	
	// Only allow alphanumeric characters, underscores, and hyphens
	validUsername := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`).MatchString(username)
	if !validUsername {
		return false
	}
	
	// Prevent reserved usernames
	reservedUsernames := []string{
		"admin", "administrator", "root", "system", "api", "www", "mail", "ftp",
		"test", "guest", "anonymous", "null", "undefined", "bot", "support",
	}
	
	usernameLower := strings.ToLower(username)
	for _, reserved := range reservedUsernames {
		if usernameLower == reserved {
			return false
		}
	}
	
	return true
}

func (h *AuthHandler) Register(c *gin.Context) {
	var registerData struct {
		Username string `json:"username" validate:"required,min=3,max=30,safe_username"`
		Email    string `json:"email" validate:"required,email,max=100"`
		Password string `json:"password" validate:"required,strong_password"`
	}
	
	if err := c.ShouldBindJSON(&registerData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	// Validate input
	if err := h.validator.Struct(registerData); err != nil {
		// Provide user-friendly error messages
		var errorMessages []string
		for _, err := range err.(validator.ValidationErrors) {
			switch err.Tag() {
			case "strong_password":
				errorMessages = append(errorMessages, "Password must be at least 8 characters long and contain uppercase, lowercase, digit, and special character")
			case "safe_username":
				errorMessages = append(errorMessages, "Username can only contain letters, numbers, underscores, and hyphens, and cannot be a reserved word")
			case "email":
				errorMessages = append(errorMessages, "Please provide a valid email address")
			case "min":
				errorMessages = append(errorMessages, err.Field()+" must be at least "+err.Param()+" characters long")
			case "max":
				errorMessages = append(errorMessages, err.Field()+" must be at most "+err.Param()+" characters long")
			default:
				errorMessages = append(errorMessages, err.Field()+" is invalid")
			}
		}
		
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Validation failed",
			"details": errorMessages,
		})
		return
	}

	// Convert to domain struct
	domainRegisterData := domain.RegisterData{
		Username: registerData.Username,
		Email:    registerData.Email,
		Password: registerData.Password,
	}

	// Register user
	user, err := h.authService.Register(c.Request.Context(), domainRegisterData)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			c.JSON(http.StatusConflict, gin.H{
				"error": err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to register user",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User registered successfully",
		"user":    user,
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var loginData struct {
		Email    string `json:"email" validate:"required,email,max=100"`
		Password string `json:"password" validate:"required,min=1,max=128"`
	}
	
	if err := c.ShouldBindJSON(&loginData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	// Validate input
	if err := h.validator.Struct(loginData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Validation failed",
			"details": "Please provide valid email and password",
		})
		return
	}

	// Convert to domain struct
	domainLoginData := domain.LoginData{
		Email:    loginData.Email,
		Password: loginData.Password,
	}

	// Login user
	authResult, err := h.authService.Login(c.Request.Context(), domainLoginData)
	if err != nil {
		if strings.Contains(err.Error(), "invalid credentials") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid credentials",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to login",
		})
		return
	}

	c.JSON(http.StatusOK, authResult)
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var request struct {
		RefreshToken string `json:"refresh_token" validate:"required,min=10,max=2048"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	// Validate input
	if err := h.validator.Struct(request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Validation failed",
			"details": "Invalid refresh token format",
		})
		return
	}

	// Additional security check for token format
	if !regexp.MustCompile(`^[A-Za-z0-9\-_\.]+$`).MatchString(request.RefreshToken) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid refresh token format",
		})
		return
	}

	// Refresh tokens
	authResult, err := h.authService.RefreshToken(c.Request.Context(), request.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid refresh token",
		})
		return
	}

	c.JSON(http.StatusOK, authResult)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Validate user ID format
	userIDStr, ok := userID.(string)
	if !ok || userIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	// Logout user
	if err := h.authService.Logout(c.Request.Context(), userIDStr); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to logout",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Logged out successfully",
	})
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	// Get user from context (set by auth middleware)
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": user,
	})
}

func (h *AuthHandler) RevokeAllTokens(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Validate user ID format
	userIDStr, ok := userID.(string)
	if !ok || userIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}

	// Revoke all tokens
	if err := h.authService.RevokeAllTokens(userIDStr); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to revoke tokens",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "All tokens revoked successfully",
	})
}
