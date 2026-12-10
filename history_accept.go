package main

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func AcceptHistory(ctx context.Context, historyID, telegramID int64) (bool, error) {
	var owner int64
	var status string
	err := db.QueryRow(ctx, `
		SELECT u.telegram_id, h.status
		FROM history h
		JOIN users u ON u.user_id = h.user_id
		WHERE h.history_id = $1
	`, historyID).Scan(&owner, &status)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if owner != telegramID {
		return false, nil
	}
	if status != "issued" && status != "accepted" {
		return true, nil
	}
	_, err = db.Exec(ctx, `
		UPDATE history SET status = 'accepted'
		WHERE history_id = $1 AND status = 'issued'
	`, historyID)
	return err == nil, err
}
