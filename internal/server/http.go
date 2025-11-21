package server

import (
	"time"

	"github.com/fengtu957/frps_manager/internal/conf"
	"github.com/fengtu957/frps_manager/internal/service"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport/http"
)

func NewHTTPServer(c *conf.Server, logger log.Logger, health *service.HealthService, auth *service.AuthService, static *service.StaticService, frps *service.FrpsService, aliyun *service.AliyunSgService) *http.Server {
	opts := []http.ServerOption{
		http.Middleware(),
		http.ResponseEncoder(http.DefaultResponseEncoder),
	}

	if c != nil && c.HTTP != nil {
		if c.HTTP.Addr != "" {
			opts = append(opts, http.Address(c.HTTP.Addr))
		}
		if c.HTTP.Timeout > 0 {
			opts = append(opts, http.Timeout(time.Duration(c.HTTP.Timeout)*time.Second))
		}
	}

	srv := http.NewServer(opts...)

	route := srv.Route("/")

	// 注册静态文件路由（无需认证）
	static.Routes(route)

	// 注册健康检查路由（无需认证）
	health.Routes(route)

	// 注册认证路由（无需认证）
	auth.Routes(route)

	// 注册FRPS管理路由（需要认证）
	frps.Routes(route)
	// 注册阿里云安全组路由（需要认证）
	aliyun.Routes(route)

	return srv
}
