package main

import "time"

type User struct {
	UserID     int64     `json:"user_id"`
	TelegramID int64     `json:"telegram_id"`
	Username   *string   `json:"username,omitempty"`
	FirstName  *string   `json:"first_name,omitempty"`
	LastName   *string   `json:"last_name,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type Place struct {
	PlaceID      int       `json:"place_id"`
	Name         string    `json:"name"`
	Category     string    `json:"category"`
	City         string    `json:"city"`
	Address      string    `json:"address"`
	District     *string   `json:"district,omitempty"`
	Lat          float64   `json:"lat"`
	Lng          float64   `json:"lng"`
	AvgCheck     int       `json:"avg_check"`
	MaxGroupSize int       `json:"max_group_size"`
	Phone        *string   `json:"phone,omitempty"`
	PhotoURL     *string   `json:"photo_url,omitempty"`
	Format       *string   `json:"format,omitempty"`
	Description  *string   `json:"description,omitempty"`
	OpenTime     *string   `json:"open_time,omitempty"`
	CloseTime    *string   `json:"close_time,omitempty"`
	Rating       float64   `json:"rating"`
	IsActive     bool      `json:"is_active"`
	Tags         []string  `json:"tags"`
	Vibes          []string  `json:"vibes"`
	DistanceKm     *float64  `json:"distance_km,omitempty"`
	TravelMinutes  *int      `json:"travel_minutes,omitempty"`
	CreatedAt      time.Time `json:"created_at,omitempty"`
	UpdatedAt    time.Time `json:"updated_at,omitempty"`
}

type History struct {
	HistoryID    int64     `json:"history_id"`
	UserID       int64     `json:"user_id"`
	PlaceID      int       `json:"place_id"`
	Mood         string    `json:"mood"`
	BudgetLimit  *int      `json:"budget_limit,omitempty"`
	CompanySize  *int      `json:"company_size,omitempty"`
	Transport    *string   `json:"transport,omitempty"`
	MaxTravelMin *int      `json:"max_travel_min,omitempty"`
	UserLat      *float64  `json:"user_lat,omitempty"`
	UserLng      *float64  `json:"user_lng,omitempty"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	PlaceName    *string   `json:"place_name,omitempty"`
	PlaceAddress *string   `json:"place_address,omitempty"`
}

type Feedback struct {
	FeedbackID    int       `json:"feedback_id"`
	HistoryID     int64     `json:"history_id"`
	PlaceRating   *float64  `json:"place_rating,omitempty"`
	ServiceRating *float64  `json:"service_rating,omitempty"`
	Tags          []string  `json:"tags"`
	Comment       *string   `json:"comment,omitempty"`
	Went          *bool     `json:"went,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type SpinReq struct {
	TelegramID      int64    `json:"telegram_id"`
	Mood            string   `json:"mood"`
	City            string   `json:"city"`
	Budget          int      `json:"budget"`
	Company         int      `json:"company"`
	Transport       string   `json:"transport"`
	MaxTravelMin    int      `json:"max_travel_min"`
	Tags            []string `json:"tags"`
	Lat             *float64 `json:"lat"`
	Lng             *float64 `json:"lng"`
	ExcludePlaceIDs []int    `json:"exclude_place_ids"`
}

type FeedbackReq struct {
	HistoryID     int64    `json:"history_id"`
	TelegramID    int64    `json:"telegram_id"`
	PlaceRating   float64  `json:"place_rating"`
	ServiceRating *float64 `json:"service_rating"`
	Tags          []string `json:"tags"`
	Comment       *string  `json:"comment"`
	Went          *bool    `json:"went"`
}
