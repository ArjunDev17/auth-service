package model

// User represents a simple user model used by auth service.
// In production, you'd fetch this from user DB or the onboarding service.
type User struct {
	ID       string `json:"id"`       // unique user id
	Email    string `json:"email"`    // user email
	Password string `json:"password"` // hashed password
	Role     string `json:"role"`     // user role e.g., "USER", "ADMIN"
}
