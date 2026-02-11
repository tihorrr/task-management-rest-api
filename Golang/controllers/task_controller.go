package controllers

import (
	"encoding/json"
	"fmt"
	"strings"
	"task-management-service/services"

	"task-management-service/dto"
	"task-management-service/utils"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func CreateTask(c *gin.Context) {

	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("CreateTask panic:", panicInfo)
			utils.InternalServerErrorResponse(c, fmt.Errorf("%v", panicInfo))
		}
	}()

	var reqBody dto.CreateTaskRequest

	if err := c.ShouldBindJSON(&reqBody); err != nil {
		utils.ValidationResponse(c, err.Error())
		return
	}

	err := services.CreateTaskService(reqBody)
	if err != nil {

		if strings.Contains(err.Error(), "already created") {
			utils.BadRequestResponse(c, err.Error(), nil)
			return
		}

		utils.InternalServerErrorResponse(c, err)
		return
	}

	utils.SuccessResponse(c, "Task stored successfully", nil)
}

func TaskList(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("TaskList panic:", panicInfo)
			utils.InternalServerErrorResponse(c, panicInfo.(error))
		}
	}()

	var req dto.TaskListRequest

	if err := json.NewDecoder(c.Request.Body).Decode(&req); err != nil {
		logrus.Error("Error decoding request body:", err)
		utils.InternalServerErrorResponse(c, err)
		return
	}

	response, totalCount, err := services.TaskListService(req)
	if err != nil {
		logrus.Error("TaskList@ServiceError:", err)
		utils.InternalServerErrorResponse(c, err)
		return
	}

	utils.SuccessResponse(c, "Task List Fetched Successfully", map[string]interface{}{
		"data":           response,
		"total_count":    totalCount,
		"filtered_count": len(response),
	})
}
