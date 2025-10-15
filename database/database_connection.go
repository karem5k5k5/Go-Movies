package database

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// connect database
func ConnectDB() *mongo.Client {
	// load .env
	err := godotenv.Load(".env")

	if err != nil {
		log.Println("warning: unable to find .env file")
	}

	// get DATABASE_URI from .env
	MongoDB := os.Getenv("DATABASE_URI")

	if MongoDB == "" {
		log.Fatal("can't read DATABASE_URI")
	}

	fmt.Println("DATABASE_URI:", MongoDB)

	// integrate DATABASE_URI to mongodb client
	clientOptions := options.Client().ApplyURI(MongoDB)

	// connect to mongodb with client options
	client, err := mongo.Connect(clientOptions)

	if err != nil {
		return nil
	}

	return client
}

// get client from DBInstance function
var Client *mongo.Client = ConnectDB()

// open collection in mongodb database
func OpenCollection(collectionName string) *mongo.Collection {
	// load .env
	err := godotenv.Load(".env")

	if err != nil {
		log.Println("warning: unable to find .env file")
	}

	// get database name from .env
	databaseName := os.Getenv("DATABASE_NAME")

	fmt.Println("DATABASE_NAME:", databaseName)

	// load the collection from the database client
	collection := Client.Database(databaseName).Collection(collectionName)

	if collection == nil {
		return nil
	}

	return collection
}
