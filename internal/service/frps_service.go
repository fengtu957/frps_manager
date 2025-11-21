package service

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fengtu957/frps_manager/internal/common"
	"github.com/fengtu957/frps_manager/internal/conf"
	"github.com/fengtu957/frps_manager/internal/dao"
	"github.com/fengtu957/frps_manager/internal/domain"
	"github.com/fengtu957/frps_manager/internal/ierr"

	"github.com/go-kratos/kratos/v2/log"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

// FrpsService FRPS服务
type FrpsService struct {
	logger          *log.Helper
	frpsDAO         *dao.FrpsDAO
	dockerClient    *DockerClient
	frpsConfig      *conf.ServerFrps
	aliyunSgService *AliyunSgService
}

type storedInstanceConfig struct {
	HostPort      int    `json:"host_port"`
	DashboardPort int    `json:"dashboard_port"`
	Token         string `json:"token"`
}

// NewFrpsService 创建FRPS服务
func NewFrpsService(logger log.Logger, frpsDAO *dao.FrpsDAO, dockerClient *DockerClient, frpsConfig *conf.ServerFrps, aliyunSgService *AliyunSgService) *FrpsService {
	return &FrpsService{
		logger:          log.NewHelper(logger),
		frpsDAO:         frpsDAO,
		dockerClient:    dockerClient,
		frpsConfig:      frpsConfig,
		aliyunSgService: aliyunSgService,
	}
}

// FrpsInstanceDTO FRPS实例DTO
type FrpsInstanceDTO struct {
	ID                uint   `json:"id"`
	Name              string `json:"name"`
	DockerName        string `json:"docker_name"`
	HostPort          int    `json:"host_port"`
	DashboardPort     int    `json:"dashboard_port"`
	DashboardPassword string `json:"dashboard_password,omitempty"`
	ProxyPort         int    `json:"proxy_port"` // 访问端口（代理端口）
	ImageTag          string `json:"image_tag"`
	Remark            string `json:"remark"`
	Status            string `json:"status"` // Docker真实状态: running, stopped, error, not_found
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
	CreatedBy         string `json:"created_by"`
}

// Statistics 统计信息
type Statistics struct {
	Total    int `json:"total"`     // 总数量
	Running  int `json:"running"`   // 运行中
	Stopped  int `json:"stopped"`   // 已停止
	Error    int `json:"error"`     // 异常
	NotFound int `json:"not_found"` // 未找到
}

// Routes 注册路由
func (s *FrpsService) Routes(r *khttp.Router) {
	r.GET("/api/frps", common.HandlerFunc(s.ListHandler))
	r.GET("/api/frps/statistics", common.HandlerFunc(s.StatisticsHandler))
	r.GET("/api/frps/{id}/client-config", common.HandlerFunc(s.ClientConfigHandler))
	r.POST("/api/frps", common.HandlerFunc(s.CreateHandler))
	r.POST("/api/frps/{id}/pause", common.HandlerFunc(s.PauseHandler))
	r.POST("/api/frps/{id}/resume", common.HandlerFunc(s.ResumeHandler))
	r.DELETE("/api/frps/{id}", common.HandlerFunc(s.DeleteHandler))
}

// parseIDFromPath 从请求路径中解析ID
func parseIDFromPath(ctx khttp.Context) (uint, error) {
	path := ctx.Request().URL.Path
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 {
		return 0, fmt.Errorf("未提供ID")
	}

	var idStr string
	for i := len(parts) - 1; i >= 0; i-- {
		segment := parts[i]
		if segment == "" {
			continue
		}
		isNumeric := true
		for j := 0; j < len(segment); j++ {
			if segment[j] < '0' || segment[j] > '9' {
				isNumeric = false
				break
			}
		}
		if isNumeric {
			idStr = segment
			break
		}
	}

	if idStr == "" {
		return 0, fmt.Errorf("未找到有效ID")
	}

	var parsed uint64
	for i := 0; i < len(idStr); i++ {
		ch := idStr[i]
		parsed = parsed*10 + uint64(ch-'0')
	}

	return uint(parsed), nil
}

func (s *FrpsService) resolveConfigDir() string {
	if s.frpsConfig != nil && s.frpsConfig.ConfigDir != "" {
		return s.frpsConfig.ConfigDir
	}
	return "./data/frps_configs"
}

func (s *FrpsService) resolveDockerConfigDir() string {
	if s.frpsConfig != nil && s.frpsConfig.DockerConfigDir != "" {
		return s.frpsConfig.DockerConfigDir
	}
	return ""
}

