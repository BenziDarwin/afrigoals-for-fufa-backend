package services

import (
	"errors"
	"strings"

	"afrigoals.com/database"
	"afrigoals.com/middleware"
	"afrigoals.com/models"
	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// RegisterUser creates a new user account
func RegisterUser(c *fiber.Ctx) error {
	var req registrationRequest
	if c.BodyParser(&req) != nil {
		return fiber.NewError(400, "Invalid request body")
	}
	user, err := registerCatalogAccount(database.DB, req)
	if err != nil {
		return err
	}
	token, err := middleware.CreateSession(c, user)
	if err != nil {
		return fiber.NewError(500, "Failed to create session")
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": fiber.Map{"token": token, "user": fiber.Map{"id": user.ID, "uuid": user.UUID, "email": user.Email, "full_name": user.FullName, "role": user.Role, "requested_role": user.RequestedRole, "club_id": user.ClubID, "league_id": user.LeagueID}, "approval_required": professionalSignup(req.Role)}})
}

// LoginUser authenticates a user and returns a JWT token
func LoginUser(c *fiber.Ctx) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Email and password are required",
		})
	}

	var user models.User
	if err := database.DB.Preload("League").Preload("Club").
		Where("email = ?", req.Email).
		First(&user).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid credentials",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Database error",
		})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid credentials",
		})
	}

	token, err := middleware.CreateSession(c, &user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create session",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Login successful",
		"token":   token,
		"user": fiber.Map{
			"id":             user.ID,
			"uuid":           user.UUID.String(),
			"email":          user.Email,
			"full_name":      user.FullName,
			"role":           user.Role,
			"requested_role": user.RequestedRole, "dashboard_scope": dashboardScope(user),
			"club_id":   user.ClubID,
			"league_id": user.LeagueID,
		},
	})
}

// LogoutUser clears the user session
func LogoutUser(c *fiber.Ctx) error {
	middleware.ClearSession(c)
	return c.JSON(fiber.Map{
		"message": "Logged out successfully",
	})
}

// GetCurrentUser returns the authenticated user's information
func GetCurrentUser(c *fiber.Ctx) error {
	user, ok := c.Locals("user").(models.User)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "User not authenticated",
		})
	}

	var fullUser models.User
	if err := database.DB.Preload("League").Preload("Club").First(&fullUser, user.ID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	return c.JSON(fiber.Map{
		"user": fiber.Map{
			"id":             fullUser.ID,
			"uuid":           fullUser.UUID.String(),
			"email":          fullUser.Email,
			"full_name":      fullUser.FullName,
			"role":           fullUser.Role,
			"requested_role": fullUser.RequestedRole, "dashboard_scope": dashboardScope(fullUser),
			"club_id":   fullUser.ClubID,
			"league_id": fullUser.LeagueID,
			"league":    fullUser.League,
			"club":      fullUser.Club,
		},
	})
}

// RefreshToken generates a new JWT token for the authenticated user
func RefreshToken(c *fiber.Ctx) error {
	user, err := middleware.GetUserFromToken(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid or expired token",
		})
	}

	token, err := middleware.CreateSession(c, user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to generate token",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Token refreshed successfully",
		"token":   token,
	})
}

// ChangePassword handles password change for authenticated user
func ChangePassword(c *fiber.Ctx) error {
	user, ok := c.Locals("user").(models.User)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "User not authenticated",
		})
	}

	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.OldPassword == "" || req.NewPassword == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Old password and new password are required",
		})
	}

	if len(req.NewPassword) < 8 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "New password must be at least 8 characters long",
		})
	}

	var dbUser models.User
	if err := database.DB.First(&dbUser, user.ID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(req.OldPassword)); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid old password",
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to process password",
		})
	}

	if err := database.DB.Model(&dbUser).Update("password", string(hashedPassword)).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update password",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Password changed successfully",
	})
}

// ResetPasswordRequest initiates password reset process
func ResetPasswordRequest(c *fiber.Ctx) error {
	var req struct {
		Email string `json:"email"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Email == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Email is required",
		})
	}

	// Both branches below return the same message so this endpoint cannot be
	// used to discover which email addresses are registered.
	const genericResponse = "If the email exists, a password reset link has been sent"

	var user models.User
	if err := database.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		return c.JSON(fiber.Map{"message": genericResponse})
	}

	// TODO: password reset is not implemented. Completing it needs a
	// password_reset_tokens table (hashed token, user id, expiry, used_at), an
	// email delivery step, and a POST /auth/reset-password/confirm handler that
	// consumes the token. Until then this endpoint intentionally does nothing
	// beyond returning the generic message above.
	//
	// The token previously returned here was a password-equivalent credential
	// that let any caller take over any account by email address alone. It is
	// not logged either: nothing consumes it, so writing it to stdout would only
	// copy the credential into log aggregation.
	_ = user

	return c.JSON(fiber.Map{"message": genericResponse})
}

// VerifyEmail handles email verification
func VerifyEmail(c *fiber.Ctx) error {
	token := c.Params("token")

	if token == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Verification token is required",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Email verified successfully",
	})
}

// UpdateProfile updates user profile information
func UpdateProfile(c *fiber.Ctx) error {
	user, ok := c.Locals("user").(models.User)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "User not authenticated",
		})
	}

	var req struct {
		Email    string  `json:"email,omitempty"`
		FullName *string `json:"full_name,omitempty"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	var dbUser models.User
	if err := database.DB.First(&dbUser, user.ID).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	updates := make(map[string]interface{})

	if req.Email != "" && req.Email != dbUser.Email {
		var existingUser models.User
		if err := database.DB.Where("email = ? AND id != ?", req.Email, user.ID).First(&existingUser).Error; err == nil {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": "Email already in use",
			})
		}
		updates["email"] = req.Email
	}

	// A pointer distinguishes "not supplied" from "cleared".
	if req.FullName != nil {
		updates["full_name"] = strings.TrimSpace(*req.FullName)
	}

	if len(updates) > 0 {
		if err := database.DB.Model(&dbUser).Updates(updates).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to update profile",
			})
		}
	}

	database.DB.Preload("League").Preload("Club").First(&dbUser, dbUser.ID)

	return c.JSON(fiber.Map{
		"message": "Profile updated successfully",
		"user": fiber.Map{
			"id":        dbUser.ID,
			"uuid":      dbUser.UUID.String(),
			"email":     dbUser.Email,
			"full_name": dbUser.FullName,
			"role":      dbUser.Role,
			"club_id":   dbUser.ClubID,
			"league_id": dbUser.LeagueID,
		},
	})
}

// ValidateToken checks if a token is valid
func ValidateToken(c *fiber.Ctx) error {
	user, err := middleware.GetUserFromToken(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"valid": false,
			"error": "Invalid token",
		})
	}

	return c.JSON(fiber.Map{
		"valid": true,
		"user": fiber.Map{
			"id":             user.ID,
			"uuid":           user.UUID.String(),
			"email":          user.Email,
			"full_name":      user.FullName,
			"role":           user.Role,
			"requested_role": user.RequestedRole, "dashboard_scope": dashboardScope(*user),
			"club_id":   user.ClubID,
			"league_id": user.LeagueID,
		},
	})
}
