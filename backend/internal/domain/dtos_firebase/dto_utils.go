package dtos_firebase

func cloneStringPtr(value *string) *string {
	if value == nil {
		return nil
	}
	out := *value
	return &out
}

func cloneFloat64Ptr(value *float64) *float64 {
	if value == nil {
		return nil
	}
	out := *value
	return &out
}

func cloneInt64Ptr(value *int64) *int64 {
	if value == nil {
		return nil
	}
	out := *value
	return &out
}

func stringToPtr(value string) *string {
	if value == "" {
		return nil
	}
	out := value
	return &out
}

func ptrToString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
