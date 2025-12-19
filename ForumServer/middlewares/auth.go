package middlewares

import (
	"strings"

	"ginTest/pkg/jwt"

	"ginTest/controllers"

	"github.com/gin-gonic/gin"
)

func JWTAuthMiddleware() func(c *gin.Context) {
	return func(c *gin.Context) {
		authHeader := c.Request.Header.Get("Authorization")
		if authHeader == "" {
			controllers.ResponseError(c, controllers.CodeNeedAuth)
			c.Abort()
			return
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if parts[0] != "Bearer" || len(parts) != 2 {
			controllers.ResponseError(c, controllers.CodeInvalidAuth)
			c.Abort()
			return
		}

		myClaims, err := jwt.ParseToken(parts[1])
		if err != nil {
			controllers.ResponseError(c, controllers.CodeInvalidAuth)
			c.Abort()
			return
		}

		c.Set(controllers.CtxUserIDKey, myClaims.UserID)
		c.Next()
	}
}
