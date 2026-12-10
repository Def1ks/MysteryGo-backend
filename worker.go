package main

import (
	"context"
	"log"
	"time"
)

func StartFeedbackWorker(interval, after time.Duration) {
	go func() {
		time.Sleep(20 * time.Second)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			runFeedbackJob(after)
			<-ticker.C
		}
	}()
	log.Printf("Feedback worker: every %s, after %s", interval, after)
}

func runFeedbackJob(after time.Duration) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	rows, err := db.Query(ctx, `
		SELECT h.history_id, u.telegram_id, p.name
		FROM history h
		JOIN users u ON u.user_id = h.user_id
		JOIN places p ON p.place_id = h.place_id
		WHERE h.status = 'accepted'
		  AND h.created_at <= NOW() - $1::interval
		  AND NOT EXISTS (
		      SELECT 1 FROM feedback f WHERE f.history_id = h.history_id
		  )
		ORDER BY h.created_at ASC
		LIMIT 30
	`, after.String())
	if err != nil {
		log.Println("feedback worker query:", err)
		return
	}
	defer rows.Close()

	type item struct {
		historyID  int64
		telegramID int64
		placeName  string
	}
	var list []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.historyID, &it.telegramID, &it.placeName); err != nil {
			continue
		}
		list = append(list, it)
	}

	for _, it := range list {
		if err := SendFeedbackRequest(it.telegramID, it.historyID, it.placeName); err != nil {
			log.Println("feedback send:", err)
			continue
		}
		_, err := db.Exec(ctx, `
			UPDATE history SET status = 'feedback_sent'
			WHERE history_id = $1 AND status = 'accepted'
		`, it.historyID)
		if err != nil {
			log.Println("feedback status update:", err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
