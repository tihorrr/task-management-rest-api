package services

import (
	"fmt"
	"task-management-service/models"

	"time"

	"github.com/golang-jwt/jwt"
)

var jwtSecret []byte

func init() {

	jwtSecret = []byte("kP6pXPKwJDoeSdCJn8j8ejtFveiueYsLezcDKg5isZ8=")
}

func GenerateToken(user models.User) (string, error) {
	token := jwt.New(jwt.SigningMethodHS256)

	claims := token.Claims.(jwt.MapClaims)
	claims["id"] = user.ID
	claims["name"] = user.Name
	claims["role_id"] = user.RoleId
	// claims["last_name"] = user.LastName
	claims["exp"] = time.Now().Add(time.Hour * 240).Unix() // Token expires in 12 hours
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func ValidateToken(tokenString string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("Invalid token signing method")
		}
		return jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}
	return token, nil
}
