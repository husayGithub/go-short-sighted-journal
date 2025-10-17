package model

import "time"

// Record 打卡记录模型
type Record struct {
	ID                   int64     `json:"id"`
	UserID               int64     `json:"user_id"`
	DayIndex             int       `json:"day_index"`
	Date                 time.Time `json:"date"`
	ShortSightedBehavior string    `json:"short_sighted_behavior"`
	DelayedSuccess       string    `json:"delayed_success"`
	LongTermAction       string    `json:"long_term_action"`
	Reflection           string    `json:"reflection"`
	CreatedAt            time.Time `json:"created_at"`
}
