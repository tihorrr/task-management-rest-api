package repository

import (
	"task-management-service/database"
	"task-management-service/models"

	"gorm.io/gorm"
)

func FindTaskByTitle(db *gorm.DB, title string) (*models.Task, error) {
	var task models.Task
	err := db.Where("title LIKE ?", "%"+title+"%").First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func CreateTask(db *gorm.DB, task *models.Task) error {
	return db.Create(task).Error
}

func TaskListRepo() *gorm.DB {
	return database.TaskManagementServiceDB.Model(&models.Task{}).Select("*")
}
