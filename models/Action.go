package models

import (
	"practice-all-mc-rounds/enums"
	"time"
)

type Action struct {
	ActionType enums.Action
	ActionTime time.Time
	UserID     string
}
