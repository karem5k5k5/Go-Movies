package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/karem5k5k5/Go-Movies/database"
	"github.com/karem5k5k5/Go-Movies/factory"
	"github.com/karem5k5k5/Go-Movies/models"
	"github.com/karem5k5k5/Go-Movies/utils"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var userCollection *mongo.Collection = database.OpenCollection("users")

func Register() gin.HandlerFunc {
	return func(c *gin.Context) {
		// initiate a context (request controller) to timeout (clean the context and release its related resources) after 100 seconds
		ctx, cancel := context.WithTimeout(c, 100*time.Second)

		// cancel the context after the function is executed
		defer cancel()

		// declare a user register DTO
		var userRegister models.UserRegister

		// get data from req body and decode it into user register DTO
		err := c.ShouldBindJSON(&userRegister)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid input"})
			return
		}

		// validate data
		err = validate.Struct(userRegister)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "validation fail", "details": err.Error()})
			return
		}

		// check user existence
		count, err := userCollection.CountDocuments(ctx, bson.M{"email": userRegister.Email})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "fail to check users into database"})
			return
		}

		if count > 0 {
			c.JSON(http.StatusConflict, gin.H{"success": false, "message": "user already exists"})
			return
		}

		// prepare user data - factory
		user, err := factory.CreateUser(&userRegister)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "fail to prepare user data"})
			return
		}

		// save user to database
		result, err := userCollection.InsertOne(ctx, *user)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "fail to save user into database"})
			return
		}

		// send response
		c.JSON(http.StatusCreated, gin.H{"success": true, "message": "user created successfully", "result": result})
	}
}

func Login() gin.HandlerFunc {
	return func(c *gin.Context) {
		// initiate a context (request controller) to timeout (clean the context and release its related resources) after 100 seconds
		ctx, cancel := context.WithTimeout(c, 100*time.Second)

		// cancel the context after the function is executed
		defer cancel()

		// declare userLogin DTO
		var userLogin models.UserLogin

		// get data from req body and decode it into userLogin DTO
		err := c.ShouldBindJSON(&userLogin)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid input"})
			return
		}

		// declare a user of type User struct
		var user models.User

		// check user existence in database and deocode it into user
		err = userCollection.FindOne(ctx, bson.M{"email": userLogin.Email}).Decode(&user)

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "invalid credentials"})
			return
		}

		// compare password
		isMatch := utils.ComparePassword(user.Password, userLogin.Password)

		if !isMatch {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "invalid credentials"})
			return
		}

		// generate tokens
		token, refreshToken, err := utils.GenerateAllTokens(user.UserID, user.FirstName, user.LastName, user.Email, user.Role)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "fail to generate tokens"})
			return
		}

		// save tokens to database
		err = utils.UpdateAllToken(user.UserID, token, refreshToken)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "fail to save tokens to database"})
			return
		}

		// prepare user response data
		var userResponse = models.UserResponse{
			UserID:          user.UserID,
			FirstName:       user.FirstName,
			LastName:        user.LastName,
			Email:           user.Email,
			Role:            user.Role,
			FavouriteGenres: user.FavouriteGenres,
			Token:           token,
			RefreshToken:    refreshToken,
		}

		// send response
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "login successfully", "data": userResponse})
	}
}

func Logout() gin.HandlerFunc {
	return func(c *gin.Context) {
		// initiate a context (request controller) to timeout (clean the context and release its related resources) after 100 seconds
		ctx, cancel := context.WithTimeout(c, 100*time.Second)

		// cancel the context after the function is executed
		defer cancel()

		// get userId from gin context c
		userId := c.GetString("userId")

		if userId == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "fail to get userId from context"})
			return
		}

		// initiate update time
		updatedAt, err := time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "fail to update time"})
			return
		}

		// initiate update data and destroy tokens
		updateData := bson.M{
			"$set": bson.M{
				"token":         "",
				"refresh_token": "",
				"updated_at":    updatedAt,
			},
		}

		// find user by user_id and update
		result := userCollection.FindOneAndUpdate(ctx, bson.M{"user_id": userId}, updateData)

		if !result.Acknowledged {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "user not found"})
			return
		}

		//send response
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "logout successfully"})
	}
}
