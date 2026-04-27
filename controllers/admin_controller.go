package controllers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"yunnan-fengsu/config"
	"yunnan-fengsu/models"

	"github.com/gin-gonic/gin"
)

type AdminController struct{}

func (ac *AdminController) Dashboard(c *gin.Context) {
	var userCount int64
	var customCount int64
	var commentCount int64
	var pendingCommentCount int64
	var eventCount int64

	config.DB.Model(&models.User{}).Count(&userCount)
	config.DB.Model(&models.Custom{}).Count(&customCount)
	config.DB.Model(&models.Comment{}).Count(&commentCount)
	config.DB.Model(&models.Comment{}).Where("status = ?", "pending").Count(&pendingCommentCount)
	config.DB.Model(&models.Event{}).Count(&eventCount)

	c.HTML(http.StatusOK, "admin/dashboard.html", gin.H{
		"title":               "后台管理 - 仪表盘",
		"userCount":           userCount,
		"customCount":         customCount,
		"commentCount":        commentCount,
		"pendingCommentCount": pendingCommentCount,
		"eventCount":          eventCount,
	})
}

func (ac *AdminController) ListCustoms(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize := 20
	offset := (page - 1) * pageSize

	var customs []models.Custom
	var total int64

	config.DB.Model(&models.Custom{}).Count(&total)
	config.DB.Offset(offset).Limit(pageSize).
		Order("created_at desc").
		Preload("Category").
		Find(&customs)

	c.HTML(http.StatusOK, "admin/customs.html", gin.H{
		"title":      "后台管理 - 风俗内容管理",
		"customs":    customs,
		"total":      total,
		"page":       page,
		"pageSize":   pageSize,
		"totalPages": (total + int64(pageSize) - 1) / int64(pageSize),
	})
}

func (ac *AdminController) ShowCreateCustom(c *gin.Context) {
	var categories []models.Category
	config.DB.Order("sort asc").Find(&categories)

	c.HTML(http.StatusOK, "admin/custom_form.html", gin.H{
		"title":      "后台管理 - 添加风俗内容",
		"categories": categories,
		"custom":     models.Custom{},
	})
}

func (ac *AdminController) CreateCustom(c *gin.Context) {
	title := c.PostForm("title")
	categoryID, _ := strconv.ParseUint(c.PostForm("category_id"), 10, 64)
	description := c.PostForm("description")
	content := c.PostForm("content")
	location := c.PostForm("location")
	ethnicGroup := c.PostForm("ethnic_group")
	status := c.PostForm("status")

	slug := generateSlug(title)

	custom := models.Custom{
		Title:       title,
		Slug:        slug,
		CategoryID:  uint(categoryID),
		Description: description,
		Content:     content,
		Location:    location,
		EthnicGroup: ethnicGroup,
		Status:      status,
	}

	file, header, err := c.Request.FormFile("image")
	if err == nil {
		defer file.Close()
		filename := fmt.Sprintf("%d_%s", time.Now().Unix(), header.Filename)
		uploadPath := filepath.Join(config.AppConfig.UploadPath, "customs")
		os.MkdirAll(uploadPath, 0755)
		dst := filepath.Join(uploadPath, filename)
		out, err := os.Create(dst)
		if err == nil {
			defer out.Close()
			io.Copy(out, file)
			custom.Image = "/uploads/customs/" + filename
		}
	}

	imagesForm, _ := c.GetPostFormArray("additional_images")
	if len(imagesForm) > 0 {
		custom.Images = strings.Join(imagesForm, ",")
	}

	if err := config.DB.Create(&custom).Error; err != nil {
		var categories []models.Category
		config.DB.Order("sort asc").Find(&categories)
		c.HTML(http.StatusInternalServerError, "admin/custom_form.html", gin.H{
			"title":      "后台管理 - 添加风俗内容",
			"categories": categories,
			"custom":     custom,
			"error":      "创建失败：" + err.Error(),
		})
		return
	}

	c.Redirect(http.StatusFound, "/admin/customs")
}

func (ac *AdminController) ShowEditCustom(c *gin.Context) {
	id := c.Param("id")

	var custom models.Custom
	if err := config.DB.First(&custom, id).Error; err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"message": "内容不存在",
			"code":    404,
		})
		return
	}

	var categories []models.Category
	config.DB.Order("sort asc").Find(&categories)

	c.HTML(http.StatusOK, "admin/custom_form.html", gin.H{
		"title":      "后台管理 - 编辑风俗内容",
		"categories": categories,
		"custom":     custom,
		"edit":       true,
	})
}

