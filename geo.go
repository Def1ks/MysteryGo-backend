package main

import "math"

func haversineKm(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6371.0
	toRad := func(d float64) float64 { return d * math.Pi / 180 }
	dLat := toRad(lat2 - lat1)
	dLng := toRad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

func EstimateTravelMinutes(distKm float64, transport string) int {
	speed := 4.5 // walk km/h
	if transport == "taxi" {
		speed = 22.0
	}
	if speed <= 0 {
		speed = 4.5
	}
	mins := int(math.Ceil(distKm / speed * 60))
	if mins < 1 {
		mins = 1
	}
	return mins
}
