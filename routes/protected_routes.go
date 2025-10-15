package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/karem5k5k5/Go-Movies/controllers"
	"github.com/karem5k5k5/Go-Movies/middleware"
)

func SetupProtectedRoutes(router *gin.Engine) {

	authenticated := router.Group("/movies")

	authenticated.Use(middleware.Authenticate())

	authenticated.GET("/:imdb_id", controllers.GetMovie())
	authenticated.POST("/", controllers.AddMovie())
	authenticated.PATCH("/admin-review/:imdb_id", controllers.AdminReviewUpdate())
	authenticated.GET("/recommended", controllers.GetRecommendedMovies())
	router.POST("/logout", middleware.Authenticate(), controllers.Logout())
}
