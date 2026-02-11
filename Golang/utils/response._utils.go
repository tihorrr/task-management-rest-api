package utils

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ResponseBody defines the common structure for JSON responses.
type ResponseBody struct {
	StatusCode int    `json:"status_code"`
	Status     string `json:"status"`
	Message    string `json:"message"`
	DevMessage string
	Body       interface{} `json:"body"`
}

// SuccessResponse sends an HTTP 2xx success response.
func SuccessResponse(c *gin.Context, message string, body interface{}) {
	response := ResponseBody{
		StatusCode: http.StatusOK,
		Status:     "success",
		Message:    message,
		Body:       body,
	}
	c.JSON(http.StatusOK, response)
}

func InternalServerErrorResponse(c *gin.Context, err error) {
	var body interface{}

	response := ResponseBody{
		StatusCode: http.StatusInternalServerError,
		Message:    "Internal Server Error",
		DevMessage: err.Error(),
		Body:       body,
	}

	c.JSON(http.StatusInternalServerError, response)
}

type MiddlewareResponseBody struct {
	StatusCode int
	Message    string
	Body       struct{}
}

func RespondWithError(c *gin.Context, code int, message string) {
	response := MiddlewareResponseBody{
		StatusCode: http.StatusUnauthorized,
		Message:    message,
	}
	c.AbortWithStatusJSON(code, response)
}

func ValidationResponse(c *gin.Context, message string) {
	response := ResponseBody{
		StatusCode: http.StatusUnprocessableEntity,
		Message:    message,
		Body:       map[string]interface{}{},
	}
	c.JSON(http.StatusUnprocessableEntity, response)
}

func BadRequestResponse(c *gin.Context, message string, body interface{}) {
	response := ResponseBody{
		StatusCode: http.StatusBadRequest,
		Message:    message,
		Body:       body,
		DevMessage: fmt.Sprintf("%v", body),
	}
	c.JSON(http.StatusBadRequest, response)
}