func (ac *AdminController) UpdateCustom(c *gin.Context) {
	id := c.Param("id")

	var custom models.Custom
	if err := config.DB.First(&custom, id).Error; err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"message": "内容不存在",
			"code":    404,
		})
		return
	}

	title := c.PostForm("title")
	categoryID, _ := strconv.ParseUint(c.PostForm("category_id"), 10, 64)
	description := c.PostForm("description")
	content := c.PostForm("content")
	location := c.PostForm("location")
	ethnicGroup := c.PostForm("ethnic_group")
	status := c.PostForm("status")

	custom.Title = title
	custom.Slug = generateSlug(title)
	custom.CategoryID = uint(categoryID)
	custom.Description = description
	custom.Content = content
	custom.Location = location
	custom.EthnicGroup = ethnicGroup
	custom.Status = status

	file, header, err := c.Request.FormFile("image")
	if err == nil {
		defer file.Close()
		filename := fmt.Sprintf("%d_%s", time.Now().Unix(), header.Filename)
		uploadPath := filepath.Join(config.AppConfig.UploadPath, "customs")
		os.MkdirAll(uploadPath, 0755)
		dst := filepath.Join(uploadPath, filename)
		out, err := os.Create(dst)
		if err == nil {
			defer out.Close()
			io.Copy(out, file)
			custom.Image = "/uploads/customs/" + filename
		}
	}

	imagesForm := c.PostForm("images")
	if imagesForm != "" {
		custom.Images = imagesForm
	}

	if err := config.DB.Save(&custom).Error; err != nil {
		var categories []models.Category
		config.DB.Order("sort asc").Find(&categories)
		c.HTML(http.StatusInternalServerError, "admin/custom_form.html", gin.H{
			"title":      "后台管理 - 编辑风俗内容",
			"categories": categories,
			"custom":     custom,
			"edit":       true,
			"error":      "更新失败：" + err.Error(),
		})
		return
	}

	c.Redirect(http.StatusFound, "/admin/customs")
}

func (ac *AdminController) DeleteCustom(c *gin.Context) {
	id := c.Param("id")

	if err := config.DB.Delete(&models.Custom{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}

	c.Redirect(http.StatusFound, "/admin/customs")
}

func (ac *AdminController) ListComments(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	status := c.DefaultQuery("status", "")
	pageSize := 20
	offset := (page - 1) * pageSize

	var comments []models.Comment
	var total int64

	query := config.DB.Model(&models.Comment{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	query.Count(&total)

	query.Offset(offset).Limit(pageSize).
		Order("created_at desc").
		Preload("User").
		Preload("Custom").
		Find(&comments)

	c.HTML(http.StatusOK, "admin/comments.html", gin.H{
		"title":      "后台管理 - 评论管理",
		"comments":   comments,
		"total":      total,
		"page":       page,
		"pageSize":   pageSize,
		"totalPages": (total + int64(pageSize) - 1) / int64(pageSize),
		"status":     status,
	})
}

func (ac *AdminController) ApproveComment(c *gin.Context) {
	id := c.Param("id")

	var comment models.Comment
	if err := config.DB.First(&comment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "评论不存在"})
		return
	}

	comment.Status = "approved"
	if err := config.DB.Save(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "审核失败"})
		return
	}

	c.Redirect(http.StatusFound, "/admin/comments")
}

func (ac *AdminController) RejectComment(c *gin.Context) {
	id := c.Param("id")

	var comment models.Comment
	if err := config.DB.First(&comment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "评论不存在"})
		return
	}

	comment.Status = "rejected"
	if err := config.DB.Save(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "操作失败"})
		return
	}

	c.Redirect(http.StatusFound, "/admin/comments")
}

