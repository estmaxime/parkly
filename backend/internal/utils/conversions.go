package utils

import "math"

func degToRad(d float64) float64 { return d * math.Pi / 180 }

func StringValue(value *string) string {
	if value != nil {
		return *value
	}
	return ""
}

func Float64Value(value *float64) float64 {
	if value != nil {
		return *value
	}
	return 0
}

func ToStringPtr(s string) *string {
	if s == "" {
		return nil
	}
	v := s
	return &v
}

func Float64Ptr(v float64) *float64 {
	return &v
}

func Int64Ptr(v int64) *int64 {
	return &v
}

func HasStringValue(value *string) bool {
	return value != nil && *value != ""
}

// HaversineMeters calculates the distance in meters between two points specified by their latitude and longitude using the Haversine formula.
func HaversineMeters(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6_371_000
	dLat := degToRad(lat2 - lat1)
	dLng := degToRad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(degToRad(lat1))*math.Cos(degToRad(lat2))*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	return R * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}
