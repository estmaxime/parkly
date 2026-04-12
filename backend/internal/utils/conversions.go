package utils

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
