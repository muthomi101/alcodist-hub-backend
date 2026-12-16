package api

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"

	"razorblog-backend/api/handler"
	"razorblog-backend/api/middleware"
	"razorblog-backend/configs"
	"razorblog-backend/internal/repository"
)

// RegisterRoutes sets up all routes for the backend.
// All public route shapes are preserved so existing frontend clients are not broken.
//
//	@securityDefinitions.api_key
//	@name Authorization
//	@type apiKey
//	@in header
//	@description Bearer JWT token. Format: Authorization: Bearer <token>
func RegisterRoutes(r *gin.Engine, client *mongo.Client, cfg *configs.Config) {
	log.Println("Registering routes")

	db := client.Database(cfg.DBName)

	// ===== Repositories =====
	authorRepo := repository.NewAuthorRepository(db)
	blogRepo := repository.NewBlogRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	shareRepo := repository.NewShareRepository(db)

	// ===== Handlers =====
	authorHandler := handler.NewAuthorHandler(authorRepo, cfg.JWTSecret)
	blogHandler := handler.NewBlogHandler(blogRepo, authorRepo)
	commentHandler := handler.NewCommentHandler(commentRepo)
	shareHandler := handler.NewShareHandler(shareRepo)

	// ===== Middleware =====
	authMiddleware := middleware.AuthMiddleware(cfg.JWTSecret)

	// ===== Root Endpoint =====
	// @Summary Root endpoint
	// @Description Returns a welcome message for RazorBlog backend
	// @Tags Root
	// @Success 200 {object} map[string]string
	// @Router / [get]
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "RazorBlog Backend Running"})
	})

	// @Summary Health check
	// @Description Checks if the server and MongoDB are running with retry
	// @Tags Health
	// @Produce json
	// @Success 200 {object} map[string]string
	// @Failure 503 {object} map[string]string
	// @Router /health [get]
	r.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		dbStatus := "ok"
		httpStatus := http.StatusOK
		if err := client.Ping(ctx, nil); err != nil {
			dbStatus = "disconnected"
			httpStatus = http.StatusServiceUnavailable
		}

		c.JSON(httpStatus, gin.H{
			"server": "ok",
			"db":     dbStatus,
		})
	})

	// ===== Author Routes =====
	// Public
	r.POST("/authors/register", authorHandler.RegisterAuthor)
	r.POST("/authors/login", authorHandler.LoginAuthor)
	r.GET("/authors/public/:id", authorHandler.GetPublicAuthor)

	// Protected
	authorProtected := r.Group("/authors", authMiddleware)
	{
		authorProtected.GET("/:id", authorHandler.GetAuthor)
		authorProtected.PUT("/:id", authorHandler.UpdateAuthor)
		authorProtected.DELETE("/:id", authorHandler.DeleteAuthor)
	}

	// ===== Blog Routes =====
	// Public
	r.GET("/blogs", blogHandler.ListBlogs)
	r.GET("/blogs/author/:author_id", blogHandler.GetBlogsByAuthor)
	r.GET("/blogs/:id", blogHandler.GetBlog)

	// Protected
	blogProtected := r.Group("/blogs", authMiddleware)
	{
		blogProtected.POST("", blogHandler.CreateBlog)
		blogProtected.PUT("/:id", blogHandler.UpdateBlog)
		blogProtected.DELETE("/:id", blogHandler.DeleteBlog)
		blogProtected.PATCH("/:id/like", blogHandler.LikeBlog)
		blogProtected.PATCH("/:id/unlike", blogHandler.UnlikeBlog)
	}

	// ===== Comment Routes =====
	// @Summary Create a comment
	// @Description Create a new comment for a blog
	// @Tags Comments
	// @Accept json
	// @Produce json
	// @Param comment body models.Comment true "Comment payload"
	// @Success 201 {object} models.Comment
	// @Failure 400 {object} map[string]string "bad request"
	// @Router /comments [post]
	r.POST("/comments", commentHandler.CreateComment)

	// @Summary List comments for a blog
	// @Description List comments with optional pagination
	// @Tags Comments
	// @Produce json
	// @Param blog_id path string true "Blog ID"
	// @Param limit query int false "Limit"
	// @Param skip query int false "Skip"
	// @Success 200 {array} models.Comment
	// @Failure 400 {object} map[string]string "invalid blog id"
	// @Router /comments/{blog_id} [get]
	r.GET("/comments/:blog_id", commentHandler.ListComments)

	// @Summary Like a comment
	// @Description Like a comment by username (one like per username)
	// @Tags Comments
	// @Accept json
	// @Produce json
	// @Param id path string true "Comment ID"
	// @Param body body object{username=string} true "Username liking the comment"
	// @Success 200 {object} models.Comment
	// @Failure 400 {object} map[string]string "bad request or already liked"
	// @Router /comments/{id}/like [post]
	r.POST("/comments/:id/like", commentHandler.LikeComment)

	// ===== Share Routes =====
	// @Summary Create a blog share
	// @Description Record a share event for a blog
	// @Tags Shares
	// @Accept json
	// @Produce json
	// @Param share body models.Share true "Share payload"
	// @Success 201 {object} models.Share
	// @Failure 400 {object} map[string]string "bad request"
	// @Router /shares [post]
	r.POST("/shares", shareHandler.CreateShare)

	// @Summary List shares for a blog
	// @Description List all share events for a specific blog
	// @Tags Shares
	// @Produce json
	// @Param blog_id path string true "Blog ID"
	// @Success 200 {array} models.Share
	// @Failure 400 {object} map[string]string "invalid blog id"
	// @Router /shares/{blog_id} [get]
	r.GET("/shares/:blog_id", shareHandler.ListShares)
}
