package password

import (
	"log"
	"math"
	"unicode"
)

func passwordEntory(password string) string {
	if len(password) < 10 {
		log.Fatal("password must be more than 10 characters")
	}

	// symbols
	hasLower, hasUpper, hasDigit, hasSpecial := false, false, false, false

	for _, ch := range password {
		if unicode.IsLower(ch) {
			hasLower = true
		}
		if unicode.IsUpper(ch) {
			hasUpper = true
		}
		if unicode.IsDigit(ch) {
			hasDigit = true
		}
		if unicode.IsPunct(ch) || unicode.IsSymbol(ch) {
			hasSpecial = true
		}
	}

	// bits
	var charsetSize float64

	if hasLower {
		charsetSize += 26
	}
	if hasUpper {
		charsetSize += 26
	}
	if hasDigit {
		charsetSize += 10
	}
	if hasSpecial {
		charsetSize += 32
	}

	// password entropy
	entropy := 0.0
	entropy = math.Log2(charsetSize) * float64(len(password))

	if entropy < 40 {
		return "Password is too weak"
	}
	if entropy < 60 {
		return "Password is weak"
	}
	if entropy < 80 {
		return "Normal password"
	}
	if entropy < 100 {
		return "Good password"
	} else {
		return "Excellent password"
	}
}

// Password is too weak   | < 40      | `123456`           |
// password is weak       | 40–59     | `abcdefghij`       |
// Normal password        | 60–74     | `abcdefghij1A`     |
// Good password          | 75–89     | `Abcdef1@ghij`     |
// Excellent password     | 90+       | `Aj8@fGk$1pZo`     |
