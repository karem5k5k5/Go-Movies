package factory

import (
	"time"

	"github.com/karem5k5k5/Go-Movies/models"
	"github.com/karem5k5k5/Go-Movies/utils"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func CreateUser(userRegister *models.UserRegister) (*models.User, error) {

	var user models.User

	var err error

	// map data from DTO to user
	user.UserID = bson.NewObjectID().Hex()
	user.FirstName = userRegister.FirstName
	user.LastName = userRegister.LastName
	user.Email = userRegister.Email
	user.FavouriteGenres = userRegister.FavouriteGenres
	// hash password
	user.Password, err = utils.HashPassword(userRegister.Password)

	if err != nil {
		return nil, err
	}

	// iniate the rest of data
	user.Role = "USER"
	user.Token = ""
	user.RefreshToken = ""
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	return &user, err
}
