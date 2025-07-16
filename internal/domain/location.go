package domain

import (
	"fmt"
	"math"
	"strings"
)

type Location struct {
	Lat float64
	Lon float64
}

// ParseLocation convierte un string "lat,lon" a Location
func ParseLocation(s string) (Location, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return Location{}, ErrInvalidLocation
	}
	var lat, lon float64
	_, err := fmt.Sscanf(parts[0], "%f", &lat)
	if err != nil {
		return Location{}, err
	}
	_, err = fmt.Sscanf(parts[1], "%f", &lon)
	if err != nil {
		return Location{}, err
	}
	return Location{Lat: lat, Lon: lon}, nil
}

var ErrInvalidLocation = fmt.Errorf("invalid location format")

// Haversine calcula la distancia en km entre dos ubicaciones
func Haversine(a, b Location) float64 {
	const R = 6371 // Radio de la Tierra en km
	dLat := (b.Lat - a.Lat) * math.Pi / 180.0
	dLon := (b.Lon - a.Lon) * math.Pi / 180.0
	lat1 := a.Lat * math.Pi / 180.0
	lat2 := b.Lat * math.Pi / 180.0
	aHav := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Sin(dLon/2)*math.Sin(dLon/2)*math.Cos(lat1)*math.Cos(lat2)
	c := 2 * math.Atan2(math.Sqrt(aHav), math.Sqrt(1-aHav))
	return R * c
}
