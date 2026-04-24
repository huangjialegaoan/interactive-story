package router

import (
	"interactive-story/internal/handler"
	"interactive-story/internal/middleware"
	"interactive-story/internal/service"

	"github.com/gin-gonic/gin"
)

func NewEngine(
	authSvc *service.AuthService,
	storyHandler *handler.StoryHandler,
	playHandler *handler.PlayHandler,
	generationHandler *handler.GenerationHandler,
	comicHandler *handler.ComicHandler,
	authHandler *handler.AuthHandler,
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	api := r.Group("/api/v1")
	{
		api.GET("/health", handler.HealthCheck)

		// Auth routes (public)
		api.POST("/auth/login", authHandler.Login)
		api.POST("/auth/register", authHandler.Register)

		// Protected admin routes
		admin := api.Group("")
		admin.Use(middleware.AuthRequired(authSvc), middleware.AdminRequired())
		{
			admin.POST("/stories", storyHandler.Create)
			admin.PUT("/stories/:id", storyHandler.Update)
			admin.DELETE("/stories/:id", storyHandler.Delete)
			admin.PUT("/stories/:id/nodes", storyHandler.UpdateNodeGraph)
			admin.POST("/stories/:id/generate", generationHandler.Generate)
			admin.GET("/stories/:id/generate/stream", generationHandler.Stream)
		}

		// Public story routes (read-only)
		api.GET("/stories", storyHandler.List)
		api.GET("/stories/:id", storyHandler.Get)
		api.GET("/stories/:id/nodes", storyHandler.GetNodes)

		// Play routes (public)
		// Note: Gin doesn't allow different wildcard names at the same position,
		// so we use /play/start/:id and /play/session/:id consistently.
		play := api.Group("/play")
		{
			play.POST("/start/:id", playHandler.Start)
			play.POST("/session/:id/choice", playHandler.Choice)
			play.GET("/session/:id", playHandler.GetSession)
			play.GET("/session/:id/comic", comicHandler.GetComic)
		}

		// Engine routes (public) - story engine session management
		engine := api.Group("/engine")
		{
			engine.POST("/:storyId/sessions", storyHandler.StartEngineSession)
			engine.POST("/sessions/:sessionId/action", storyHandler.ProcessEngineAction)
			engine.GET("/sessions/:sessionId/context", storyHandler.GetEngineContext)
			engine.GET("/sessions/:sessionId/export", storyHandler.ExportEngineStory)
		}

		// Auth info (protected)
		api.GET("/auth/me", middleware.AuthRequired(authSvc), authHandler.Me)
	}

	return r
}
