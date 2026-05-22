package service

import (
	"practice-all-mc-rounds/models"
	"practice-all-mc-rounds/repository"
	"sync"
	"time"
)

type ActionServiceImpl struct {
	userRepo   repository.UserRepo
	actionRepo repository.ActionRepo
}

var (
	userRepoInMemoryImplInstance ActionService
	once                         sync.Once
)

func GetActionSrvice(userRepo repository.UserRepo, actionRepo repository.ActionRepo) ActionService {
	once.Do(func() {
		userRepoInMemoryImplInstance = &ActionServiceImpl{
			userRepo:   userRepo,
			actionRepo: actionRepo,
		}
	})
	return userRepoInMemoryImplInstance
}

func (ac *ActionServiceImpl) RecordAction(action *models.Action) {
	ac.actionRepo.RecordActionForUser(action)
}

func (ac *ActionServiceImpl) GetUserRate(userID string) (int64, error) {
	userActions, err := ac.actionRepo.FindAllActionsByUserID(userID)
	if err != nil {
		return 0, err
	}
	var rate int64
	for _, action := range userActions {
		if action.ActionTime.After(time.Now().Add(-time.Minute)) {
			rate++
		}
	}
	return rate, nil
}
