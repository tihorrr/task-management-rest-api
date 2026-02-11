package controllers

import (
	"errors"
	"task-management-service/database"
	"task-management-service/dto"
	"task-management-service/models"
	"task-management-service/services"
	"task-management-service/utils"
	"time"

	"encoding/json"

	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
)

func HealthCheck(c *gin.Context) {
	utils.SuccessResponse(c, "Working Fine Changed", map[string]interface{}{})
}

func UserRegister(c *gin.Context) {

	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("UserRegister panicInfo:", panicInfo)
			utils.InternalServerErrorResponse(c, panicInfo.(error))
		}
	}()

	db := database.TaskManagementServiceDB.Begin()
	defer db.Rollback()

	var registerRequest dto.UserRegisterRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&registerRequest); err != nil {
		logrus.Error("Error decoding request body:", err)
		utils.InternalServerErrorResponse(c, err)
		return
	}

	var existingUser models.User
	err := db.Where("email = ? OR mobile = ?", registerRequest.Email, registerRequest.Mobile).
		First(&existingUser).Error

	if err == nil {
		utils.BadRequestResponse(c, "User already registered with this email or mobile number", nil)
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		logrus.Error("Error checking existing user:", err)
		utils.InternalServerErrorResponse(c, err)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(registerRequest.Password), bcrypt.DefaultCost)
	if err != nil {
		logrus.Error("Error hashing password", err)
		utils.InternalServerErrorResponse(c, err)
		return
	}

	user := models.User{
		Name:     registerRequest.Name,
		Email:    registerRequest.Email,
		Mobile:   registerRequest.Mobile,
		Password: string(hashedPassword),
		IsActive: true,
		Address:  registerRequest.Address,
		RoleId:   registerRequest.RoleId,
	}

	if err := db.Create(&user).Error; err != nil {
		logrus.Error("Error saving user to database", err)
		utils.InternalServerErrorResponse(c, err)
		return
	}

	db.Commit()

	utils.SuccessResponse(c, "User registered successfully", nil)
}

func UserLogin(c *gin.Context) {
	defer func() {
		if panicInfo := recover(); panicInfo != nil {
			logrus.Error("UserLogin@ panicInfo:", panicInfo)
			utils.InternalServerErrorResponse(c, panicInfo.(error))
			return
		}
	}()

	var reqBody dto.UserLoginRequest

	json.NewDecoder(c.Request.Body).Decode(&reqBody)

	validationResp := utils.ValidateRequest(c, reqBody)
	if validationResp != nil {
		utils.ValidationResponse(c, validationResp.(string))
		return
	}

	var user models.User
	if err := database.TaskManagementServiceDB.Where("(email = ? OR mobile = ?)", reqBody.Username, reqBody.Username).
		Order("created_at DESC").
		Limit(1).First(&user).Error; err != nil {
		utils.ValidationResponse(c, "Invalid credentials")
		return
	}

	// Check if the user is deactivated
	if !user.IsActive { // This works because GORM converts TINYINT(1) to bool in Go
		utils.ValidationResponse(c, "Account is deactivated. Please contact support.")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(reqBody.Password)); err != nil {
		logrus.Error("CompareHashAndPassword:", err)
		utils.ValidationResponse(c, "Invalid credentials")
		return
	}

	token, err := services.GenerateToken(user)
	if err != nil {
		utils.InternalServerErrorResponse(c, err)
		return
	}

	user.Password = ""
	expirationTime := time.Now().Add(time.Hour * 12) // Token expires in 12 hours
	expirationTimeString := expirationTime.Format(time.RFC3339)
	utils.SuccessResponse(c, "Login successful", map[string]interface{}{
		"token":      token,
		"expires_at": expirationTimeString,
		"user":       user,
	})

}
