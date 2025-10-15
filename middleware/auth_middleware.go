package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/karem5k5k5/Go-Movies/database"
	"github.com/karem5k5k5/Go-Movies/models"
	"github.com/karem5k5k5/Go-Movies/utils"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var userCollection *mongo.Collection = database.OpenCollection("users")

func Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		// initiate a context (request controller) to timeout (clean the context and release its related resources) after 100 seconds
		ctx, cancel := context.WithTimeout(c, 100*time.Second)

		// cancel the context after the function is executed
		defer cancel()

		// get token from req header
		token, err := utils.GetAccessToken(c)

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"success": "false", "message": err.Error()})
			c.Abort()
			return
		}

		// verify token and get claims
		claims, err := utils.VerifyToken(token)

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"success": "false", "message": "invalid token"})
			c.Abort()
			return
		}

		// check user existence
		var user models.User

		err = userCollection.FindOne(ctx, bson.M{"user_id": claims.UserID}).Decode(&user)

		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"success": "false", "message": "user not found"})
			c.Abort()
			return
		}

		// check tokens activation
		if user.Token != token {
			c.JSON(http.StatusUnauthorized, gin.H{"success": "false", "message": "invalid token"})
			c.Abort()
			return
		}

		// pass user's claims to gin context c
		c.Set("userId", claims.UserID)
		c.Set("role", claims.Role)

		// call next
		c.Next()
	}
}