func (s *FrpsService) configFilePath(dockerName string) (string, error) {
	if dockerName == "" {
		return "", fmt.Errorf("Docker容器名称为空")
	}
	dir := s.resolveConfigDir()
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("解析配置目录失败: %w", err)
	}
	name := strings.TrimPrefix(dockerName, "/")
	return filepath.Join(absDir, fmt.Sprintf("%s.ini", name)), nil
}

// ListHandler 获取FRPS实例列表
func (s *FrpsService) ListHandler(ctx khttp.Context) (any, error) {
	// 从数据库获取所有实例
	instances, err := s.frpsDAO.List()
	if err != nil {
		s.logger.Errorf("获取实例列表失败: %v", err)
		return nil, err
	}

	// 转换为DTO并获取Docker真实状态
	ctx2 := ctx.Request().Context()
	dtos := make([]*FrpsInstanceDTO, 0, len(instances))
	for _, instance := range instances {
		dto := s.instanceToDTO(instance)

		// 如果Docker名称不为空，获取真实状态
		if instance.DockerName != "" {
			status, err := s.dockerClient.GetContainerStatus(ctx2, instance.DockerName)
			if err != nil {
				s.logger.Warnf("获取容器 %s 状态失败: %v", instance.DockerName, err)
				status = "error"
			}
			dto.Status = status
		} else {
			dto.Status = "not_found"
		}

		dtos = append(dtos, dto)
	}

	return dtos, nil
}

// StatisticsHandler 获取统计信息
func (s *FrpsService) StatisticsHandler(ctx khttp.Context) (any, error) {
	// 从数据库获取所有实例
	instances, err := s.frpsDAO.List()
	if err != nil {
		s.logger.Errorf("获取实例列表失败: %v", err)
		return nil, err
	}

	stats := &Statistics{
		Total: len(instances),
	}

	// 统计各状态数量
	ctx2 := ctx.Request().Context()
	for _, instance := range instances {
		if instance.DockerName == "" {
			stats.NotFound++
			continue
		}

		status, err := s.dockerClient.GetContainerStatus(ctx2, instance.DockerName)
		if err != nil {
			s.logger.Warnf("获取容器 %s 状态失败: %v", instance.DockerName, err)
			stats.Error++
			continue
		}

		switch status {
		case "running":
			stats.Running++
		case "stopped":
			stats.Stopped++
		case "not_found":
			stats.NotFound++
		default:
			stats.Error++
		}
	}

	return stats, nil
}

// instanceToDTO 将领域模型转换为DTO
func (s *FrpsService) instanceToDTO(instance *domain.FrpsInstance) *FrpsInstanceDTO {
	// 清理Docker名称（去掉前缀/）
	dockerName := strings.TrimPrefix(instance.DockerName, "/")

	return &FrpsInstanceDTO{
		ID:                instance.ID,
		Name:              instance.Name,
		DockerName:        dockerName,
		HostPort:          instance.HostPort,
		DashboardPort:     instance.DashboardPort,
		DashboardPassword: instance.DashboardPassword,
		ProxyPort:         instance.ProxyPort,
		ImageTag:          instance.ImageTag,
		Remark:            instance.Remark,
		CreatedAt:         instance.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:         instance.UpdatedAt.Format("2006-01-02 15:04:05"),
		CreatedBy:         instance.CreatedBy,
		Status:            "unknown", // 默认状态，后续会被Docker状态覆盖
	}
}

// CreateFrpsRequest 创建FRPS实例请求
type CreateFrpsRequest struct {
	Name              string `json:"name"`               // 服务名称（必填）
	HostPort          int    `json:"host_port"`          // 监听端口（必填）
	Token             string `json:"token"`              // FRPS token（必填）
	DashboardPort     int    `json:"dashboard_port"`     // Dashboard端口（可选，0表示不启用）
	DashboardPassword string `json:"dashboard_password"` // Dashboard密码（可选）
	ProxyPort         int    `json:"proxy_port"`         // 访问端口（代理端口，可选，仅用于记录）
	Remark            string `json:"remark"`             // 备注（可选）
}

