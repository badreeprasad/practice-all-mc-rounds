package repository

import (
	"practice-all-mc-rounds/errors"
	"practice-all-mc-rounds/models"
	"sync"
)

type UserRepoInMemoryImpl struct {
	Users map[string]*models.User
	mu    sync.RWMutex
}

func NewUserRepoInMemoryImpl() UserRepo {
	return &UserRepoInMemoryImpl{
		Users: make(map[string]*models.User),
		mu:    sync.RWMutex{},
	}
}

func (a *UserRepoInMemoryImpl) GetUserByID(userID string) (*models.User, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	user, exists := a.Users[userID]

	if !exists {
		return nil, errors.UserNotFoundError
	}
	return user, nil
}

func (a *UserRepoInMemoryImpl) AddUser(user *models.User) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Users[user.ID] = user
}
