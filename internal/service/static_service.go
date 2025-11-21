package service

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/go-kratos/kratos/v2/log"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

//go:embed static/*
var staticFiles embed.FS

// StaticService 静态文件服务
type StaticService struct {
	logger *log.Helper
}

// NewStaticService 创建静态文件服务
func NewStaticService(logger log.Logger) *StaticService {
	return &StaticService{
		logger: log.NewHelper(logger),
	}
}

// Routes 注册静态文件路由
func (s *StaticService) Routes(r *khttp.Router) {
	// 从embed.FS中获取static子目录
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		s.logger.Errorf("Failed to get static files: %v", err)
		return
	}

	// 创建文件服务器
	fileServer := http.FileServer(http.FS(staticFS))

	// 注册静态文件路由
	r.GET("/static/*", func(ctx khttp.Context) error {
		// 保存原始路径
		originalPath := ctx.Request().URL.Path
		// 移除/static前缀，因为embed.FS已经包含了static目录
		if len(originalPath) > 7 && originalPath[:7] == "/static" {
			ctx.Request().URL.Path = originalPath[7:]
			if ctx.Request().URL.Path == "" {
				ctx.Request().URL.Path = "/"
			}
		}
		fileServer.ServeHTTP(ctx.Response(), ctx.Request())
		// 恢复原始路径，避免影响其他处理
		ctx.Request().URL.Path = originalPath
		return nil
	})

	// 登录页面路由
	r.GET("/login", func(ctx khttp.Context) error {
		loginHTML, err := staticFiles.ReadFile("static/login.html")
		if err != nil {
			s.logger.Errorf("Failed to read login.html: %v", err)
			ctx.Response().WriteHeader(http.StatusInternalServerError)
			return err
		}
		ctx.Response().Header().Set("Content-Type", "text/html; charset=utf-8")
		ctx.Response().WriteHeader(http.StatusOK)
		_, err = ctx.Response().Write(loginHTML)
		return err
	})

	// Dashboard页面路由
	r.GET("/dashboard", func(ctx khttp.Context) error {
		dashboardHTML, err := staticFiles.ReadFile("static/dashboard.html")
		if err != nil {
			s.logger.Errorf("Failed to read dashboard.html: %v", err)
			ctx.Response().WriteHeader(http.StatusInternalServerError)
			return err
		}
		ctx.Response().Header().Set("Content-Type", "text/html; charset=utf-8")
		ctx.Response().WriteHeader(http.StatusOK)
		_, err = ctx.Response().Write(dashboardHTML)
		return err
	})

	// 阿里云安全组管理页面
	r.GET("/aliyun/sg", func(ctx khttp.Context) error {
		page, err := staticFiles.ReadFile("static/aliyun_sg.html")
		if err != nil {
			s.logger.Errorf("Failed to read aliyun_sg.html: %v", err)
			ctx.Response().WriteHeader(http.StatusInternalServerError)
			return err
		}
		ctx.Response().Header().Set("Content-Type", "text/html; charset=utf-8")
		ctx.Response().WriteHeader(http.StatusOK)
		_, err = ctx.Response().Write(page)
		return err
	})

	// 根路径重定向到登录页
	r.GET("/", func(ctx khttp.Context) error {
		// 检查是否有token，如果有则跳转到dashboard
		cookie, err := ctx.Request().Cookie("token")
		if err == nil && cookie != nil && cookie.Value != "" {
			ctx.Response().Header().Set("Location", "/dashboard")
		} else {
			ctx.Response().Header().Set("Location", "/login")
		}
		ctx.Response().WriteHeader(http.StatusFound)
		return nil
	})
}