// CreateHandler 创建FRPS实例
func (s *FrpsService) CreateHandler(ctx khttp.Context) (any, error) {
	// 解析请求体
	var req CreateFrpsRequest
	if err := json.NewDecoder(ctx.Request().Body).Decode(&req); err != nil {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("请求参数解析失败: %v", err))
	}

	// 参数校验
	if req.Name == "" {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, "参数错误: 服务名称不能为空")
	}
	if req.HostPort <= 0 || req.HostPort > 65535 {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("参数错误: 监听端口 %d 无效，必须在1-65535之间", req.HostPort))
	}
	if req.Token == "" {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, "参数错误: Token不能为空")
	}
	if req.DashboardPort < 0 || req.DashboardPort > 65535 {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("参数错误: Dashboard端口 %d 无效，必须在0-65535之间（0表示不启用）", req.DashboardPort))
	}
	if req.ProxyPort < 0 || req.ProxyPort > 65535 {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("参数错误: 访问端口 %d 无效，必须在0-65535之间（0表示未设置）", req.ProxyPort))
	}

	// 检查名称是否已存在
	existing, err := s.frpsDAO.GetByName(req.Name)
	if err == nil && existing != nil {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("参数错误: 服务名称 '%s' 已被使用，请使用其他名称", req.Name))
	}

	// 获取FRPS配置
	if s.frpsConfig == nil {
		return nil, ierr.NewError(ierr.CodeInternalError, "FRPS配置未初始化")
	}
	if s.frpsConfig.Image == "" {
		return nil, ierr.NewError(ierr.CodeInternalError, "FRPS镜像未配置")
	}

	// 生成容器名称
	containerName := fmt.Sprintf("frps-%s", req.Name)

	// 检查容器名称是否已存在
	existingByDocker, err := s.frpsDAO.GetByDockerName(containerName)
	if err == nil && existingByDocker != nil {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("参数错误: Docker容器名称 '%s' 已存在，对应的实例为 '%s'", containerName, existingByDocker.Name))
	}

	// 检查端口冲突：1. 检查数据库中是否已有实例使用相同端口
	// 检查监听端口
	existingByHostPort, err := s.frpsDAO.GetByHostPort(req.HostPort)
	if err == nil && existingByHostPort != nil {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("参数错误: 监听端口 %d 已被实例 '%s' 使用，请使用其他端口", req.HostPort, existingByHostPort.Name))
	}

	// 检查代理端口（如果设置了）
	if req.ProxyPort > 0 {
		existingByProxyPort, err := s.frpsDAO.GetByProxyPort(req.ProxyPort)
		if err == nil && existingByProxyPort != nil {
			return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("参数错误: 代理端口 %d 已被实例 '%s' 使用，请使用其他端口", req.ProxyPort, existingByProxyPort.Name))
		}
	}

	// 检查端口冲突：2. 检查系统层面端口是否被占用
	ctx2 := ctx.Request().Context()
	// 检查监听端口
	if available, detail, err := s.dockerClient.CheckPortAvailable(ctx2, req.HostPort); err != nil {
		return nil, ierr.NewError(ierr.CodeInternalError, fmt.Sprintf("检查监听端口失败: %v", err))
	} else if !available {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("监听端口 %d 被占用: %s", req.HostPort, detail))
	}

	// 检查Dashboard端口（如果设置了）
	if req.DashboardPort > 0 {
		if available, detail, err := s.dockerClient.CheckPortAvailable(ctx2, req.DashboardPort); err != nil {
			return nil, ierr.NewError(ierr.CodeInternalError, fmt.Sprintf("检查Dashboard端口失败: %v", err))
		} else if !available {
			return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("Dashboard端口 %d 被占用: %s", req.DashboardPort, detail))
		}
	}

	// 检查代理端口（如果设置了）
	if req.ProxyPort > 0 {
		if available, detail, err := s.dockerClient.CheckPortAvailable(ctx2, req.ProxyPort); err != nil {
			return nil, ierr.NewError(ierr.CodeInternalError, fmt.Sprintf("检查代理端口失败: %v", err))
		} else if !available {
			return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("代理端口 %d 被占用: %s", req.ProxyPort, detail))
		}
	}

	// 准备配置JSON
	configJSON := map[string]interface{}{
		"host_port":      req.HostPort,
		"dashboard_port": req.DashboardPort,
		"token":          req.Token,
	}
	configJSONBytes, _ := json.Marshal(configJSON)

	// 创建数据库记录（先创建，如果Docker创建失败再回滚）
	instance := &domain.FrpsInstance{
		Name:              req.Name,
		DockerName:        containerName,
		HostPort:          req.HostPort,
		DashboardPort:     req.DashboardPort,
		DashboardPassword: req.DashboardPassword,
		ProxyPort:         req.ProxyPort,
		ImageTag:          s.frpsConfig.Image,
		ConfigJSON:        string(configJSONBytes),
		Remark:            req.Remark,
		CreatedBy:         "admin", // TODO: 从session中获取当前用户
	}

	if err := s.frpsDAO.Create(instance); err != nil {
		// 友好处理唯一约束冲突（名称重复）
		errMsg := fmt.Sprintf("%v", err)
		if strings.Contains(errMsg, "UNIQUE") && strings.Contains(errMsg, "frps_instances.name") {
			return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("参数错误: 服务名称 '%s' 已被使用，请使用其他名称", req.Name))
		}
		s.logger.Errorf("创建数据库记录失败: %v", err)
		return nil, ierr.NewError(ierr.CodeDatabaseError, fmt.Sprintf("数据库错误: 创建实例记录失败 - %v", err))
	}

	// 创建Docker容器
	containerID, err := s.dockerClient.CreateFrpsContainer(ctx2, CreateFrpsContainerOptions{
		ContainerName:     containerName,
		ServerHost:        s.frpsConfig.ServerHost,
		Image:             s.frpsConfig.Image,
		HostPort:          req.HostPort,
		ProxyPort:         req.ProxyPort,
		DashboardPort:     req.DashboardPort,
		DashboardPassword: req.DashboardPassword,
		Token:             req.Token,
		ConfigDir:         s.resolveConfigDir(),
		DockerConfigDir:   s.resolveDockerConfigDir(),
	})

	if err != nil {
		// Docker创建失败，回滚数据库记录
		s.frpsDAO.Delete(instance.ID)
		s.logger.Errorf("创建Docker容器失败: %v", err)
		return nil, ierr.NewError(ierr.CodeInternalError, fmt.Sprintf("Docker错误: 创建容器失败 - %v", err))
	}

	s.logger.Infof("成功创建FRPS实例: %s (容器ID: %s)", req.Name, containerID[:12])

	// 创建阿里云安全组规则（监听端口和代理端口）
	if s.aliyunSgService != nil {
		portsToAdd := make(map[int]bool)
		if req.HostPort > 0 {
			portsToAdd[req.HostPort] = true
		}
		if req.ProxyPort > 0 {
			portsToAdd[req.ProxyPort] = true
		}

		for port := range portsToAdd {
			portRange := fmt.Sprintf("%d/%d", port, port)
			description := fmt.Sprintf("FRPS实例[%s] - 端口%d", req.Name, port)
			rule := SgRuleDTO{
				Direction:    "ingress",
				IpProtocol:   "tcp",
				PortRange:    portRange,
				Description:  description,
				SourceCidrIp: "0.0.0.0/0",
			}
			if err := s.aliyunSgService.AddRule(rule); err != nil {
				// 安全组规则创建失败，记录日志但不影响FRPS实例创建
				s.logger.Warnf("为FRPS实例 %s 创建安全组规则失败（端口%d）: %v", req.Name, port, err)
			} else {
				s.logger.Infof("成功为FRPS实例 %s 创建安全组规则（端口%d）", req.Name, port)
			}
		}
	}

	// 返回创建的实例信息
	return s.instanceToDTO(instance), nil
}

