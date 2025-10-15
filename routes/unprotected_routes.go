package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/karem5k5k5/Go-Movies/controllers"
)

func SetupUnprotectedRoutes(router *gin.Engine) {
	router.GET("/movies", controllers.GetMovies())
	router.POST("/register", controllers.Register())
	router.POST("/login", controllers.Login())
}
