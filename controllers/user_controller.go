package controllers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
	"yunnan-fengsu/config"
	"yunnan-fengsu/middleware"
	"yunnan-fengsu/models"

	"github.com/gin-gonic/gin"
)

type UserController struct{}

func (uc *UserController) ShowRegister(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", gin.H{
		"title": "用户注册",
	})
}

func (uc *UserController) Register(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")
	confirmPassword := c.PostForm("confirm_password")
	email := c.PostForm("email")
	nickname := c.PostForm("nickname")

	if password != confirmPassword {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"title": "用户注册",
			"error": "两次输入的密码不一致",
		})
		return
	}

	var existingUser models.User
	if config.DB.Where("username = ?", username).First(&existingUser).Error == nil {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"title": "用户注册",
			"error": "用户名已存在",
		})
		return
	}

	user := models.User{
		Username: username,
		Password: password,
		Email:    email,
		Nickname: nickname,
		Role:     "user",
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.HTML(http.StatusInternalServerError, "register.html", gin.H{
			"title": "用户注册",
			"error": "注册失败，请重试",
		})
		return
	}

	c.Redirect(http.StatusFound, "/login?success=注册成功，请登录")
}

func (uc *UserController) ShowLogin(c *gin.Context) {
	success := c.Query("success")
	c.HTML(http.StatusOK, "login.html", gin.H{
		"title":   "用户登录",
		"success": success,
	})
}

func (uc *UserController) Login(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	var user models.User
	if err := config.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"title": "用户登录",
			"error": "用户名或密码错误",
		})
		return
	}

	if user.Password != password {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"title": "用户登录",
			"error": "用户名或密码错误",
		})
		return
	}

	token, err := middleware.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "login.html", gin.H{
			"title": "用户登录",
			"error": "登录失败，请重试",
		})
		return
	}

	c.SetCookie("token", token, 3600*24, "/", "", false, true)
	c.SetCookie("username", user.Username, 3600*24, "/", "", false, false)
	c.SetCookie("role", user.Role, 3600*24, "/", "", false, false)

	c.Redirect(http.StatusFound, "/")
}

func (uc *UserController) Logout(c *gin.Context) {
	c.SetCookie("token", "", -1, "/", "", false, true)
	c.SetCookie("username", "", -1, "/", "", false, false)
	c.SetCookie("role", "", -1, "/", "", false, false)
	c.Redirect(http.StatusFound, "/")
}

func (uc *UserController) ShowProfile(c *gin.Context) {
	userID := c.GetUint("user_id")

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"message": "用户不存在",
			"code":    404,
		})
		return
	}

	c.HTML(http.StatusOK, "profile.html", gin.H{
		"title": "个人资料",
		"user":  user,
	})
}

func (uc *UserController) UpdateProfile(c *gin.Context) {
	userID := c.GetUint("user_id")

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"message": "用户不存在",
			"code":    404,
		})
		return
	}

	email := c.PostForm("email")
	nickname := c.PostForm("nickname")

	user.Email = email
	user.Nickname = nickname

	file, header, err := c.Request.FormFile("avatar")
	if err == nil {
		defer file.Close()
		filename := fmt.Sprintf("%d_%d_%s", userID, time.Now().Unix(), header.Filename)
		uploadPath := filepath.Join(config.AppConfig.UploadPath, "avatars")
		os.MkdirAll(uploadPath, 0755)
		dst := filepath.Join(uploadPath, filename)
		out, err := os.Create(dst)
		if err == nil {
			defer out.Close()
			io.Copy(out, file)
			user.Avatar = "/uploads/avatars/" + filename
		}
	}

	if err := config.DB.Save(&user).Error; err != nil {
		c.HTML(http.StatusInternalServerError, "profile.html", gin.H{
			"title": "个人资料",
			"user":  user,
			"error": "更新失败，请重试",
		})
		return
	}

	c.HTML(http.StatusOK, "profile.html", gin.H{
		"title":   "个人资料",
		"user":    user,
		"success": "更新成功",
	})
}

func (uc *UserController) UpdatePassword(c *gin.Context) {
	userID := c.GetUint("user_id")

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"message": "用户不存在",
			"code":    404,
		})
		return
	}

	oldPassword := c.PostForm("old_password")
	newPassword := c.PostForm("new_password")
	confirmPassword := c.PostForm("confirm_password")

	if user.Password != oldPassword {
		c.HTML(http.StatusBadRequest, "profile.html", gin.H{
			"title": "个人资料",
			"user":  user,
			"error": "原密码错误",
		})
		return
	}

	if newPassword != confirmPassword {
		c.HTML(http.StatusBadRequest, "profile.html", gin.H{
			"title": "个人资料",
			"user":  user,
			"error": "两次输入的新密码不一致",
		})
		return
	}

	user.Password = newPassword
	if err := config.DB.Save(&user).Error; err != nil {
		c.HTML(http.StatusInternalServerError, "profile.html", gin.H{
			"title": "个人资料",
			"user":  user,
			"error": "密码更新失败，请重试",
		})
		return
	}

	c.HTML(http.StatusOK, "profile.html", gin.H{
		"title":   "个人资料",
		"user":    user,
		"success": "密码更新成功",
	})
}
