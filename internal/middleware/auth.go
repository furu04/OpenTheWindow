package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"

	"github.com/furu04/openthewindow/internal/auth"
)

func RequireAuth(store sessions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !auth.IsAuthenticated(store, c.Request) {
			c.Redirect(http.StatusSeeOther, "/admin/login")
			c.Abort()
			return
		}
		c.Next()
	}
}
