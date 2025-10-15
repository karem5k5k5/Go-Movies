package controllers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/karem5k5k5/Go-Movies/database"
	"github.com/karem5k5k5/Go-Movies/models"
	"github.com/tmc/langchaingo/llms/openai"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var movieCollection *mongo.Collection = database.OpenCollection("movies")

var rankingCollection *mongo.Collection = database.OpenCollection("rankings")

var validate = validator.New()

func GetMovies() gin.HandlerFunc {
	return func(c *gin.Context) {
		// initiate a context (request controller) to timeout (clean the context and release its related resources) after 100 seconds
		ctx, cancel := context.WithTimeout(c, 100*time.Second)

		// cancel the context after the function is executed
		defer cancel()

		// initiate a list movies of Movie struct type
		var movies []models.Movie

		// access movies mongodb collection
		cursor, err := movieCollection.Find(ctx, bson.M{})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "failed to fetch movies"})
			return
		}

		// cancel the cursor after the function is executed
		defer cursor.Close(ctx)

		// load the movies from the cursor to movies slice
		err = cursor.All(ctx, &movies)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "failed to decode movies"})
			return
		}

		// send response
		c.JSON(http.StatusOK, gin.H{"success": true, "data": movies})
	}
}

func GetMovie() gin.HandlerFunc {
	return func(c *gin.Context) {
		// initiate a context (request controller) to timeout (clean the context and release its related resources) after 100 seconds
		ctx, cancel := context.WithTimeout(c, 100*time.Second)

		// cancel the context after the function is executed
		defer cancel()

		// get movie imdb_id from req params
		movieID := c.Param("imdb_id")

		if movieID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "movie id is required"})
			return
		}

		// iniate a movie of type Movie struct
		var movie models.Movie

		// get movie from database and decode it into movie
		err := movieCollection.FindOne(ctx, bson.M{"imdb_id": movieID}).Decode(&movie)

		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "movie not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"success": true, "data": movie})
	}
}

func AddMovie() gin.HandlerFunc {
	return func(c *gin.Context) {
		// initiate a context (request controller) to timeout (clean the context and release its related resources) after 100 seconds
		ctx, cancel := context.WithTimeout(c, 100*time.Second)

		// cancel the context after the function is executed
		defer cancel()

		// iniate a movie of type Movie struct
		var movie models.Movie

		// get data from req body and decode it into movie
		err := c.ShouldBindJSON(&movie)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid input"})
			return
		}

		// validate data
		err = validate.Struct(movie)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "validation fail", "details": err.Error()})
			return
		}

		// save movie to database
		result, err := movieCollection.InsertOne(ctx, movie)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "fail to add movie"})
			return
		}

		// send response
		c.JSON(http.StatusCreated, gin.H{"success": true, "message": "movie added successfully", "result": result})
	}
}

func AdminReviewUpdate() gin.HandlerFunc {
	return func(c *gin.Context) {
		// initiate a context (request controller) to timeout (clean the context and release its related resources) after 100 seconds
		ctx, cancel := context.WithTimeout(c, 100*time.Second)

		// cancel the context after the function is executed
		defer cancel()

		// get movie id from req params
		movieId := c.Param("imdb_id")

		if movieId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "movie id is required"})
			return
		}

		// get role from gin context c
		role := c.GetString("role")

		if role == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "fail to get admin role"})
			return
		}

		// admin authorization
		if role != "ADMIN" {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "only admins can update reviews"})
			return
		}

		// define a local req struct
		var req struct {
			AdminReview string `json:"admin_review"`
		}

		// define a local res struct
		var res struct {
			RankingName string `json:"ranking_name"`
			AdminReview string `json:"admin_review"`
		}

		// get data from req and decode it into req struct
		err := c.ShouldBind(&req)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid input"})
			return
		}

		// get ranking from admin review with integrated openai model
		setiment, rankVal, err := GetReviewRanking(req.AdminReview)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "fail to get ranking"})
			log.Println(err)
			return
		}

		// initiate filter and update to update movie in databse
		filter := bson.M{"imdb_id": movieId}

		update := bson.M{
			"$set": bson.M{
				"admin_review": req.AdminReview,
				"ranking": bson.M{
					"ranking_value": rankVal,
					"ranking_name":  setiment,
				},
			},
		}

		// update movie's admin review and ranking in database
		result, err := movieCollection.UpdateOne(ctx, filter, update)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "fail to update admin review and ranking"})
			return
		}

		if result.MatchedCount == 0 {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "movie not found"})
			return
		}

		// update the response to send it to client
		res.AdminReview = req.AdminReview
		res.RankingName = setiment

		// send response
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "movie updated successfully", "data": res})
	}
}

