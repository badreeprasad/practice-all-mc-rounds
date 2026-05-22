package main

import (
	"fmt"
	"practice-all-mc-rounds/enums"
	"practice-all-mc-rounds/models"
	"practice-all-mc-rounds/repository"
	"practice-all-mc-rounds/service"
	"time"
)

func main() {
	userRepo := repository.NewUserRepoInMemoryImpl()
	actionRepo := repository.NewActionRepoInMemory()
	actionService := service.GetActionSrvice(userRepo, actionRepo)
	action1 := &models.Action{
		ActionType: enums.SearchAction,
		ActionTime: time.Now(),
		UserID:     "1",
	}
	actionService.RecordAction(action1)
	action2 := &models.Action{
		ActionType: enums.ClickAction,
		ActionTime: time.Now(),
		UserID:     "1",
	}
	actionService.RecordAction(action2)
	fmt.Println(actionService.GetUserRate("1"))

}
