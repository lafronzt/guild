package utils

// Truncate returns s truncated to maxChars, appending a marker if truncated.
func Truncate(s string, maxChars int, label string) string {
	if len(s) <= maxChars {
		return s
	}
	marker := ""
	if label != "" {
		marker = "\n[" + label + " truncated: " + itoa(maxChars) + " shown of " + itoa(len(s)) + " chars]\n"
	}
	return s[:maxChars] + marker
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	buf := make([]byte, 0, 20)
	for n > 0 {
		buf = append([]byte{byte('0' + n%10)}, buf...)
		n /= 10
	}
	return string(buf)
}
