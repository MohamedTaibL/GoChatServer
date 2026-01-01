package db

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserSearchResult struct {
	ID        uuid.UUID
	Username  string
	CreatedAt time.Time
}

func GetUsersByUsername(db *pgxpool.Pool, username string, group uint32) ([]UserSearchResult, error) { // return 5 by 5 depending on how many times the user hits the bottom while scrolling
	offset := group * 5

	query := `
		SELECT id, username, created_at
		FROM users
		WHERE username ILIKE $1
		ORDER BY 
			CASE 
				WHEN username ILIKE $2 THEN 0
				ELSE 1
			END,
			username
		LIMIT 5 OFFSET $3`

	rows, err := db.Query(context.Background(), query, "%"+username+"%", username+"%", offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []UserSearchResult

	for rows.Next() {
		var user UserSearchResult
		err := rows.Scan(&user.ID, &user.Username, &user.CreatedAt)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}
