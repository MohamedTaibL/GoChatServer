package auth

import (
	"errors"
	"os"
	"time"
	"strings"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

var jwtSecret []byte

func init() {
	godotenv.Load()
	secret := os.Getenv("JWT_SECRET_KEY")
	if secret == "" {
		secret = "your-super-secret-key-change-this-in-production"
	}
	jwtSecret = []byte(secret)
}

type Claims struct {
	UserID               uuid.UUID `json:"user_id"`
	Username             string    `json:"username"`
	jwt.RegisteredClaims           //Makes The struct have fields that should be read ( registered claims conventions)

}

func GenerateToken(userID uuid.UUID, username string) (string, error) {

	expirationTime := time.Now().Add(24 * time.Hour)

	claims := &Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", err
	}

	return tokenString, nil

}

func ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if token.Method.Alg() != "HS256" {
			return nil, errors.New("Invalid signing method")
		}
		return jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, jwt.ErrSignatureInvalid
	}

	return claims, nil

}


func ExtractToken(ctx *gin.Context) (string , error){
	authHeader := ctx.GetHeader("Authorization")

	if (!strings.HasPrefix(authHeader , "Bearer ")){
		return "" , errors.New("invalid authorization")
	}

	token := strings.TrimPrefix(authHeader , "Bearer ")

	if (token == ""){
		return "" , errors.New("Empty token")
	}

	return token , nil
}
