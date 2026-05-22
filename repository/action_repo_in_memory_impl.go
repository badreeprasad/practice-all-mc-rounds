package repository

import (
	"practice-all-mc-rounds/errors"
	"practice-all-mc-rounds/models"
	"sync"
)

type ActionRepoInMemoryImpl struct {
	actions map[string][]*models.Action
	mu      sync.RWMutex
}

func NewActionRepoInMemory() ActionRepo {
	return &ActionRepoInMemoryImpl{
		actions: make(map[string][]*models.Action),
		mu:      sync.RWMutex{},
	}
}

func (u *ActionRepoInMemoryImpl) RecordActionForUser(action *models.Action) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.actions[action.UserID] = append(u.actions[action.UserID], action)
}

func (u *ActionRepoInMemoryImpl) FindAllActionsByUserID(userID string) ([]*models.Action, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	actions, exists := u.actions[userID]
	if !exists {
		return nil, errors.UserNotFoundError
	}
	return actions, nil
}
