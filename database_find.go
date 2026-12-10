package main

import (
	"context"
	"fmt"
	"math/rand"

	"github.com/jackc/pgx/v5"
)

// FindPlaceParams - отбор кандидатов
type FindPlaceParams struct {
	City            string
	Category        string
	Budget          int
	Company         int
	Tags            []string
	ExcludePlaceIDs []int
	UserLat         *float64
	UserLng         *float64
	Transport       string // walk | taxi
	MaxTravelMin    int
}

const roadFactor = 1.3

func FindRandomPlace(ctx context.Context, p FindPlaceParams) (*Place, error) {
	q := `
		SELECT place_id, name, category, city, address, district,
			lat, lng, avg_check, max_group_size, phone, photo_url,
			format, description, open_time::text, close_time::text,
			rating, is_active, COALESCE(tags,'{}'), COALESCE(vibes,'{}')
		FROM places
		WHERE is_active = TRUE
		  AND city = $1
		  AND avg_check <= $2
		  AND max_group_size >= $3
	`
	args := []interface{}{p.City, p.Budget, p.Company}
	n := 4

	if p.Category != "" {
		q += fmt.Sprintf(" AND category = $%d", n)
		args = append(args, p.Category)
		n++
	}
	if len(p.Tags) > 0 {
		q += fmt.Sprintf(" AND tags @> $%d::text[]", n)
		args = append(args, p.Tags)
		n++
	}
	if len(p.ExcludePlaceIDs) > 0 {
		q += fmt.Sprintf(" AND NOT (place_id = ANY($%d))", n)
		args = append(args, p.ExcludePlaceIDs)
		n++
	}

	rows, err := db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type cand struct {
		place  Place
		distKm float64
		mins   int
	}
	var pool []cand

	hasGeo := p.UserLat != nil && p.UserLng != nil
	transport := p.Transport
	if transport == "" {
		transport = "walk"
	}
	maxMin := p.MaxTravelMin
	if maxMin <= 0 {
		maxMin = 9999
	}

	//Собираем всех кандидатов + считаем geo
	for rows.Next() {
		var place Place
		var openTime, closeTime, district, phone, photo, format, desc *string
		if err := rows.Scan(
			&place.PlaceID, &place.Name, &place.Category, &place.City, &place.Address, &district,
			&place.Lat, &place.Lng, &place.AvgCheck, &place.MaxGroupSize, &phone, &photo,
			&format, &desc, &openTime, &closeTime,
			&place.Rating, &place.IsActive, &place.Tags, &place.Vibes,
		); err != nil {
			return nil, err
		}
		place.District, place.Phone, place.PhotoURL = district, phone, photo
		place.Format, place.Description = format, desc
		place.OpenTime, place.CloseTime = openTime, closeTime
		if place.Tags == nil {
			place.Tags = []string{}
		}
		if place.Vibes == nil {
			place.Vibes = []string{}
		}

		c := cand{place: place}
		if hasGeo {
			straight := haversineKm(*p.UserLat, *p.UserLng, place.Lat, place.Lng)
			c.distKm = straight * roadFactor
			c.mins = EstimateTravelMinutes(c.distKm, transport)
			c.place.DistanceKm = &c.distKm
			c.place.TravelMinutes = &c.mins
		}
		pool = append(pool, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(pool) == 0 {
		return nil, pgx.ErrNoRows
	}

	// Фильтрация по MaxTravelMin - ПОСЛЕ цикла
	var within []cand
	if hasGeo {
		for _, c := range pool {
			if c.mins <= maxMin {
				within = append(within, c)
			}
		}
	} else {
		within = pool
	}

	// Fallback если по лимиту пусто - берём ближайшее
	var final []cand
	if len(within) > 0 {
		final = within
	} else if hasGeo {
		// ближайшее по времени
		best := pool[0]
		for _, c := range pool[1:] {
			if c.mins < best.mins {
				best = c
			}
		}
		final = []cand{best}
	} else {
		return nil, pgx.ErrNoRows
	}

	pick := final[rand.Intn(len(final))]
	if hasGeo {
		d := pick.distKm
		m := pick.mins
		pick.place.DistanceKm = &d
		pick.place.TravelMinutes = &m
	}
	return &pick.place, nil
}
