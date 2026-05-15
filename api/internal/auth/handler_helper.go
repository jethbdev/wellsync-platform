package auth

import "github.com/gin-gonic/gin"

func setAuthCookie(ctx *gin.Context, token string) {
	ctx.SetCookie(
		"auth_token",
		token,
		3600*24,
		"/",
		"",
		false, // set true in production (HTTPS)
		true,  // HttpOnly
	)
}