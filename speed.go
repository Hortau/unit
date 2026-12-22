package unit

// Speed represents a unit of speed (in meters per second, m/s)
type Speed Unit

// ...
const (
	MetersPerSecond   Speed = 1e0
	KilometersPerHour       = MetersPerSecond * (1000.0 / 3600.0)
	FeetPerSecond           = MetersPerSecond * 0.3048
	MilesPerHour            = MetersPerSecond * 0.44704
	Knot                    = MetersPerSecond * (1852.0 / 3600.0)
	SpeedOfLight            = MetersPerSecond * 299792458
)

// MetersPerSecond returns the speed in m/s
func (s Speed) MetersPerSecond() float64 {
	return float64(s)
}

// FromKilometersPerHour returns a value in km/h for conversion.
func FromKilometersPerHour(val float64) Value {
	return Value{val * float64(KilometersPerHour), speed}
}

func toKilometersPerHour(value Value) (float64, error) {
	if value.unit != speed {
		return 0, ErrConversion
	}
	return Speed(value.val).KilometersPerHour(), nil
}

// KilometersPerHour returns the speed in km/h
func (s Speed) KilometersPerHour() float64 {
	return float64(s / KilometersPerHour)
}

// FeetPerSecond returns the speed in ft/s
func (s Speed) FeetPerSecond() float64 {
	return float64(s / FeetPerSecond)
}

// FromMilesPerHour returns a value in mph for conversion.
func FromMilesPerHour(val float64) Value {
	return Value{val * float64(MilesPerHour), speed}
}

func toMilesPerHour(value Value) (float64, error) {
	if value.unit != speed {
		return 0, ErrConversion
	}
	return Speed(value.val).MilesPerHour(), nil
}

// MilesPerHour returns the speed in mph
func (s Speed) MilesPerHour() float64 {
	return float64(s / MilesPerHour)
}

// Knots returns the speed in knots
func (s Speed) Knots() float64 {
	return float64(s / Knot)
}

// SpeedOfLight returns the speed in c
func (s Speed) SpeedOfLight() float64 {
	return float64(s / SpeedOfLight)
}