func (ac *AdminController) DeleteComment(c *gin.Context) {
	id := c.Param("id")

	if err := config.DB.Delete(&models.Comment{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}

	c.Redirect(http.StatusFound, "/admin/comments")
}

func (ac *AdminController) ListEvents(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize := 20
	offset := (page - 1) * pageSize

	var events []models.Event
	var total int64

	config.DB.Model(&models.Event{}).Count(&total)
	config.DB.Offset(offset).Limit(pageSize).
		Order("start_date desc").
		Preload("Custom").
		Find(&events)

	c.HTML(http.StatusOK, "admin/events.html", gin.H{
		"title":      "后台管理 - 活动管理",
		"events":     events,
		"total":      total,
		"page":       page,
		"pageSize":   pageSize,
		"totalPages": (total + int64(pageSize) - 1) / int64(pageSize),
	})
}

func (ac *AdminController) ShowCreateEvent(c *gin.Context) {
	var customs []models.Custom
	config.DB.Where("status = ?", "published").Find(&customs)

	c.HTML(http.StatusOK, "admin/event_form.html", gin.H{
		"title":   "后台管理 - 添加活动",
		"customs": customs,
		"event":   models.Event{},
	})
}

func (ac *AdminController) CreateEvent(c *gin.Context) {
	title := c.PostForm("title")
	description := c.PostForm("description")
	customIDStr := c.PostForm("custom_id")
	startDateStr := c.PostForm("start_date")
	endDateStr := c.PostForm("end_date")
	location := c.PostForm("location")
	status := c.PostForm("status")

	event := models.Event{
		Title:       title,
		Description: description,
		Location:    location,
		Status:      status,
	}

	if customIDStr != "" {
		customID, _ := strconv.ParseUint(customIDStr, 10, 64)
		customIDUint := uint(customID)
		event.CustomID = &customIDUint
	}

	if startDateStr != "" {
		startDate, _ := time.Parse("2006-01-02", startDateStr)
		event.StartDate = startDate
	}

	if endDateStr != "" {
		endDate, _ := time.Parse("2006-01-02", endDateStr)
		event.EndDate = endDate
	}

	file, header, err := c.Request.FormFile("image")
	if err == nil {
		defer file.Close()
		filename := fmt.Sprintf("%d_%s", time.Now().Unix(), header.Filename)
		uploadPath := filepath.Join(config.AppConfig.UploadPath, "events")
		os.MkdirAll(uploadPath, 0755)
		dst := filepath.Join(uploadPath, filename)
		out, err := os.Create(dst)
		if err == nil {
			defer out.Close()
			io.Copy(out, file)
			event.Image = "/uploads/events/" + filename
		}
	}

	if err := config.DB.Create(&event).Error; err != nil {
		var customs []models.Custom
		config.DB.Where("status = ?", "published").Find(&customs)
		c.HTML(http.StatusInternalServerError, "admin/event_form.html", gin.H{
			"title":   "后台管理 - 添加活动",
			"customs": customs,
			"event":   event,
			"error":   "创建失败：" + err.Error(),
		})
		return
	}

	c.Redirect(http.StatusFound, "/admin/events")
}

func (ac *AdminController) ShowEditEvent(c *gin.Context) {
	id := c.Param("id")

	var event models.Event
	if err := config.DB.First(&event, id).Error; err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"message": "活动不存在",
			"code":    404,
		})
		return
	}

	var customs []models.Custom
	config.DB.Where("status = ?", "published").Find(&customs)

	c.HTML(http.StatusOK, "admin/event_form.html", gin.H{
		"title":   "后台管理 - 编辑活动",
		"customs": customs,
		"event":   event,
		"edit":    true,
	})
}

func (ac *AdminController) UpdateEvent(c *gin.Context) {
	id := c.Param("id")

	var event models.Event
	if err := config.DB.First(&event, id).Error; err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"message": "活动不存在",
			"code":    404,
		})
		return
	}

	title := c.PostForm("title")
	description := c.PostForm("description")
	customIDStr := c.PostForm("custom_id")
	startDateStr := c.PostForm("start_date")
	endDateStr := c.PostForm("end_date")
	location := c.PostForm("location")
	status := c.PostForm("status")

	event.Title = title
	event.Description = description
	event.Location = location
	event.Status = status

	if customIDStr != "" {
		customID, _ := strconv.ParseUint(customIDStr, 10, 64)
		customIDUint := uint(customID)
		event.CustomID = &customIDUint
	} else {
		event.CustomID = nil
	}

	if startDateStr != "" {
		startDate, _ := time.Parse("2006-01-02", startDateStr)
		event.StartDate = startDate
	}

	if endDateStr != "" {
		endDate, _ := time.Parse("2006-01-02", endDateStr)
		event.EndDate = endDate
	}

	file, header, err := c.Request.FormFile("image")
	if err == nil {
		defer file.Close()
		filename := fmt.Sprintf("%d_%s", time.Now().Unix(), header.Filename)
		uploadPath := filepath.Join(config.AppConfig.UploadPath, "events")
		os.MkdirAll(uploadPath, 0755)
		dst := filepath.Join(uploadPath, filename)
		out, err := os.Create(dst)
		if err == nil {
			defer out.Close()
			io.Copy(out, file)
			event.Image = "/uploads/events/" + filename
		}
	}

	if err := config.DB.Save(&event).Error; err != nil {
		var customs []models.Custom
		config.DB.Where("status = ?", "published").Find(&customs)
		c.HTML(http.StatusInternalServerError, "admin/event_form.html", gin.H{
			"title":   "后台管理 - 编辑活动",
			"customs": customs,
			"event":   event,
			"edit":    true,
			"error":   "更新失败：" + err.Error(),
		})
		return
	}

	c.Redirect(http.StatusFound, "/admin/events")
}

func (ac *AdminController) DeleteEvent(c *gin.Context) {
	id := c.Param("id")

	if err := config.DB.Delete(&models.Event{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}

	c.Redirect(http.StatusFound, "/admin/events")
}

func generateSlug(title string) string {
	slug := strings.ToLower(title)
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "_", "-")
	return slug
}
