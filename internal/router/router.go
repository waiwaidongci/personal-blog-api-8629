package router

import (
	"github.com/gin-gonic/gin"

	"personal-blog-api/internal/handler"
	"personal-blog-api/internal/middleware"
)

func New(articleHandler *handler.ArticleHandler) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery(), middleware.RequestLogger())

	router.GET("/healthz", articleHandler.Health)

	api := router.Group("/api/v1")
	{
		articles := api.Group("/articles")
		{
			articles.GET("", articleHandler.List)
			articles.POST("", articleHandler.Create)
			articles.GET("/:id", articleHandler.Get)
			articles.PUT("/:id", articleHandler.Update)
			articles.DELETE("/:id", articleHandler.Delete)
			articles.POST("/:id/publish", articleHandler.Publish)
			articles.POST("/:id/unpublish", articleHandler.Unpublish)
		}
	}

	return router
}
