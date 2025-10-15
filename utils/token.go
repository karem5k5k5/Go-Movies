package utils

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/karem5k5k5/Go-Movies/database"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type SignedDetails struct {
	UserID    string
	FirstName string
	LastName  string
	Email     string
	Role      string
	jwt.RegisteredClaims
}

var JWT_SECRET = os.Getenv("JWT_SECRET")
var JWT_REFRESH_SECRET = os.Getenv("JWT_REFRESH_SECRET")

var userCollection *mongo.Collection = database.OpenCollection("users")

func GenerateAllTokens(userId, firstName, lastName, email, role string) (string, string, error) {
	claims := &SignedDetails{
		UserID:    userId,
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
		Role:      role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "Go-Movies",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(JWT_SECRET))

	if err != nil {
		return "", "", err
	}

	refreshClaims := &SignedDetails{
		UserID:    userId,
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
		Role:      role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "Go-Movies",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)

	signedRefreshToken, err := refreshToken.SignedString([]byte(JWT_REFRESH_SECRET))

	if err != nil {
		return "", "", err
	}

	return signedToken, signedRefreshToken, nil

}

func UpdateAllToken(userId, token, refreshToken string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)

	defer cancel()

	updatedAt, err := time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))

	if err != nil {
		return err
	}

	updateData := bson.M{
		"$set": bson.M{
			"token":         token,
			"refresh_token": refreshToken,
			"updated_at":    updatedAt,
		},
	}

	_, err = userCollection.UpdateOne(ctx, bson.M{"user_id": userId}, updateData)

	if err != nil {
		return err
	}

	return nil
}

func VerifyToken(tokenString string) (*SignedDetails, error) {

	claims := &SignedDetails{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		return []byte(JWT_SECRET), nil
	})

	if err != nil {
		return nil, err
	}

	_, ok := token.Method.(*jwt.SigningMethodHMAC)

	if !ok {
		return nil, errors.New("invalid signing algorithm")
	}

	if claims.ExpiresAt.Time.Before(time.Now()) {
		return nil, errors.New("expired token")
	}

	return claims, nil
}

func GetAccessToken(c *gin.Context) (string, error) {

	authHeader := c.Request.Header.Get("Authorization")

	if authHeader == "" {
		return "", errors.New("header authorization is required")
	}

	token := authHeader[len("Bearer "):]

	if token == "" {
		return "", errors.New("bearer token is required")
	}

	return token, nil
}
