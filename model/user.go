package model

import "time"

// User 用户模型
type User struct {
	ID        int64     `json:"id"`
	OpenID    string    `json:"openid"`
	Nickname  string    `json:"nickname"`
	CreatedAt time.Time `json:"created_at"`
}
