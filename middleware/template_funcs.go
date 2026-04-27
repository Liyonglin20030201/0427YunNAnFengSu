package middleware

import (
	"html/template"
	"strconv"
	"strings"
	"time"
)

func GetTemplateFuncMap() template.FuncMap {
	return template.FuncMap{
		"truncate":   truncate,
		"default":    defaultValue,
		"add":        add,
		"sub":        sub,
		"formatDate": formatDate,
		"formatTime": formatTime,
	}
}

func truncate(s string, length int) string {
	if len(s) <= length {
		return s
	}
	runes := []rune(s)
	if len(runes) <= length {
		return s
	}
	return string(runes[:length]) + "..."
}

func defaultValue(value, defaultValue interface{}) interface{} {
	switch v := value.(type) {
	case string:
		if v == "" {
			return defaultValue
		}
	case int:
		if v == 0 {
			return defaultValue
		}
	case uint:
		if v == 0 {
			return defaultValue
		}
	}
	return value
}

func add(a, b int) int {
	return a + b
}

func sub(a, b int) int {
	return a - b
}

func formatDate(t time.Time) string {
	return t.Format("2006-01-02")
}

func formatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04")
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func join(strs []string, sep string) string {
	return strings.Join(strs, sep)
}

func split(s, sep string) []string {
	return strings.Split(s, sep)
}