// DeleteHandler 删除FRPS实例：强制删除docker容器 + 删除数据库记录
func (s *FrpsService) DeleteHandler(ctx khttp.Context) (any, error) {
	// 从路径中解析ID（/api/frps/{id}）
	idUint, err := parseIDFromPath(ctx)
	if err != nil {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("参数错误: %v", err))
	}

	// 查询实例
	instance, err := s.frpsDAO.GetByID(idUint)
	if err != nil || instance == nil {
		return nil, ierr.NewError(ierr.CodeNotFound, fmt.Sprintf("实例(%d)不存在", idUint))
	}

	// 先删除docker容器（强制）
	if instance.DockerName != "" {
		ctx2 := ctx.Request().Context()
		if err := s.dockerClient.RemoveContainer(ctx2, instance.DockerName, true); err != nil {
			// 记录日志，但继续进行数据库删除
			s.logger.Warnf("删除容器 %s 失败: %v（将继续删除数据库记录）", instance.DockerName, err)
		}
	}

	// 删除阿里云安全组规则（监听端口和代理端口）
	if s.aliyunSgService != nil {
		portsToDelete := make(map[int]bool)
		if instance.HostPort > 0 {
			portsToDelete[instance.HostPort] = true
		}
		if instance.ProxyPort > 0 {
			portsToDelete[instance.ProxyPort] = true
		}

		for port := range portsToDelete {
			portRange := fmt.Sprintf("%d/%d", port, port)
			rule := SgRuleDTO{
				Direction:    "ingress",
				IpProtocol:   "tcp",
				PortRange:    portRange,
				SourceCidrIp: "0.0.0.0/0",
			}
			if err := s.aliyunSgService.DeleteRule(rule); err != nil {
				// 安全组规则删除失败，记录日志但不影响FRPS实例删除
				s.logger.Warnf("为FRPS实例 %s 删除安全组规则失败（端口%d）: %v", instance.Name, port, err)
			} else {
				s.logger.Infof("成功为FRPS实例 %s 删除安全组规则（端口%d）", instance.Name, port)
			}
		}
	}

	// 删除数据库记录
	if err := s.frpsDAO.Delete(instance.ID); err != nil {
		return nil, ierr.NewError(ierr.CodeDatabaseError, fmt.Sprintf("数据库错误: 删除实例失败 - %v", err))
	}

	if instance.DockerName != "" {
		if configPath, err := s.configFilePath(instance.DockerName); err != nil {
			s.logger.Warnf("解析配置文件路径失败: %v", err)
		} else if err := os.Remove(configPath); err != nil && !os.IsNotExist(err) {
			s.logger.Warnf("删除配置文件失败 (%s): %v", configPath, err)
		}
	}

	return map[string]any{
		"id":      instance.ID,
		"deleted": true,
	}, nil
}

