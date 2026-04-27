package controllers

import (
	"net/http"
	"strconv"
	"yunnan-fengsu/config"
	"yunnan-fengsu/models"

	"github.com/gin-gonic/gin"
)

type CommentController struct{}

func (cc *CommentController) Create(c *gin.Context) {
	userID := c.GetUint("user_id")
	customIDStr := c.Param("id")
	customID, err := strconv.ParseUint(customIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的ID"})
		return
	}

	content := c.PostForm("content")
	if content == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "评论内容不能为空"})
		return
	}

	var custom models.Custom
	if err := config.DB.First(&custom, customID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "内容不存在"})
		return
	}

	comment := models.Comment{
		CustomID: uint(customID),
		UserID:   userID,
		Content:  content,
		Status:   "pending",
	}

	if err := config.DB.Create(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "评论创建失败"})
		return
	}

	referer := c.GetHeader("Referer")
	if referer != "" {
		c.Redirect(http.StatusFound, referer+"#comments")
	} else {
		c.Redirect(http.StatusFound, "/custom/"+custom.Slug)
	}
}

func (cc *CommentController) Reply(c *gin.Context) {
	userID := c.GetUint("user_id")
	commentIDStr := c.Param("id")
	commentID, err := strconv.ParseUint(commentIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的ID"})
		return
	}

	content := c.PostForm("content")
	if content == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "回复内容不能为空"})
		return
	}

	var parentComment models.Comment
	if err := config.DB.First(&parentComment, commentID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "评论不存在"})
		return
	}

	parentID := uint(commentID)
	reply := models.Comment{
		CustomID: parentComment.CustomID,
		UserID:   userID,
		Content:  content,
		ParentID: &parentID,
		Status:   "pending",
	}

	if err := config.DB.Create(&reply).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "回复创建失败"})
		return
	}

	referer := c.GetHeader("Referer")
	if referer != "" {
		c.Redirect(http.StatusFound, referer+"#comments")
	} else {
		c.Redirect(http.StatusFound, "/")
	}
}

type RatingController struct{}

func (rc *RatingController) Create(c *gin.Context) {
	userID := c.GetUint("user_id")
	customIDStr := c.Param("id")
	customID, err := strconv.ParseUint(customIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的ID"})
		return
	}

	scoreStr := c.PostForm("score")
	score, err := strconv.Atoi(scoreStr)
	if err != nil || score < 1 || score > 5 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的评分"})
		return
	}

	var custom models.Custom
	if err := config.DB.First(&custom, customID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "内容不存在"})
		return
	}

	var existingRating models.Rating
	if config.DB.Where("custom_id = ? AND user_id = ?", customID, userID).First(&existingRating).Error == nil {
		existingRating.Score = score
		if err := config.DB.Save(&existingRating).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "评分更新失败"})
			return
		}
	} else {
		rating := models.Rating{
			CustomID: uint(customID),
			UserID:   userID,
			Score:    score,
		}
		if err := config.DB.Create(&rating).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "评分创建失败"})
			return
		}
	}

	var totalScore int64
	var ratingCount int64
	config.DB.Model(&models.Rating{}).Where("custom_id = ?", customID).
		Select("COALESCE(SUM(score), 0) as total_score, COUNT(*) as count").
		Row().Scan(&totalScore, &ratingCount)

	var avgRating float64
	if ratingCount > 0 {
		avgRating = float64(totalScore) / float64(ratingCount)
	}

	custom.Rating = avgRating
	custom.RatingCount = ratingCount
	config.DB.Save(&custom)

	referer := c.GetHeader("Referer")
	if referer != "" {
		c.Redirect(http.StatusFound, referer)
	} else {
		c.Redirect(http.StatusFound, "/custom/"+custom.Slug)
	}
}
