// web-gin-service/middleware/jwt_auth.go
package middleware

import (
	"net/http"
	"strings"

	"web-gin-service/utils"

	"github.com/gin-gonic/gin"
)

// JWTAuth 生成一个 JWT 鉴权中间件
// requiredRole 允许传入期望的角色 (如 "hr" 或 "candidate")，传空字符串表示只要登录就能访问
func JWTAuth(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 获取请求头中的 Authorization 字段
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "请求未携带 Token，无权访问"})
			c.Abort() // 拦截请求，不再往下执行
			return
		}

		// 2. 按规范，前端传来的 Token 格式应为 "Bearer xxxxxxx"
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "Token 格式有误，应为 Bearer {token}"})
			c.Abort()
			return
		}

		// 3. 解析并校验 Token
		claims, err := utils.ParseToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "Token 无效或已过期，请重新登录"})
			c.Abort()
			return
		}

		// 4. 角色权限校验 (RBAC)
		if requiredRole != "" && claims.Role != requiredRole {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "权限不足：当前角色无法访问该接口"})
			c.Abort()
			return
		}

		// 5. 校验通过，将解析出的 user_id 和 role 挂载到 Gin 的上下文中，供后续业务使用
		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)

		c.Next() // 放行，继续执行后续路由逻辑
	}
}
