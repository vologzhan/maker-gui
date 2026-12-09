package typeconv

func BoolToString(v bool) string {
	if v {
		return "1"
	}
	return ""
}
