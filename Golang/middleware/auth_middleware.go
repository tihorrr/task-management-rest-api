package middleware

import (
	"fmt"
	"net/http"
	"task-management-service/services"
	"task-management-service/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

// func AuthMiddleware() gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		tokenString := c.GetHeader("Authorization")
// 		if tokenString == "" {
// 			utils.RespondWithError(c, http.StatusUnauthorized, "Missing token.")
// 			c.Abort()
// 			return
// 		}

// 		// Validate the token
// 		token, err := services.ValidateToken(tokenString)
// 		if err != nil {
// 			utils.RespondWithError(c, http.StatusUnauthorized, "Unauthorized Access.")
// 			c.Abort()
// 			return
// 		}

// 		// Extract claims from the token
// 		claims := token.Claims.(jwt.MapClaims)

// 		// Set user context based on claims (e.g., user ID, username)
// 		c.Request.Header.Set("user_id", fmt.Sprintf("%v", claims["id"]))
// 		c.Request.Header.Set("user_type", fmt.Sprintf("%v", claims["type"]))
// 		c.Next()
// 	}
// }

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			utils.RespondWithError(c, http.StatusUnauthorized, "Missing token.")
			c.Abort()
			return
		}

		// validate token (your existing function)
		token, err := services.ValidateToken(tokenString)
		if err != nil {
			utils.RespondWithError(c, http.StatusUnauthorized, "Unauthorized Access.")
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			utils.RespondWithError(c, http.StatusUnauthorized, "Invalid token claims.")
			c.Abort()
			return
		}

		// extract values safely
		userID := int(claims["id"].(float64))

		roleID := 0
		if claims["role_id"] != nil {
			roleID = int(claims["role_id"].(float64))
		}

		// store in gin context (NOT headers)
		c.Set("user_id", userID)
		c.Set("role_id", roleID)

		fmt.Println("roleID22222222222222222222", roleID)
		c.Next()
	}
}

func AdminOnlyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		roleVal, exists := c.Get("role_id")
		if !exists {
			utils.RespondWithError(c, http.StatusForbidden, "Role not found")
			c.Abort()
			return
		}

		fmt.Println("roleVal1111", roleVal)

		roleID := roleVal.(int)

		if roleID != 1 {
			utils.RespondWithError(c, http.StatusForbidden, "Admin access required")
			c.Abort()
			return
		}

		c.Next()
	}
}
