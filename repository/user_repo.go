package repository

import (
	"practice-all-mc-rounds/models"
)

type UserRepo interface {
	GetUserByID(userID string) (*models.User, error)
	AddUser(user *models.User)
}
