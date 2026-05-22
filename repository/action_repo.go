package repository

import "practice-all-mc-rounds/models"

type ActionRepo interface {
	RecordActionForUser(action *models.Action)
	FindAllActionsByUserID(userID string) ([]*models.Action, error)
}