// ClientConfigHandler 返回指定实例的客户端配置
func (s *FrpsService) ClientConfigHandler(ctx khttp.Context) (any, error) {
	idUint, err := parseIDFromPath(ctx)
	if err != nil {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("参数错误: %v", err))
	}

	instance, err := s.frpsDAO.GetByID(idUint)
	if err != nil || instance == nil {
		return nil, ierr.NewError(ierr.CodeNotFound, fmt.Sprintf("实例(%d)不存在", idUint))
	}

	cfg := storedInstanceConfig{}
	if instance.ConfigJSON != "" {
		if err := json.Unmarshal([]byte(instance.ConfigJSON), &cfg); err != nil {
			s.logger.Warnf("解析实例(%d)配置失败: %v", instance.ID, err)
		}
	}

	token := strings.TrimSpace(cfg.Token)
	if token == "" {
		return nil, ierr.NewError(ierr.CodeInternalError, fmt.Sprintf("实例(%s)缺少Token配置，请尝试重新创建", instance.Name))
	}

	serverHost := extractHostFromHeader(ctx.Request().Host)
	if s.frpsConfig.ServerHost != "" {
		serverHost = s.frpsConfig.ServerHost
	} else if serverHost == "" {
		serverHost = "127.0.0.1"
	}

	var builder strings.Builder
	builder.WriteString("[common]\n")
	builder.WriteString(fmt.Sprintf("server_addr = %s\n", serverHost))
	builder.WriteString(fmt.Sprintf("server_port = %d\n", instance.HostPort))
	builder.WriteString(fmt.Sprintf("token = %s\n", token))
	builder.WriteString("\n")
	builder.WriteString("[ssh]\n")
	builder.WriteString("type = tcp\n")
	builder.WriteString("local_ip = 127.0.0.1\n")
	builder.WriteString("local_port = 80\n")
	if instance.ProxyPort > 0 {
		builder.WriteString(fmt.Sprintf("remote_port = %d\n", instance.ProxyPort))
	} else {
		builder.WriteString("# remote_port = <请填写远程端口>\n")
	}

	clientImage := ""
	if s.frpsConfig != nil && s.frpsConfig.Client != nil {
		clientImage = strings.TrimSpace(s.frpsConfig.Client.Image)
	}

	imageExists := false
	if clientImage != "" {
		if exists, err := s.dockerClient.ImageExists(ctx.Request().Context(), clientImage); err != nil {
			s.logger.Warnf("检查客户端镜像失败(%s): %v", clientImage, err)
		} else {
			imageExists = exists
		}
	}

	dockerName := fmt.Sprintf("frpc-%s", sanitizeDockerIdentifier(instance.Name, fmt.Sprintf("instance-%d", instance.ID)))
	configFileName := fmt.Sprintf("frpc_%s.ini", sanitizeFileIdentifier(instance.Name, fmt.Sprintf("instance_%d", instance.ID)))

	dockerCommand := ""
	if clientImage != "" {
		dockerCommand = fmt.Sprintf("docker run -d --name %s  --network host -v $(pwd)/%s:/etc/frp/frpc.ini %s -c /etc/frp/frpc.ini", dockerName, configFileName, clientImage)
	}

	return map[string]any{
		"instance": map[string]any{
			"id":         instance.ID,
			"name":       instance.Name,
			"host_port":  instance.HostPort,
			"proxy_port": instance.ProxyPort,
			"token":      token,
		},
		"config_text":         builder.String(),
		"config_filename":     configFileName,
		"docker_command":      dockerCommand,
		"docker_container":    dockerName,
		"client_image":        clientImage,
		"client_image_exists": imageExists,
	}, nil
}

