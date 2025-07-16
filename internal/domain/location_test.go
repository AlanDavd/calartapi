package domain

import (
	"math"
	"testing"
)

func TestParseLocation(t *testing.T) {
	tests := []struct {
		input   string
		wantLat float64
		wantLon float64
		wantErr bool
	}{
		{"19.4326,-99.1332", 19.4326, -99.1332, false},
		{"0,0", 0, 0, false},
		{"abc,def", 0, 0, true},
		{"19.4326", 0, 0, true},
		{"", 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			loc, err := ParseLocation(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if math.Abs(loc.Lat-tt.wantLat) > 1e-6 {
				t.Errorf("expected lat %v, got %v", tt.wantLat, loc.Lat)
			}
			if math.Abs(loc.Lon-tt.wantLon) > 1e-6 {
				t.Errorf("expected lon %v, got %v", tt.wantLon, loc.Lon)
			}
		})
	}
}

func TestHaversine(t *testing.T) {
	// CDMX to CDMX (should be 0)
	loc1 := Location{Lat: 19.4326, Lon: -99.1332}
	loc2 := Location{Lat: 19.4326, Lon: -99.1332}
	d := Haversine(loc1, loc2)
	if math.Abs(d) > 1e-6 {
		t.Errorf("expected 0, got %v", d)
	}

	// CDMX to New York (approx 3360 km)
	locNY := Location{Lat: 40.7128, Lon: -74.0060}
	d2 := Haversine(loc1, locNY)
	if math.Abs(d2-3360) > 50 { // allow some margin
		t.Errorf("expected ~3360km, got %v", d2)
	}
}
