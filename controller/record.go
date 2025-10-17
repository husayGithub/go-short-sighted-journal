package controller

import (
	"net/http"
	"time"

	"github.com/hzy/go-short-sighted-journal/db"

	"github.com/gin-gonic/gin"
)

type RecordInput struct {
	UserID               int64  `json:"user_id"`
	DayIndex             int    `json:"day_index"`
	ShortSightedBehavior string `json:"short_sighted_behavior"`
	DelayedSuccess       string `json:"delayed_success"`
	LongTermAction       string `json:"long_term_action"`
	Reflection           string `json:"reflection"`
}

// CreateRecord 创建打卡记录
func CreateRecord(c *gin.Context) {
	var input RecordInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err := db.DB.Exec(`INSERT INTO records (user_id, day_index, date, short_sighted_behavior, delayed_success, long_term_action, reflection, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		input.UserID, input.DayIndex, time.Now(), input.ShortSightedBehavior, input.DelayedSuccess, input.LongTermAction, input.Reflection, time.Now())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "打卡成功"})
}

// ListRecords 获取打卡记录列表
func ListRecords(c *gin.Context) {
	userID := c.Query("user_id")
	rows, err := db.DB.Query("SELECT day_index, short_sighted_behavior, delayed_success, long_term_action, reflection, date FROM records WHERE user_id = ? ORDER BY day_index DESC", userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	defer rows.Close()

	var records []map[string]interface{}
	for rows.Next() {
		var dayIndex int
		var behavior, delayed, action, reflection string
		var date time.Time
		rows.Scan(&dayIndex, &behavior, &delayed, &action, &reflection, &date)
		records = append(records, map[string]interface{}{
			"day_index":              dayIndex,
			"short_sighted_behavior": behavior,
			"delayed_success":        delayed,
			"long_term_action":       action,
			"reflection":             reflection,
			"date":                   date.Format("2006-01-02"),
		})
	}

	c.JSON(http.StatusOK, records)
}
