package unit

import "testing"

func TestConverterWithUpstreamUnits(t *testing.T) {
	tests := []struct {
		name  string
		from  string
		to    string
		value float64
		want  float64
	}{
		{"miles to meters", "mi", "m", 1, 1609.344},
		{"meters to miles", "m", "mi", 1609.344, 1},
		{"acres to hectares", "ac", "ha", 1, 0.40468564224},
		{"hectares to acres", "ha", "ac", 0.40468564224, 1},
		{"cubic feet to cubic meters", "ft3", "m3", 1, 0.028316846592},
		{"cubic meters to cubic feet", "m3", "ft3", 0.028316846592, 1},
		{"gallons to liters", "gal", "l", 1, 3.785411784},
		{"liters to gallons", "l", "gal", 3.785411784, 1},
		{"inches of mercury to kilopascals", "in-hg", "kPa", 1, 3.386389},
		{"kilopascals to inches of mercury", "kPa", "in-hg", 3.386389, 1},
		{"kilometers per hour to miles per hour", "km/h", "mi/h", 1.609344, 1},
		{"miles per hour to kilometers per hour", "mi/h", "km/h", 1, 1.609344},
		{"negative kilometers per hour to miles per hour", "km/h", "mi/h", -16.09344, -10},
		{"same kilometers per hour", "km/h", "km/h", 12.5, 12.5},
		{"same miles per hour", "mi/h", "mi/h", 12.5, 12.5},
		{"meters to US survey feet", "m", "ft-us", 1200, 3937},
		{"US survey feet to meters", "ft-us", "m", 3937, 1200},
		{"zero meters to US survey feet", "m", "ft-us", 0, 0},
		{"same US survey feet", "ft-us", "ft-us", 12.5, 12.5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewConverter(tt.value).From(tt.from).To(tt.to)
			if err != nil {
				t.Fatalf("converting %s to %s: %v", tt.from, tt.to, err)
			}
			assertFloatEqual(t, tt.want, got)
		})
	}
}

func TestConverterRejectsIncompatibleSpeedAndSurveyFoot(t *testing.T) {
	tests := []struct {
		from string
		to   string
	}{
		{"km/h", "km"},
		{"mi/h", "mi"},
		{"km", "km/h"},
		{"mi", "mi/h"},
		{"ft-us", "ft3"},
		{"l", "ft-us"},
	}
	for _, tt := range tests {
		t.Run(tt.from+" to "+tt.to, func(t *testing.T) {
			_, err := NewConverter(1).From(tt.from).To(tt.to)
			if err != ErrConversion {
				t.Fatalf("got error %v, want %v", err, ErrConversion)
			}
		})
	}
}
