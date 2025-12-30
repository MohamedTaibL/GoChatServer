package handlers

import (
	"myproject/internal/auth"
	"net/http"
	"regexp"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var emailRegex = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

func isStrongPassword(p string) bool {
	if len(p) < 8 {
		return false
	}

	var hasUpper, hasLower, hasDigit bool

	for _, ch := range p {
		switch {
		case ch >= 'A' && ch <= 'Z':
			hasUpper = true
		case ch >= 'a' && ch <= 'z':
			hasLower = true
		case ch >= '0' && ch <= '9':
			hasDigit = true
		}
	}

	return hasUpper && hasLower && hasDigit
}

type SignUpRequest struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}



func Signup(db *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req SignUpRequest
		if err := ctx.BindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid request structure.",
			})

			return

		}

		if !emailRegex.MatchString(req.Email) {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid email format.",
			})

			return

		}

		if !isStrongPassword(req.Password) {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "Weak Password.",
			})

			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": "Internal Server Processing Error",
			})
		}

		_, err = db.Exec(
			ctx,
			`INSERT INTO users (email, username, password_hash)
			 VALUES ($1, $2, $3)`,
			req.Email,
			req.Username,
			hash,
		)

		if err != nil {
			ctx.JSON(http.StatusConflict, gin.H{
				"error": "email or username already exist",
			})
			return
		}

		ctx.JSON(http.StatusCreated, gin.H{
			"message": "user created successfuly",
		})

	}

}

func Login(db *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req LoginRequest

		if err := ctx.BindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid request body",
			})
			return
		}

		var storedHash string
		var userID uuid.UUID
		err := db.QueryRow(ctx, "SELECT id, password_hash FROM users WHERE username = $1", req.Username).Scan(&userID, &storedHash)

		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid credentials",
			})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(req.Password)); err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid credentials",
			})

			return
		}

		//Generate the token
		token, err := auth.GenerateToken(userID, req.Username)

		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to generate token",
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"message": "login successful",
			"token":   token,
		})
	}
}


func Validate(ctx *gin.Context){
	var token string
	{
		t, err := auth.ExtractToken(ctx)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization"})
			ctx.Abort()
			return
		}
		token = t
	}

	_ , err := auth.ValidateToken(token) 

	if (err != nil){
		ctx.JSON(http.StatusUnauthorized , gin.H{
			"error" : "Invalid authorization",
		})

		return
	}

	ctx.JSON(http.StatusOK , gin.H{
		"message" : "you're in!",
	})
	



	//For now i'll just authorize 

	ctx.JSON(http.StatusOK , gin.H{
		"message" : "You're good.",
	})


		


}