func GetReviewRanking(admin_review string) (string, int, error) {
	rankings, err := GetAllRankings()

	if err != nil {
		return "", 0, err
	}

	sentimentDelimited := ""

	for _, ranking := range rankings {
		if ranking.RankingValue != 999 {
			sentimentDelimited = sentimentDelimited + ranking.RankingName + ","
		}
	}

	sentimentDelimited = strings.Trim(sentimentDelimited, ",")

	// development: loading env from .env file , production: loading env from host service system setup
	err = godotenv.Load(".env")

	if err != nil {
		log.Println("warning: .env file not found")
	}

	openAiApiKey := os.Getenv("OPENAI_API_KEY")

	if openAiApiKey == "" {
		return "", 0, errors.New("fail to read OPENAI_API_KEY")
	}

	// integrate openai model with api key
	llm, err := openai.New(openai.WithToken(openAiApiKey))

	if err != nil {
		return "", 0, err
	}

	basePromptTemplate := os.Getenv("BASE_PROMPT_TEMPLATE")

	if basePromptTemplate == "" {
		return "", 0, errors.New("fail to read BASE_PROMPT_TEMPLATE")
	}

	basePrompt := strings.Replace(basePromptTemplate, "{rankings}", sentimentDelimited, 1)

	// call llm
	response, err := llm.Call(context.Background(), basePrompt+admin_review)

	if err != nil {
		return "", 0, err
	}

	var rankVal int

	// verify response and extract ranking value
	for _, ranking := range rankings {
		if ranking.RankingName == response {
			rankVal = ranking.RankingValue
			break
		}
	}

	return response, rankVal, nil
}

func GetAllRankings() ([]models.Ranking, error) {

	var rankings []models.Ranking

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	cursor, err := rankingCollection.Find(ctx, bson.M{})

	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	err = cursor.All(ctx, &rankings)

	if err != nil {
		return nil, err
	}

	return rankings, nil
}

func GetRecommendedMovies() gin.HandlerFunc {
	return func(c *gin.Context) {
		// initiate a context (request controller) to timeout (clean the context and release its related resources) after 100 seconds
		ctx, cancel := context.WithTimeout(c, 100*time.Second)

		// cancel the context after the function is executed
		defer cancel()

		// get userId from gin context c
		userId := c.GetString("userId")

		if userId == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "fail to get userId"})
			return
		}

		// get user's favourite_genres
		favGenres, err := GetUserFavouriteGeners(userId)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
			return
		}

		// load env
		err = godotenv.Load(".env")

		if err != nil {
			log.Println("warning: .env file not found")
		}

		// get RECOMMENDED_MOVIES_LIMIT
		recommendedMoviesLimitStr := os.Getenv("RECOMMENDED_MOVIES_LIMIT")

		if recommendedMoviesLimitStr == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "fail to get RECOMMENDED_MOVIES_LIMIT from env"})
			return
		}

		// parse RECOMMENDED_MOVIES_LIMIT into int
		recommendedMoviesLimit, err := strconv.ParseInt(recommendedMoviesLimitStr, 10, 32)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "fail to convert RECOMMENDED_MOVIES_LIMIT into int"})
			return
		}

		// initiate find options
		findOptions := options.Find()

		// sort the documents in ascending order from 1 to 5
		findOptions.SetSort(bson.D{{Key: "ranking.ranking_value", Value: 1}})
		findOptions.SetLimit(recommendedMoviesLimit)

		// initiate filter query
		filter := bson.M{"genre.genre_name": bson.M{"$in": favGenres}}

		// fetching recommended movies from database
		cursor, err := movieCollection.Find(ctx, filter, findOptions)

		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "no recommended movies found"})
			return
		}

		defer cursor.Close(ctx)

		// declare recommended movies
		var recommendedMovies []models.Movie

		// decode cursor documents into recommendedMovies
		err = cursor.All(ctx, &recommendedMovies)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "fail to decode cursor into recommendedMovies"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"success": true, "data": recommendedMovies})
	}
}

func GetUserFavouriteGeners(userId string) ([]string, error) {
	// initiate a context (request controller) to timeout (clean the context and release its related resources) after 100 seconds
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)

	// cancel the context after the function is executed
	defer cancel()

	filter := bson.M{"user_id": userId}

	projection := bson.M{
		"favourite_genres.genre_name": 1,
		"_id":                         0,
	}

	opts := options.FindOne().SetProjection(projection)

	var result bson.M

	err := userCollection.FindOne(ctx, filter, opts).Decode(&result)
	//result >> {favourite_genres:[{genre_name:"fiction"},{genre_name:"action"}]}

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return []string{}, errors.New("no favourite_genres found")
		}
		return nil, errors.New("fail to get favourite_genres")
	}

	favGenresArray, ok := result["favourite_genres"].(bson.A)

	if !ok {
		return []string{}, errors.New("fail to retreive favourite_genres array")
	}

	var genreNames []string

	for _, genre := range favGenresArray {
		genreMap, ok := genre.(bson.D)
		if ok {
			for _, elem := range genreMap {
				if elem.Key == "genre_name" {
					name, ok := elem.Value.(string)
					if ok {
						genreNames = append(genreNames, name)
					}
				}
			}
		}
	}

	return genreNames, nil
}
