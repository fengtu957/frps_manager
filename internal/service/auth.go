package service

import (
	http2 "net/http"
	"time"

	"github.com/fengtu957/frps_manager/internal/common"
	"github.com/fengtu957/frps_manager/internal/conf"
	"github.com/fengtu957/frps_manager/internal/ierr"

	"github.com/go-kratos/kratos/v2/log"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/google/uuid"
)

// AuthService 认证服务
type AuthService struct {
	logger         *log.Helper
	config         *conf.ServerAuth
	sessionManager *SessionManager
}

// NewAuthService 创建认证服务
func NewAuthService(logger log.Logger, config *conf.ServerAuth, sessionManager *SessionManager) *AuthService {
	return &AuthService{
		logger:         log.NewHelper(logger),
		config:         config,
		sessionManager: sessionManager,
	}
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token     string `json:"token"`
	Username  string `json:"username"`
	ExpiresIn int64  `json:"expires_in"` // 过期时间（秒）
}

// Routes 注册路由
func (s *AuthService) Routes(r *khttp.Router) {
	r.POST("/api/auth/login", common.HandlerFunc(s.LoginHandler))
	r.POST("/api/auth/logout", common.HandlerFunc(s.LogoutHandler))
}

// LoginHandler 登录处理
func (s *AuthService) LoginHandler(ctx khttp.Context) (any, error) {
	var req LoginRequest
	if err := ctx.Bind(&req); err != nil {
		return nil, ierr.NewIError(
			ierr.CodeInvalidArgument,
			http2.StatusBadRequest,
			"参数解析失败",
			err.Error(),
			ierr.LevelError,
		)
	}

	// 验证用户名和密码
	if req.Username == "" || req.Password == "" {
		return nil, ierr.NewIError(
			ierr.CodeInvalidArgument,
			http2.StatusBadRequest,
			"用户名和密码不能为空",
			"username or password is empty",
			ierr.LevelError,
		)
	}

	// 验证账号密码（从配置读取）
	if req.Username != s.config.Username || req.Password != s.config.Password {
		return nil, ierr.NewIError(
			ierr.CodeInvalidCredentials,
			http2.StatusUnauthorized,
			"用户名或密码错误",
			"invalid credentials",
			ierr.LevelWarn,
		)
	}

	// 生成token
	token := uuid.New().String()

	// 计算会话过期时间
	timeout := time.Duration(s.config.SessionTimeout) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Minute // 默认30分钟
	}

	// 创建会话
	s.sessionManager.CreateSession(token, req.Username, timeout)

	s.logger.Infof("用户 %s 登录成功", req.Username)

	return &LoginResponse{
		Token:     token,
		Username:  req.Username,
		ExpiresIn: int64(timeout.Seconds()),
	}, nil
}

// LogoutHandler 登出处理
func (s *AuthService) LogoutHandler(ctx khttp.Context) (any, error) {
	// 从请求头获取token
	token := s.getTokenFromRequest(ctx)
	if token != "" {
		s.sessionManager.DeleteSession(token)
		s.logger.Info("用户登出成功")
	}

	return map[string]string{"message": "登出成功"}, nil
}

// getTokenFromRequest 从请求中获取token
func (s *AuthService) getTokenFromRequest(ctx khttp.Context) string {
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

// ValidateToken 验证token是否有效
func (s *AuthService) ValidateToken(token string) (*Session, bool) {
	return s.sessionManager.GetSession(token)
}
