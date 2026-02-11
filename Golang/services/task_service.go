package services

import (
	"errors"
	"fmt"
	"task-management-service/database"
	"task-management-service/dto"
	"task-management-service/models"
	"task-management-service/repository"
	"time"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

func CreateTaskService(req dto.CreateTaskRequest) error {

	db := database.TaskManagementServiceDB.Begin()

	_, err := repository.FindTaskByTitle(db, req.Title)

	if err == nil {
		db.Rollback()
		return fmt.Errorf("task already created with this title")
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		db.Rollback()
		return err
	}

	task := models.Task{
		Title:       req.Title,
		Description: req.Description,
		Status:      "pending",
	}

	if err := repository.CreateTask(db, &task); err != nil {
		db.Rollback()
		return err
	}

	if err := db.Commit().Error; err != nil {
		return err
	}

	go func(t models.Task) {
		logrus.Info("Background task started for taskID:", t.ID)
		time.Sleep(2 * time.Second)
		logrus.Info("Background task finished for taskID:", t.ID)

	}(task)

	return nil
}

func TaskListService(requestBody dto.TaskListRequest) ([]dto.TaskListResponse, int64, error) {

	query := repository.TaskListRepo()

	if requestBody.Status != "" {
		query = query.Where("status = ?", requestBody.Status)
	}

	if requestBody.Title != "" {
		query = query.Where("title ILIKE ?", "%"+requestBody.Title+"%")
	}

	var totalCount int64
	if err := query.Count(&totalCount).Error; err != nil {
		return nil, 0, err
	}

	if requestBody.Limit > 0 {
		query = query.Limit(requestBody.Limit)
	}

	if requestBody.Offset > 0 {
		query = query.Offset(requestBody.Offset)
	}

	var tasks []dto.TaskListResponse
	if err := query.Scan(&tasks).Error; err != nil {
		return nil, 0, err
	}

	return tasks, totalCount, nil
}
