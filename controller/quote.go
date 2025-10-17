package controller

import (
	"net/http"

	"github.com/hzy/go-short-sighted-journal/db"
	"github.com/hzy/go-short-sighted-journal/model"

	"github.com/gin-gonic/gin"
)

// GetTodayQuote 获取每日激励语
func GetTodayQuote(c *gin.Context) {
	row := db.DB.QueryRow("SELECT id, day_index, text FROM quotes ORDER BY RAND() LIMIT 1")
	var q model.Quote
	err := row.Scan(&q.ID, &q.DayIndex, &q.Text)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取激励语失败"})
		return
	}
	c.JSON(http.StatusOK, q)
}
