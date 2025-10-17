package model

// Quote 激励语模型
type Quote struct {
	ID       int64  `json:"id"`
	DayIndex int    `json:"day_index"`
	Text     string `json:"text"`
}
