package handlers

import (
	"myproject/internal/db"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func SearchUsers(database *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := ValidateHelper(ctx); err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized!",
			})
			return
		}

		username := ctx.Query("username")
		groupStr := ctx.DefaultQuery("group", "0")

		group, err := strconv.ParseUint(groupStr, 10, 32)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid group parameter",
			})
			return
		}

		users, err := db.GetUsersByUsername(database, username, uint32(group))
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to search users",
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"users": users,
		})
	}
}
