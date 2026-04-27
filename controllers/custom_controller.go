package controllers

import (
	"net/http"
	"strconv"
	"strings"
	"yunnan-fengsu/config"
	"yunnan-fengsu/models"

	"github.com/gin-gonic/gin"
)

type CustomController struct{}

func (cc *CustomController) Index(c *gin.Context) {
	var categories []models.Category
	config.DB.Order("sort asc").Find(&categories)

	var featuredCustoms []models.Custom
	config.DB.Where("status = ?", "published").
		Order("view_count desc").
		Limit(6).
		Preload("Category").
		Find(&featuredCustoms)

	var latestCustoms []models.Custom
	config.DB.Where("status = ?", "published").
		Order("created_at desc").
		Limit(8).
		Preload("Category").
		Find(&latestCustoms)

	c.HTML(http.StatusOK, "index.html", gin.H{
		"title":           "云南风俗文化网",
		"categories":      categories,
		"featuredCustoms": featuredCustoms,
		"latestCustoms":   latestCustoms,
	})
}

func (cc *CustomController) ListByCategory(c *gin.Context) {
	categorySlug := c.Param("slug")

	var category models.Category
	if err := config.DB.Where("slug = ?", categorySlug).First(&category).Error; err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"message": "分类不存在",
			"code":    404,
		})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize := 12
	offset := (page - 1) * pageSize

	var customs []models.Custom
	var total int64

	config.DB.Model(&models.Custom{}).
		Where("category_id = ? AND status = ?", category.ID, "published").
		Count(&total)

	config.DB.Where("category_id = ? AND status = ?", category.ID, "published").
		Offset(offset).
		Limit(pageSize).
		Order("created_at desc").
		Preload("Category").
		Find(&customs)

	var categories []models.Category
	config.DB.Order("sort asc").Find(&categories)

	c.HTML(http.StatusOK, "category.html", gin.H{
		"title":      category.Name + " - 云南风俗文化",
		"category":   category,
		"customs":    customs,
		"categories": categories,
		"total":      total,
		"page":       page,
		"pageSize":   pageSize,
		"totalPages": (total + int64(pageSize) - 1) / int64(pageSize),
	})
}

func (cc *CustomController) Show(c *gin.Context) {
	customSlug := c.Param("slug")

	var custom models.Custom
	if err := config.DB.Where("slug = ? AND status = ?", customSlug, "published").
		Preload("Category").
		First(&custom).Error; err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"message": "内容不存在",
			"code":    404,
		})
		return
	}

	custom.ViewCount++
	config.DB.Save(&custom)

	var comments []models.Comment
	config.DB.Where("custom_id = ? AND status = ? AND parent_id IS NULL", custom.ID, "approved").
		Order("created_at desc").
		Preload("User").
		Preload("Replies", func(db *config.DB) *config.DB {
			return db.Where("status = ?", "approved").Preload("User")
		}).
		Find(&comments)

	var relatedCustoms []models.Custom
	config.DB.Where("category_id = ? AND id != ? AND status = ?", custom.CategoryID, custom.ID, "published").
		Order("view_count desc").
		Limit(4).
		Find(&relatedCustoms)

	var categories []models.Category
	config.DB.Order("sort asc").Find(&categories)

	var images []string
	if custom.Images != "" {
		images = strings.Split(custom.Images, ",")
	}

	c.HTML(http.StatusOK, "custom_detail.html", gin.H{
		"title":          custom.Title + " - 云南风俗文化",
		"custom":         custom,
		"comments":       comments,
		"relatedCustoms": relatedCustoms,
		"categories":     categories,
		"images":         images,
	})
}

func (cc *CustomController) Search(c *gin.Context) {
	keyword := c.Query("keyword")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize := 12
	offset := (page - 1) * pageSize

	var customs []models.Custom
	var total int64

	query := config.DB.Model(&models.Custom{}).Where("status = ?", "published")
	if keyword != "" {
		query = query.Where("title LIKE ? OR description LIKE ? OR content LIKE ?",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	query.Count(&total)

	query.Offset(offset).
		Limit(pageSize).
		Order("created_at desc").
		Preload("Category").
		Find(&customs)

	var categories []models.Category
	config.DB.Order("sort asc").Find(&categories)

	c.HTML(http.StatusOK, "search.html", gin.H{
		"title":      "搜索结果 - 云南风俗文化",
		"customs":    customs,
		"categories": categories,
		"keyword":    keyword,
		"total":      total,
		"page":       page,
		"pageSize":   pageSize,
		"totalPages": (total + int64(pageSize) - 1) / int64(pageSize),
	})
}
