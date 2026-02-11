package middleware

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()
		requestLogger := logrus.New()

		// Create a log file
		logFileName := "request.log"
		logFile, err := os.OpenFile(logFileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err == nil {
			// Configure Logrus to write to both the console and the log file
			requestLogger.SetOutput(io.MultiWriter(os.Stdout, logFile))
		} else {
			requestLogger.Warn("Failed to log to file. Using default stderr.")
		}

		defer logFile.Close()

		c.Next()

		duration := time.Since(startTime)

		requestLogger.WithFields(logrus.Fields{
			"method":      c.Request.Method,
			"url":         c.Request.URL.String(),
			"ip":          c.ClientIP(),
			"status":      c.Writer.Status(),
			"errors":      c.Errors.String(),
			"duration":    duration,
			"formData":    getRequestData(c),
			"queryParams": getQueryParams(c),
		}).Info("RequestLog::")
	}
}

func getRequestData(c *gin.Context) map[string]interface{} {
	requestData := make(map[string]interface{})

	if c.Request.Method == "POST" {
		contentType := c.Request.Header.Get("Content-Type")

		switch contentType {
		case "application/json":
			var jsonMap map[string]interface{}
			if err := json.NewDecoder(c.Request.Body).Decode(&jsonMap); err == nil {
				requestData = jsonMap
			}
		default:
			err := c.Request.ParseMultipartForm(32 << 20)
			if err == nil {
				for key, values := range c.Request.MultipartForm.Value {
					requestData[key] = values
				}
				for key, files := range c.Request.MultipartForm.File {
					fileInfo := make([]map[string]string, 0)
					for _, file := range files {
						fileInfo = append(fileInfo, map[string]string{
							"filename": file.Filename,
							"size":     fmt.Sprintf("%d", file.Size),
						})
					}
					requestData[key] = fileInfo
				}
			}
		}
	}

	return requestData
}

func getQueryParams(c *gin.Context) map[string]interface{} {
	queryParams := make(map[string]interface{})

	if c.Request.Method == "GET" {
		queryValues := c.Request.URL.Query()
		for key, values := range queryValues {
			queryParams[key] = values
		}
	}

	return queryParams
}
