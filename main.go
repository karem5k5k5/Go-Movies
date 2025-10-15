package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/karem5k5k5/Go-Movies/routes"
)

func main() {
	// intiate gin router
	router := gin.Default()

	// test server route
	router.GET("/", func(c *gin.Context) {
		c.String(200, "server is live successfully")
	})

	// setup routes
	routes.SetupProtectedRoutes(router)
	routes.SetupUnprotectedRoutes(router)

	// run server on port 8080
	if err := router.Run(":8080"); err != nil {
		fmt.Println("fail to run the server", err)
	}
}
