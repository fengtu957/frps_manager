package middleware

import (
	"encoding/json"
	http2 "net/http"

	"github.com/fengtu957/frps_manager/internal/ierr"
	"github.com/fengtu957/frps_manager/internal/service"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

// AuthMiddleware 认证中间件
func AuthMiddleware(authService *service.AuthService) func(khttp.HandlerFunc) khttp.HandlerFunc {
	return func(next khttp.HandlerFunc) khttp.HandlerFunc {
		return func(ctx khttp.Context) error {
			// 获取token
			token := getTokenFromRequest(ctx)
			if token == "" {
				return renderUnauthorized(ctx, "未提供认证token")
			}

			// 验证token
			session, ok := authService.ValidateToken(token)
			if !ok {
				return renderUnauthorized(ctx, "token无效或已过期")
			}

			// 将session信息存储到context中，供后续使用
			ctx.Request().Header.Set("X-Username", session.Username)

			return next(ctx)
		}
	}
}

// getTokenFromRequest 从请求中获取token
func getTokenFromRequest(ctx khttp.Context) string {
	// 优先从Authorization头获取
	authHeader := ctx.Request().Header.Get("Authorization")
	if authHeader != "" && len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		return authHeader[7:]
	}
	// 从Cookie获取
	cookie, err := ctx.Request().Cookie("token")
	if err == nil && cookie != nil {
		return cookie.Value
	}
	return ""
}

// renderUnauthorized 返回未授权响应
func renderUnauthorized(ctx khttp.Context, message string) error {
	ctx.Response().Header().Set("Content-Type", "application/json")
	ctx.Response().WriteHeader(http2.StatusUnauthorized)

	response := map[string]interface{}{
		"code":    ierr.CodeUnauthorized,
		"message": message,
		"data":    nil,
	}

	jsonBytes, _ := json.Marshal(response)
	_, _ = ctx.Response().Write(jsonBytes)
	return nil
}
