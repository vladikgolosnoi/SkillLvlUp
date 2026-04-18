package entity

import "time"

type User struct {
	ID             int64     `json:"id"`
	Email          string    `json:"email"`
	Password       string    `json:"-"`
	Name           string    `json:"name"`
	AvatarURL      string    `json:"avatar_url,omitempty"`
	Preferences    []string  `json:"preferences,omitempty"`
	SecretQuestion string    `json:"secret_question"`
	SecretAnswer   string    `json:"-"`
	CreatedAt      time.Time `json:"created_at"`
}
