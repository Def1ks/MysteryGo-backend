package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func RegisterRoutes() {
	http.HandleFunc("/api/health", cors(handleHealth))
	http.HandleFunc("/api/spin", cors(handleSpin))
	http.HandleFunc("/api/feedback", cors(handleFeedback))
	http.HandleFunc("/api/history", cors(handleAPIHistory))
	http.HandleFunc("/api/history/", cors(handleHistorySubroutes))
}

func cors(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func handleHistorySubroutes(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/history/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 2 && parts[1] == "accept" && r.Method == http.MethodPost {
		id, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil || id <= 0 {
			writeJSON(w, 400, map[string]string{"error": "invalid history id"})
			return
		}
		var body struct {
			TelegramID int64 `json:"telegram_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.TelegramID == 0 {
			writeJSON(w, 400, map[string]string{"error": "telegram_id required"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		ok, err := AcceptHistory(ctx, id, body.TelegramID)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "db error"})
			return
		}
		if !ok {
			writeJSON(w, 403, map[string]string{"error": "forbidden"})
			return
		}
		writeJSON(w, 200, map[string]string{"status": "accepted"})
		return
	}
	writeJSON(w, 404, map[string]string{"error": "not found"})
}

func handleSpin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		return
	}
	var req SpinReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return
	}
	if req.TelegramID == 0 || req.City == "" {
		writeJSON(w, 400, map[string]string{"error": "telegram_id and city required"})
		return
	}
	if req.Mood == "" {
		req.Mood = "random"
	}
	if req.Budget <= 0 {
		req.Budget = 5000
	}
	if req.Company <= 0 {
		req.Company = 1
	}

	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	userID, err := EnsureUser(ctx, req.TelegramID, "", "", "")
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "user error"})
		return
	}

	cat := ""
	moodStore := req.Mood
	switch req.Mood {
	case "food", "gastro":
		cat = "gastro"
		moodStore = "food"
	case "night":
		cat = "night"
	case "active":
		cat = "active"
	case "random":
		cat = ""
		moodStore = "random"
	}

	place, err := FindRandomPlace(ctx, FindPlaceParams{
		City:            req.City,
		Category:        cat,
		Budget:          req.Budget,
		Company:         req.Company,
		Tags:            req.Tags,
		ExcludePlaceIDs: req.ExcludePlaceIDs,
		UserLat:         req.Lat,
		UserLng:         req.Lng,
		Transport:       req.Transport,
		MaxTravelMin:    req.MaxTravelMin,
	})
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "Нет мест по фильтрам или слишком далеко. Ослабь настройки или лимит времени в пути."})
		return
	}

	histID, err := InsertHistory(ctx, InsertHistoryParams{
		UserID: userID, PlaceID: place.PlaceID, Mood: moodStore,
		BudgetLimit: &req.Budget, CompanySize: &req.Company,
		Transport: &req.Transport, MaxTravelMin: &req.MaxTravelMin,
		UserLat: req.Lat, UserLng: req.Lng, Status: "issued",
	})
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "history error"})
		return
	}

	writeJSON(w, 200, map[string]interface{}{
		"history_id":     histID,
		"place":          place,
		"travel_minutes": place.TravelMinutes,
		"distance_km":    place.DistanceKm,
	})
}

func handleFeedback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		return
	}
	var req FeedbackReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return
	}
	if req.HistoryID == 0 || req.TelegramID == 0 {
		writeJSON(w, 400, map[string]string{"error": "history_id and telegram_id required"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	ok, err := SaveFeedback(ctx, req)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "db error"})
		return
	}
	if !ok {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func handleAPIHistory(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("telegram_id")
	if raw == "" {
		raw = r.URL.Query().Get("user_id")
	}
	tgID, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || tgID == 0 {
		writeJSON(w, 400, map[string]string{"error": "telegram_id required"})
		return
	}
	items, err := GetUserHistory(r.Context(), tgID, 30)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "db error"})
		return
	}
	if items == nil {
		items = []History{}
	}
	writeJSON(w, 200, map[string]interface{}{"telegram_id": tgID, "items": items})
}