// PauseHandler 暂停FRPS实例（停止容器）
func (s *FrpsService) PauseHandler(ctx khttp.Context) (any, error) {
	idUint, err := parseIDFromPath(ctx)
	if err != nil {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("参数错误: %v", err))
	}

	instance, err := s.frpsDAO.GetByID(idUint)
	if err != nil || instance == nil {
		return nil, ierr.NewError(ierr.CodeNotFound, fmt.Sprintf("实例(%d)不存在", idUint))
	}

	if instance.DockerName == "" {
		return nil, ierr.NewError(ierr.CodeNotFound, fmt.Sprintf("实例(%d)未绑定Docker容器，无法暂停", idUint))
	}

	ctx2 := ctx.Request().Context()
	timeout := 15 * time.Second
	if err := s.dockerClient.StopContainer(ctx2, instance.DockerName, timeout); err != nil {
		return nil, ierr.NewError(ierr.CodeInternalError, fmt.Sprintf("Docker错误: 暂停实例失败 - %v", err))
	}

	return map[string]any{
		"id":     instance.ID,
		"paused": true,
	}, nil
}

// ResumeHandler 恢复FRPS实例（启动容器）
func (s *FrpsService) ResumeHandler(ctx khttp.Context) (any, error) {
	idUint, err := parseIDFromPath(ctx)
	if err != nil {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("参数错误: %v", err))
	}

	instance, err := s.frpsDAO.GetByID(idUint)
	if err != nil || instance == nil {
		return nil, ierr.NewError(ierr.CodeNotFound, fmt.Sprintf("实例(%d)不存在", idUint))
	}

	if instance.DockerName == "" {
		return nil, ierr.NewError(ierr.CodeNotFound, fmt.Sprintf("实例(%d)未绑定Docker容器，无法恢复", idUint))
	}

	ctx2 := ctx.Request().Context()
	if err := s.dockerClient.StartContainer(ctx2, instance.DockerName); err != nil {
		return nil, ierr.NewError(ierr.CodeInternalError, fmt.Sprintf("Docker错误: 恢复实例失败 - %v", err))
	}

	return map[string]any{
		"id":      instance.ID,
		"running": true,
	}, nil
}

func extractHostFromHeader(host string) string {
	if host == "" {
		return ""
	}

	if strings.HasPrefix(host, "[") {
		if idx := strings.LastIndex(host, "]"); idx != -1 {
			return host[1:idx]
		}
	}

	if parsedHost, _, err := net.SplitHostPort(host); err == nil {
		return parsedHost
	}

	if colon := strings.Index(host, ":"); colon > 0 && strings.Count(host, ":") == 1 {
		return host[:colon]
	}

	return host
}

func sanitizeDockerIdentifier(name string, fallback string) string {
	lower := strings.ToLower(strings.TrimSpace(name))
	var builder strings.Builder
	for _, r := range lower {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
		case r == '-' || r == '_' || r == '.':
			builder.WriteRune(r)
		default:
			builder.WriteRune('-')
		}
	}
	result := strings.Trim(builder.String(), "-_.")
	if result == "" {
		return fallback
	}
	return result
}

func sanitizeFileIdentifier(name string, fallback string) string {
	var builder strings.Builder
	for _, r := range strings.TrimSpace(name) {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			builder.WriteRune(r)
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
		case r == '-' || r == '_':
			builder.WriteRune(r)
		default:
			builder.WriteRune('_')
		}
	}
	result := strings.Trim(builder.String(), "_-")
	if result == "" {
		return fallback
	}
	return result
}
