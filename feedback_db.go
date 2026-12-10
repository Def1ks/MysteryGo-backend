package main

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func SaveWentOnly(ctx context.Context, historyID, telegramID int64, went bool, reasonTag string) (bool, error) {
	var owner int64
	err := db.QueryRow(ctx, `
		SELECT u.telegram_id FROM history h
		JOIN users u ON u.user_id = h.user_id
		WHERE h.history_id = $1
	`, historyID).Scan(&owner)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if owner != telegramID {
		return false, nil
	}

	tags := []string{}
	var skipReason *string
	if reasonTag != "" {
		tags = []string{reasonTag}
		skipReason = &reasonTag
	}

	_, err = db.Exec(ctx, `
		INSERT INTO feedback (history_id, place_rating, service_rating, tags, comment, went, skip_reason)
		VALUES ($1, NULL, NULL, $2, NULL, $3, $4)
		ON CONFLICT (history_id) DO UPDATE SET
			went = EXCLUDED.went,
			tags = CASE
				WHEN cardinality(EXCLUDED.tags) > 0 THEN EXCLUDED.tags
				ELSE feedback.tags
			END,
			skip_reason = COALESCE(EXCLUDED.skip_reason, feedback.skip_reason)
	`, historyID, tags, went, skipReason)
	if err != nil {
		// fallback без колонки skip_reason
		_, err = db.Exec(ctx, `
			INSERT INTO feedback (history_id, place_rating, service_rating, tags, comment, went)
			VALUES ($1, NULL, NULL, $2, NULL, $3)
			ON CONFLICT (history_id) DO UPDATE SET
				went = EXCLUDED.went,
				tags = CASE
					WHEN cardinality(EXCLUDED.tags) > 0 THEN EXCLUDED.tags
					ELSE feedback.tags
				END
		`, historyID, tags, went)
		if err != nil {
			return false, err
		}
	}

	status := "skipped"
	if went {
		status = "visited"
	}
	_, _ = db.Exec(ctx, `UPDATE history SET status = $2 WHERE history_id = $1`, historyID, status)
	return true, nil
}

func HistoryBelongsTo(ctx context.Context, historyID, telegramID int64) (bool, string, error) {
	var owner int64
	var name string
	err := db.QueryRow(ctx, `
		SELECT u.telegram_id, p.name
		FROM history h
		JOIN users u ON u.user_id = h.user_id
		JOIN places p ON p.place_id = h.place_id
		WHERE h.history_id = $1
	`, historyID).Scan(&owner, &name)
	if err == pgx.ErrNoRows {
		return false, "", nil
	}
	if err != nil {
		return false, "", err
	}
	return owner == telegramID, name, nil
}
