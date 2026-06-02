package handlers

import (
	"net/http"

	"pub-logistics-hub/services"

	"github.com/gin-gonic/gin"
)

func LoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{})
}

func LoginPost(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	user, err := services.AuthenticateUser(username, password)
	if err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"error":    "用户名或密码错误",
			"username": username,
		})
		return
	}

	c.SetCookie("user_id", string(rune(user.ID)), 3600, "/", "", false, true)
	c.SetCookie("user_id", intToStr(int(user.ID)), 3600, "/", "", false, true)
	c.Redirect(http.StatusFound, "/")
}

func RegisterPage(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", gin.H{})
}

func RegisterPost(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")
	confirmPassword := c.PostForm("confirm_password")

	if username == "" || password == "" {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "用户名和密码不能为空",
		})
		return
	}

	if password != confirmPassword {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "两次密码不一致",
		})
		return
	}

	err := services.CreateUser(username, password, "operator")
	if err != nil {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "注册失败，用户名可能已存在",
		})
		return
	}
	c.Redirect(http.StatusFound, "/login")
}

func Logout(c *gin.Context) {
	c.SetCookie("user_id", "", -1, "/", "", false, true)
	c.Redirect(http.StatusFound, "/login")
}

func intToStr(i int) string {
	if i == 0 {
		return "0"
	}
	result := ""
	for i > 0 {
		result = string(rune('0'+i%10)) + result
		i /= 10
	}
	return result
}
