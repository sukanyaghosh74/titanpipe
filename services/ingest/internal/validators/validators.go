package validators

import "regexp"

func ValidateDefault(record string) bool {
	// Simple stub: always valid
	return true
}

func ValidatePII(record string) bool {
	// TODO: Add regex for emails, phone numbers, etc
	emailRegex := regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}`)
	return !emailRegex.MatchString(record)
}
