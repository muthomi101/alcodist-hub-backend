package handler

import (
	"net/http"
	"time"

	"razorblog-backend/internal/models/author"
	"razorblog-backend/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

// AuthorHandler holds repository reference and the JWT secret used to sign tokens.
type AuthorHandler struct {
	Repo      repository.IAuthorRepository
	jwtSecret []byte
}

// NewAuthorHandler creates a new AuthorHandler.
// jwtSecret must be the same secret used by the auth middleware to verify tokens.
func NewAuthorHandler(repo repository.IAuthorRepository, jwtSecret []byte) *AuthorHandler {
	return &AuthorHandler{Repo: repo, jwtSecret: jwtSecret}
}

// RegisterAuthorRequest defines the payload for registering a new author.
type RegisterAuthorRequest struct {
	Name     string `json:"name" binding:"required" example:"Jane Doe"`
	Email    string `json:"email" binding:"required,email" example:"jane@example.com"`
	Phone    string `json:"phone" example:"+1234567890"`
	Password string `json:"password" binding:"required,min=6" example:"securePass123"`
}

// RegisterAuthor godoc
// @Summary Register a new author
// @Description Creates a new author account
// @Tags Authors
// @Accept json
// @Produce json
// @Param author body RegisterAuthorRequest true "Author info (name, email, phone, password)"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string "bad request"
// @Failure 409 {object} map[string]string "email already registered"
// @Failure 500 {object} map[string]string "internal server error"
// @Router /authors/register [post]
func (h *AuthorHandler) RegisterAuthor(c *gin.Context) {
	var req RegisterAuthorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	existing, _ := h.Repo.GetAuthorByEmail(req.Email)
	if existing != nil {
		c.JSON(http.StatusConflict, map[string]string{"error": "email already registered"})
		return
	}

	hashedPwd, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to hash password"})
		return
	}

	newAuthor := &author.Author{
		Name:     req.Name,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: string(hashedPwd),
		// Explicitly set role to guest to prevent privilege escalation
		Role:      author.RoleGuest,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	created, err := h.Repo.CreateAuthor(newAuthor)
	if err != nil {
		c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	// Sanitize output
	created.Password = ""
	c.JSON(http.StatusCreated, map[string]interface{}{"author": created})
}

// LoginAuthorRequest defines the payload for author login.
type LoginAuthorRequest struct {
	Email    string `json:"email" binding:"required,email" example:"jane@example.com"`
	Password string `json:"password" binding:"required" example:"securePass123"`
}

// LoginAuthor godoc
// @Summary Author login
// @Description Logs in an author and returns JWT token
// @Tags Authors
// @Accept json
// @Produce json
// @Param credentials body LoginAuthorRequest true "Login credentials (email, password)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string "bad request"
// @Failure 401 {object} map[string]string "invalid credentials"
// @Failure 500 {object} map[string]string "internal server error"
// @Router /authors/login [post]
func (h *AuthorHandler) LoginAuthor(c *gin.Context) {
	var req LoginAuthorRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	authorObj, err := h.Repo.GetAuthorByEmail(req.Email)
	if err != nil || authorObj == nil {
		c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(authorObj.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}

	// Include the role in the JWT claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"author_id": authorObj.ID.Hex(),
		"role":      authorObj.Role, // Added role to JWT
		"exp":       time.Now().Add(72 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString(h.jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to generate token"})
		return
	}

	// Return the role in the response for immediate frontend use (badges/UI)
	c.JSON(http.StatusOK, map[string]interface{}{
		"token":    tokenString,
		"authorId": authorObj.ID.Hex(),
		"role":     authorObj.Role,
	})
}

// GetAuthor godoc
// @Summary Get author by ID
// @Description Private profile: returns all info
// @Tags Authors
// @Produce json
// @Param id path string true "Author ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string "invalid id"
// @Failure 404 {object} map[string]string "author not found"
// @Security BearerAuth
// @Router /authors/{id} [get]
// Private profile: returns all info
func (h *AuthorHandler) GetAuthor(c *gin.Context) {
	idParam := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	authorObj, err := h.Repo.GetAuthorByID(objID)
	if err != nil || authorObj == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "author not found"})
		return
	}

	// hide password only
	authorObj.Password = ""

	c.JSON(http.StatusOK, gin.H{"author": authorObj})
}

// UpdateAuthorRequest defines the payload for updating an author.
type UpdateAuthorRequest struct {
	Name      string `json:"name" example:"Jane Doe"`
	Phone     string `json:"phone" example:"+1234567890"`
	AvatarURL string `json:"avatar_url" example:"https://example.com/avatar.jpg"`
	Bio       string `json:"bio" example:"Software engineer"`
	Password  string `json:"password" example:"newSecurePass123"`
}

// UpdateAuthor godoc
// @Summary Update an author
// @Description Updates an author's info
// @Tags Authors
// @Accept json
// @Produce json
// @Param id path string true "Author ID"
// @Param author body UpdateAuthorRequest true "Updated fields (name, phone, avatar_url, bio, password)"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string "bad request or invalid id"
// @Failure 404 {object} map[string]string "author not found"
// @Failure 500 {object} map[string]string "internal server error"
// @Security BearerAuth
// @Router /authors/{id} [put]
func (h *AuthorHandler) UpdateAuthor(c *gin.Context) {
	idParam := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var update map[string]interface{}
	if err := c.ShouldBindJSON(&update); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// --- SECURITY BLOCK: STRIP SENSITIVE FIELDS ---
	// This ensures a guest cannot promote themselves to founder
	// or change their unique ID via a PUT request.
	delete(update, "role")
	delete(update, "_id")
	delete(update, "id")
	delete(update, "email") // Usually, email updates should have a separate verified flow
	// ----------------------------------------------

	if pwd, ok := update["password"].(string); ok && pwd != "" {
		hashedPwd, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
			return
		}
		update["password"] = string(hashedPwd)
	}

	update["updated_at"] = time.Now()

	if err := h.Repo.UpdateAuthor(objID, update); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "author updated"})
}

// DeleteAuthor godoc
// @Summary Delete an author
// @Description Deletes an author by ID
// @Tags Authors
// @Produce json
// @Param id path string true "Author ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string "invalid id"
// @Failure 500 {object} map[string]string "internal server error"
// @Security BearerAuth
// @Router /authors/{id} [delete]
func (h *AuthorHandler) DeleteAuthor(c *gin.Context) {
	idParam := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.Repo.DeleteAuthor(objID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "author deleted"})
}

// GetPublicAuthor godoc
// @Summary Get public author profile
// @Description Public profile: only name, bio, avatar
// @Tags Authors
// @Produce json
// @Param id path string true "Author ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string "invalid author id"
// @Failure 404 {object} map[string]string "author not found"
// @Router /authors/public/{id} [get]
// Public profile: only image, name, bio
func (h *AuthorHandler) GetPublicAuthor(c *gin.Context) {
	idParam := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid author id"})
		return
	}

	authorObj, err := h.Repo.GetAuthorByID(objID)
	if err != nil || authorObj == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "author not found"})
		return
	}

	// Hide sensitive info for public
	authorObj.Password = ""
	authorObj.Email = ""
	authorObj.Phone = ""
	authorObj.CreatedAt = time.Time{} // optional: hide join date

	c.JSON(http.StatusOK, gin.H{"author": authorObj})
}
