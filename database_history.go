package main

import (
	"context"
	"time"
)

// GetUserHistory только принятые / с отзывом
func GetUserHistory(ctx context.Context, telegramID int64, limit int) ([]History, error) {
	if limit <= 0 {
		limit = 5
	}
	if limit > 50 {
		limit = 50
	}
	rows, err := db.Query(ctx, `
		SELECT h.history_id, h.user_id, h.place_id, h.mood, h.status, h.created_at,
		       p.name, p.address, p.city
		FROM history h
		JOIN users u ON u.user_id = h.user_id
		JOIN places p ON p.place_id = h.place_id
		WHERE u.telegram_id = $1
		  AND h.status IN ('accepted', 'feedback_sent', 'visited', 'skipped')
		ORDER BY h.created_at DESC
		LIMIT $2
	`, telegramID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []History
	for rows.Next() {
		var h History
		var name, address, city string
		if err := rows.Scan(
			&h.HistoryID, &h.UserID, &h.PlaceID, &h.Mood, &h.Status, &h.CreatedAt,
			&name, &address, &city,
		); err != nil {
			return nil, err
		}
		h.PlaceName = &name
		h.PlaceAddress = &address
		h.CreatedAt = toCityLocal(h.CreatedAt, city)
		items = append(items, h)
	}
	return items, rows.Err()
}

func toCityLocal(t time.Time, city string) time.Time {
	locName := "Europe/Moscow"
	if city == "ufa" {
		locName = "Asia/Yekaterinburg"
	}
	loc, err := time.LoadLocation(locName)
	if err != nil {
		return t
	}
	return t.In(loc)
}
