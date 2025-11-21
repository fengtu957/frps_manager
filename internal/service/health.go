package service

import (
	"github.com/fengtu957/frps_manager/internal/common"

	"github.com/go-kratos/kratos/v2/log"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

type HealthService struct {
	logger *log.Helper
}

func NewHealthService(logger log.Logger) *HealthService {
	return &HealthService{
		logger: log.NewHelper(logger),
	}
}

func (s *HealthService) Routes(r *khttp.Router) {
	r.GET("/health", common.HandlerFunc(s.HealthHandler))
}

func (s *HealthService) HealthHandler(ctx khttp.Context) (any, error) {
	return map[string]string{"status": "ok"}, nil
}
