package service

import "practice-all-mc-rounds/models"

type ActionService interface {
	RecordAction(action *models.Action)
	GetUserRate(userID string) (int64, error)
}
