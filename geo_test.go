package main

import (
	"math"
	"testing"
)

func TestHaversineKm(t *testing.T) {
	tests := []struct {
		name      string
		lat1      float64
		lng1      float64
		lat2      float64
		lng2      float64
		want      float64
		tolerance float64
	}{
		{
			name:      "одна и та же точка возвращает 0 км",
			lat1:      55.796127,
			lng1:      49.106414,
			lat2:      55.796127,
			lng2:      49.106414,
			want:      0.0,
			tolerance: 0.0001,
		},
		{
			name:      "Казань: от Кремля до КФУ (около 1.3 км)",
			lat1:      55.798551,
			lng1:      49.106324,
			lat2:      55.790826,
			lng2:      49.121749,
			want:      1.29,
			tolerance: 0.05,
		},
		{
			name:      "симметричность расстояния (A -> B равно B -> A)",
			lat1:      55.790826,
			lng1:      49.121749,
			lat2:      55.798551,
			lng2:      49.106324,
			want:      1.29,
			tolerance: 0.05,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := haversineKm(tt.lat1, tt.lng1, tt.lat2, tt.lng2)
			if math.Abs(got-tt.want) > tt.tolerance {
				t.Errorf("haversineKm() = %v, want %v (tolerance %v)", got, tt.want, tt.tolerance)
			}
		})
	}
}

func TestEstimateTravelMinutes(t *testing.T) {
	tests := []struct {
		name      string
		distKm    float64
		transport string
		want      int
	}{
		{
			name:      "пешком: нулевая дистанция округляется минимум до 1 минуты",
			distKm:    0.0,
			transport: "walk",
			want:      1,
		},
		{
			name:      "пешком: ровно 4.5 км занимает 60 минут",
			distKm:    4.5,
			transport: "walk",
			want:      60,
		},
		{
			name:      "пешком: 1.5 км занимает 20 минут",
			distKm:    1.5,
			transport: "walk",
			want:      20,
		},
		{
			name:      "на такси: ровно 22 км занимает 60 минут",
			distKm:    22.0,
			transport: "taxi",
			want:      60,
		},
		{
			name:      "на такси: 5.5 км занимает 15 минут",
			distKm:    5.5,
			transport: "taxi",
			want:      15,
		},
		{
			name:      "неизвестный тип транспорта использует скорость пешком по умолчанию",
			distKm:    4.5,
			transport: "unknown",
			want:      60,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EstimateTravelMinutes(tt.distKm, tt.transport)
			if got != tt.want {
				t.Errorf("EstimateTravelMinutes(%v, %q) = %v, want %v", tt.distKm, tt.transport, got, tt.want)
			}
		})
	}
}
