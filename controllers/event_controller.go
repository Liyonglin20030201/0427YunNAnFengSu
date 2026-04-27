package controllers

import (
	"net/http"
	"time"
	"yunnan-fengsu/config"
	"yunnan-fengsu/models"

	"github.com/gin-gonic/gin"
)

type EventController struct{}

func (ec *EventController) Index(c *gin.Context) {
	now := time.Now()

	var upcomingEvents []models.Event
	config.DB.Where("status = ? AND start_date >= ?", "active", now).
		Order("start_date asc").
		Limit(10).
		Find(&upcomingEvents)

	var currentMonthEvents []models.Event
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	endOfMonth := startOfMonth.AddDate(0, 1, 0)
	config.DB.Where("status = ? AND start_date >= ? AND start_date < ?", "active", startOfMonth, endOfMonth).
		Order("start_date asc").
		Find(&currentMonthEvents)

	var categories []models.Category
	config.DB.Order("sort asc").Find(&categories)

	c.HTML(http.StatusOK, "events.html", gin.H{
		"title":              "活动日历 - 云南风俗文化",
		"upcomingEvents":     upcomingEvents,
		"currentMonthEvents": currentMonthEvents,
		"categories":         categories,
		"currentMonth":       now.Format("2006年1月"),
	})
}

func (ec *EventController) Show(c *gin.Context) {
	eventID := c.Param("id")

	var event models.Event
	if err := config.DB.Preload("Custom").First(&event, eventID).Error; err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"message": "活动不存在",
			"code":    404,
		})
		return
	}

	var categories []models.Category
	config.DB.Order("sort asc").Find(&categories)

	c.HTML(http.StatusOK, "event_detail.html", gin.H{
		"title":      event.Title + " - 云南风俗文化",
		"event":      event,
		"categories": categories,
	})
}

func (ec *EventController) CalendarData(c *gin.Context) {
	yearStr := c.Query("year")
	monthStr := c.Query("month")

	var year, month int
	if yearStr == "" || monthStr == "" {
		now := time.Now()
		year = now.Year()
		month = int(now.Month())
	} else {
		year = atoi(yearStr)
		month = atoi(monthStr)
	}

	startOfMonth := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	endOfMonth := startOfMonth.AddDate(0, 1, 0)

	var events []models.Event
	config.DB.Where("status = ? AND start_date >= ? AND start_date < ?", "active", startOfMonth, endOfMonth).
		Order("start_date asc").
		Find(&events)

	c.JSON(http.StatusOK, gin.H{
		"year":   year,
		"month":  month,
		"events": events,
	})
}

func atoi(s string) int {
	var n int
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			n = n*10 + int(s[i]-'0')
		}
	}
	return n
}
