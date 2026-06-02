package middleware

import (
	"net/http"

	"pub-logistics-hub/config"

	"github.com/gin-gonic/gin"
)

func SetUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		if cookie, err := c.Cookie("user_id"); err == nil {
			var username, role string
			err := config.DB.QueryRow("SELECT username, role FROM users WHERE id = ?", cookie).Scan(&username, &role)
			if err == nil {
				c.Set("userID", cookie)
				c.Set("username", username)
				c.Set("userRole", role)
			}
		}
		c.Next()
	}
}

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, exists := c.Get("userID"); !exists {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}
		c.Next()
	}
}
