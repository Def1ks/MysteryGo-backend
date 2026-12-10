package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var db *pgxpool.Pool

func InitDB() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return err
	}
	cfg.MaxConns = 10
	cfg.MinConns = 1
	cfg.MaxConnLifetime = time.Hour

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return err
	}
	if err := pool.Ping(ctx); err != nil {
		return err
	}
	db = pool
	return nil
}

func CloseDB() {
	if db != nil {
		db.Close()
	}
}

func EnsureUser(ctx context.Context, telegramID int64, username, firstName, lastName string) (int64, error) {
	var userID int64
	err := db.QueryRow(ctx, `
		INSERT INTO users (telegram_id, username, first_name, last_name)
		VALUES ($1, NULLIF($2,''), NULLIF($3,''), NULLIF($4,''))
		ON CONFLICT (telegram_id) DO UPDATE SET
			username = COALESCE(EXCLUDED.username, users.username),
			first_name = COALESCE(EXCLUDED.first_name, users.first_name),
			last_name = COALESCE(EXCLUDED.last_name, users.last_name)
		RETURNING user_id
	`, telegramID, username, firstName, lastName).Scan(&userID)
	return userID, err
}


type InsertHistoryParams struct {
	UserID       int64
	PlaceID      int
	Mood         string
	BudgetLimit  *int
	CompanySize  *int
	Transport    *string
	MaxTravelMin *int
	UserLat      *float64
	UserLng      *float64
	Status       string
}

func InsertHistory(ctx context.Context, p InsertHistoryParams) (int64, error) {
	var id int64
	err := db.QueryRow(ctx, `
		INSERT INTO history (
			user_id, place_id, mood, budget_limit, company_size,
			transport, max_travel_min, user_lat, user_lng, status
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING history_id
	`, p.UserID, p.PlaceID, p.Mood, p.BudgetLimit, p.CompanySize,
		p.Transport, p.MaxTravelMin, p.UserLat, p.UserLng, p.Status).Scan(&id)
	return id, err
}

func SaveFeedback(ctx context.Context, req FeedbackReq) (bool, error) {
	var owner int64
	err := db.QueryRow(ctx, `
		SELECT u.telegram_id FROM history h
		JOIN users u ON u.user_id = h.user_id
		WHERE h.history_id = $1
	`, req.HistoryID).Scan(&owner)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if owner != req.TelegramID {
		return false, nil
	}
	tags := req.Tags
	if tags == nil {
		tags = []string{}
	}
	_, err = db.Exec(ctx, `
		INSERT INTO feedback (history_id, place_rating, service_rating, tags, comment, went)
		VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (history_id) DO UPDATE SET
			place_rating = EXCLUDED.place_rating,
			service_rating = EXCLUDED.service_rating,
			tags = EXCLUDED.tags,
			comment = EXCLUDED.comment,
			went = EXCLUDED.went
	`, req.HistoryID, req.PlaceRating, req.ServiceRating, tags, req.Comment, req.Went)
	if err != nil {
		return false, err
	}
	_, _ = db.Exec(ctx, `UPDATE history SET status = 'visited' WHERE history_id = $1`, req.HistoryID)
	return true, nil
}
