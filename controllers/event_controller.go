package controllers

import (
	"net/http"
	"strconv"
	"time"
	"yunnan-fengsu/config"
	"yunnan-fengsu/models"

	"github.com/gin-gonic/gin"
)

type EventController struct{}

type CalendarDay struct {
	Date         time.Time
	Day          int
	IsCurrentMonth bool
	IsToday      bool
	Events       []models.Event
}

type CalendarWeek []CalendarDay
type CalendarMonth []CalendarWeek

func (ec *EventController) Index(c *gin.Context) {
	now := time.Now()
	
	yearStr := c.Query("year")
	monthStr := c.Query("month")
	
	var year, month int
	if yearStr == "" || monthStr == "" {
		year = now.Year()
		month = int(now.Month())
	} else {
		year, _ = strconv.Atoi(yearStr)
		month, _ = strconv.Atoi(monthStr)
	}

	var upcomingEvents []models.Event
	config.DB.Where("status = ? AND start_date >= ?", "active", now).
		Order("start_date asc").
		Limit(10).
		Find(&upcomingEvents)

	var currentMonthEvents []models.Event
	startOfMonth := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	endOfMonth := startOfMonth.AddDate(0, 1, 0)
	config.DB.Where("status = ? AND start_date >= ? AND start_date < ?", "active", startOfMonth, endOfMonth).
		Order("start_date asc").
		Find(&currentMonthEvents)

	calendar := ec.generateCalendar(year, month, currentMonthEvents)

	prevYear := year
	prevMonth := month - 1
	if prevMonth < 1 {
		prevMonth = 12
		prevYear--
	}

	nextYear := year
	nextMonth := month + 1
	if nextMonth > 12 {
		nextMonth = 1
		nextYear++
	}

	var categories []models.Category
	config.DB.Order("sort asc").Find(&categories)

	monthNames := []string{"", "一月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "十一月", "十二月"}
	currentMonthName := monthNames[month]

	c.HTML(http.StatusOK, "events.html", gin.H{
		"title":              "活动日历 - 云南风俗文化",
		"upcomingEvents":     upcomingEvents,
		"currentMonthEvents": currentMonthEvents,
		"categories":         categories,
		"currentMonth":       currentMonthName,
		"currentYear":        year,
		"currentMonthNum":    month,
		"calendar":           calendar,
		"prevYear":           prevYear,
		"prevMonth":          prevMonth,
		"nextYear":           nextYear,
		"nextMonth":          nextMonth,
		"today":              now,
	})
}

func (ec *EventController) generateCalendar(year, month int, events []models.Event) CalendarMonth {
	firstDay := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	lastDay := firstDay.AddDate(0, 1, -1)
	
	startOfCalendar := firstDay.AddDate(0, 0, -int(firstDay.Weekday()))
	
	var calendar CalendarMonth
	var week CalendarWeek
	
	now := time.Now()
	todayYear, todayMonth, todayDay := now.Date()
	
	for day := startOfCalendar; day.Before(lastDay.AddDate(0, 0, 1)) || len(week) > 0; day = day.AddDate(0, 0, 1) {
		isCurrentMonth := day.Year() == year && int(day.Month()) == month
		isToday := day.Year() == todayYear && int(day.Month()) == todayMonth && day.Day() == todayDay
		
		var dayEvents []models.Event
		for _, event := range events {
			eventStart := event.StartDate
			eventEnd := event.EndDate
			if eventEnd.IsZero() {
				eventEnd = eventStart
			}
			
			if (day.After(eventStart.AddDate(0, 0, -1)) && day.Before(eventEnd.AddDate(0, 0, 1))) ||
				(day.Year() == eventStart.Year() && int(day.Month()) == int(eventStart.Month()) && day.Day() == eventStart.Day()) {
				dayEvents = append(dayEvents, event)
			}
		}
		
		week = append(week, CalendarDay{
			Date:           day,
			Day:            day.Day(),
			IsCurrentMonth: isCurrentMonth,
			IsToday:        isToday,
			Events:         dayEvents,
		})
		
		if len(week) == 7 {
			calendar = append(calendar, week)
			week = CalendarWeek{}
		}
		
		if day.After(lastDay) && len(week) == 0 {
			break
		}
	}
	
	return calendar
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
