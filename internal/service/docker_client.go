package service

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fengtu957/frps_manager/internal/conf"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
	"github.com/go-kratos/kratos/v2/log"
)

// DockerClient Docker客户端封装
type DockerClient struct {
	client *client.Client
	logger *log.Helper
}

// NewDockerClient 创建Docker客户端
func NewDockerClient(config *conf.ServerDocker, logger log.Logger) (*DockerClient, error) {
	helper := log.NewHelper(logger)

	// 构建客户端选项
	opts := []client.Opt{}

	// 如果配置了Docker地址，使用配置的地址；否则从环境变量读取
	if config != nil && config.Host != "" {
		// 确保Unix socket路径格式正确
		host := config.Host
		// 如果是以unix://开头的路径，确保格式正确
		if strings.HasPrefix(host, "unix://") {
			// unix:///var/run/docker.sock 格式（三个斜杠）
			if !strings.HasPrefix(host, "unix:///") {
				// 如果只有两个斜杠，添加一个
				host = strings.Replace(host, "unix://", "unix:///", 1)
			}
		}
		opts = append(opts, client.WithHost(host))
		helper.Infof("使用配置的Docker地址: %s", host)
	} else {
		opts = append(opts, client.FromEnv)
		helper.Info("从环境变量读取Docker配置")
	}

	// API版本配置
	if config != nil && config.APIVersion != "" {
		opts = append(opts, client.WithVersion(config.APIVersion))
		helper.Infof("使用指定的Docker API版本: %s", config.APIVersion)
	} else {
		opts = append(opts, client.WithAPIVersionNegotiation())
		helper.Info("自动协商Docker API版本")
	}

	cli, err := client.NewClientWithOpts(opts...)
	if err != nil {
		return nil, fmt.Errorf("创建Docker客户端失败: %w", err)
	}

	// 测试连接
	ctx := context.Background()
	_, err = cli.Ping(ctx)
	if err != nil {
		return nil, fmt.Errorf("docker连接测试失败: %w", err)
	}

	helper.Info("Docker客户端连接成功")
	return &DockerClient{
		client: cli,
		logger: helper,
	}, nil
}

// GetContainerStatus 获取容器状态
func (d *DockerClient) GetContainerStatus(ctx context.Context, containerName string) (string, error) {
	info, err := d.client.ContainerInspect(ctx, containerName)
	if err != nil {
		if client.IsErrNotFound(err) {
			return "not_found", nil
		}
		return "", fmt.Errorf("获取容器信息失败: %w", err)
	}

	// 获取容器状态
	state := info.State.Status
	switch state {
	case "running":
		return "running", nil
	case "exited", "stopped":
		return "stopped", nil
	case "created":
		return "created", nil
	case "restarting":
		return "restarting", nil
	case "removing", "paused", "dead":
		return "error", nil
	default:
		return state, nil
	}
}

// GetContainerInfo 获取容器详细信息
func (d *DockerClient) GetContainerInfo(ctx context.Context, containerName string) (*ContainerInfo, error) {
	info, err := d.client.ContainerInspect(ctx, containerName)
	if err != nil {
		if client.IsErrNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("获取容器信息失败: %w", err)
	}

	// 获取状态
	state := info.State.Status
	status := "unknown"
	switch state {
	case "running":
		status = "running"
	case "exited", "stopped":
		status = "stopped"
	case "created":
		status = "created"
	case "restarting":
		status = "restarting"
	case "removing", "paused", "dead":
		status = "error"
	default:
		status = state
	}

	return &ContainerInfo{
		ID:      info.ID,
		Name:    info.Name,
		Status:  status,
		State:   state,
		Image:   info.Config.Image,
		Created: info.Created,
	}, nil
}

// ListContainers 列出所有容器（可选过滤）
func (d *DockerClient) ListContainers(ctx context.Context, all bool) ([]types.Container, error) {
	containers, err := d.client.ContainerList(ctx, types.ContainerListOptions{All: all})
	if err != nil {
		return nil, fmt.Errorf("列出容器失败: %w", err)
	}
	return containers, nil
}

// ContainerInfo 容器信息
type ContainerInfo struct {
	ID      string
	Name    string
	Status  string
	State   string
	Image   string
	Created string
}

// PortCheckResult 端口检查结果
type PortCheckResult struct {
	Available bool   // 端口是否可用
	Message   string // 详细信息
}

// CheckPortAvailable 检查端口是否可用，返回详细信息
func (d *DockerClient) CheckPortAvailable(ctx context.Context, port int) (bool, string, error) {
	// 先检查Docker容器是否占用了该端口
	containers, err := d.client.ContainerList(ctx, types.ContainerListOptions{All: true})
	if err != nil {
		return false, "", fmt.Errorf("获取容器列表失败: %w", err)
	}

	// 检查Docker容器是否占用了该端口
	for _, c := range containers {
		for _, p := range c.Ports {
			if int(p.PublicPort) == port {
				containerName := strings.TrimPrefix(c.Names[0], "/")
				return false, fmt.Sprintf("端口 %d 已被docker容器 %s 占用", port, containerName), nil
			}
		}
	}

	// 检查本地端口是否被占用
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return false, fmt.Sprintf("端口 %d 已被系统进程占用", port), nil
	}
	listener.Close()

	return true, "", nil
}

// ImageExists 检查镜像是否存在
func (d *DockerClient) ImageExists(ctx context.Context, imageName string) (bool, error) {
	images, err := d.client.ImageList(ctx, types.ImageListOptions{})
	if err != nil {
		return false, fmt.Errorf("获取镜像列表失败: %w", err)
	}

	for _, img := range images {
		for _, tag := range img.RepoTags {
			if tag == imageName {
				return true, nil
			}
		}
		// 也检查镜像ID
		if img.ID == imageName {
			return true, nil
		}
	}

	return false, nil
}

// PullImageIfNotExists 如果镜像不存在则拉取
func (d *DockerClient) PullImageIfNotExists(ctx context.Context, imageName string) error {
	// 先检查镜像是否存在
	exists, err := d.ImageExists(ctx, imageName)
	if err != nil {
		return fmt.Errorf("检查镜像是否存在失败: %w", err)
	}

	if exists {
		d.logger.Infof("镜像 %s 已存在，跳过拉取", imageName)
		return nil
	}

	// 镜像不存在，开始拉取
	d.logger.Infof("开始拉取镜像: %s", imageName)
	reader, err := d.client.ImagePull(ctx, imageName, types.ImagePullOptions{})
	if err != nil {
		return fmt.Errorf("拉取镜像失败: %w", err)
	}
	defer reader.Close()

	// 读取拉取进度（可选，用于显示进度）
	_, err = io.Copy(io.Discard, reader)
	if err != nil {
		return fmt.Errorf("读取拉取进度失败: %w", err)
	}

	d.logger.Infof("镜像 %s 拉取成功", imageName)
	return nil
}

// CreateFrpsContainer 创建FRPS容器
type CreateFrpsContainerOptions struct {
	ContainerName     string // 容器名称
	ServerHost        string // FRPS服务器地址
	Image             string // 镜像名称
	HostPort          int    // 主机端口（frps监听端口）
	ProxyPort         int    // 代理端口（frps远程访问端口，可选）
	DashboardPort     int    // Dashboard端口（可选，0表示不启用）
	DashboardPassword string // Dashboard密码（可选）
	Token             string // FRPS token
	ConfigDir         string // 配置文件目录（容器内路径）
	DockerConfigDir   string // 配置文件在宿主机上的物理路径（用于Docker挂载，留空则使用ConfigDir）
}

// CreateFrpsContainer 创建FRPS容器
func (d *DockerClient) CreateFrpsContainer(ctx context.Context, opts CreateFrpsContainerOptions) (string, error) {
	// 检查端口是否可用
	if available, detail, err := d.CheckPortAvailable(ctx, opts.HostPort); err != nil {
		return "", fmt.Errorf("检查端口失败: %w", err)
	} else if !available {
		return "", fmt.Errorf("监听端口 %d 被占用: %s", opts.HostPort, detail)
	}

	if opts.DashboardPort > 0 {
		if available, detail, err := d.CheckPortAvailable(ctx, opts.DashboardPort); err != nil {
			return "", fmt.Errorf("检查dashboard端口失败: %w", err)
		} else if !available {
			return "", fmt.Errorf("dashboard端口 %d 被占用: %s", opts.DashboardPort, detail)
		}
	}

	// 生成frps配置文件
	configPath, err := d.generateFrpsConfig(opts)
	if err != nil {
		return "", fmt.Errorf("生成配置文件失败: %w", err)
	}
	configFileName := filepath.Base(configPath)
	mountSourcePath := configPath
	cleanupConfig := true
	defer func() {
		if cleanupConfig {
			// 清理容器内路径的配置文件
			if err := os.Remove(configPath); err != nil && !os.IsNotExist(err) {
				d.logger.Warnf("清理配置文件失败: %v", err)
			}
		}
	}()

	// 根据配置可选地使用宿主机路径（仅用于Docker挂载，不在本地创建）
	if opts.DockerConfigDir != "" {
		// 仅用于Docker挂载，不在本地进行路径校验或复制
		mountSourcePath = filepath.Join(opts.DockerConfigDir, configFileName)
	}

	// 检查镜像是否存在，不存在则拉取
	if err := d.PullImageIfNotExists(ctx, opts.Image); err != nil {
		return "", err
	}

	// 准备端口映射
	containerPort, err := nat.NewPort("tcp", fmt.Sprintf("%d", opts.HostPort))
	if err != nil {
		return "", fmt.Errorf("解析监听端口失败: %w", err)
	}

	portBindings := nat.PortMap{}
	exposedPorts := nat.PortSet{}

	addPortBinding := func(p nat.Port, hostPort int) {
		portBindings[p] = []nat.PortBinding{
			{
				HostIP:   "0.0.0.0",
				HostPort: fmt.Sprintf("%d", hostPort),
			},
		}
		exposedPorts[p] = struct{}{}
	}

	addPortBinding(containerPort, opts.HostPort)

	var dashboardContainerPort nat.Port
	if opts.DashboardPort > 0 {
		dashboardContainerPort, err = nat.NewPort("tcp", fmt.Sprintf("%d", opts.DashboardPort))
		if err != nil {
			return "", fmt.Errorf("解析Dashboard端口失败: %w", err)
		}
		addPortBinding(dashboardContainerPort, opts.DashboardPort)
	}

	if opts.ProxyPort > 0 {
		proxyContainerPort, err := nat.NewPort("tcp", fmt.Sprintf("%d", opts.ProxyPort))
		if err != nil {
			return "", fmt.Errorf("解析代理端口失败: %w", err)
		}
		addPortBinding(proxyContainerPort, opts.ProxyPort)
	}

	containerConfig := &container.Config{
		Image:        opts.Image,
		Cmd:          []string{"-c", "/etc/frp/frps.ini"},
		ExposedPorts: exposedPorts,
	}

	hostConfig := &container.HostConfig{
		PortBindings: portBindings,
		Mounts: []mount.Mount{
			{
				Type:   mount.TypeBind,
				Source: mountSourcePath,
				Target: "/etc/frp/frps.ini",
			},
		},
		RestartPolicy: container.RestartPolicy{
			Name: "unless-stopped",
		},
	}

	networkConfig := &network.NetworkingConfig{}

	// 创建容器
	resp, err := d.client.ContainerCreate(
		ctx,
		containerConfig,
		hostConfig,
		networkConfig,
		nil,
		opts.ContainerName,
	)
	if err != nil {
		return "", fmt.Errorf("创建容器失败: %w", err)
	}

	d.logger.Infof("容器创建成功: %s (ID: %s)", opts.ContainerName, resp.ID[:12])

	// 启动容器
	if err := d.client.ContainerStart(ctx, resp.ID, types.ContainerStartOptions{}); err != nil {
		// 如果启动失败，尝试删除容器
		d.client.ContainerRemove(ctx, resp.ID, types.ContainerRemoveOptions{Force: true})
		return "", fmt.Errorf("启动容器失败: %w", err)
	}

	cleanupConfig = false
	return resp.ID, nil
}

// generateFrpsConfig 生成FRPS配置文件
func (d *DockerClient) generateFrpsConfig(opts CreateFrpsContainerOptions) (string, error) {
	configDir := opts.ConfigDir
	if configDir == "" {
		configDir = "./data/frps_configs"
	}

	absDir, err := filepath.Abs(configDir)
	if err != nil {
		return "", fmt.Errorf("解析配置目录失败: %w", err)
	}

	if err := os.MkdirAll(absDir, 0755); err != nil {
		return "", fmt.Errorf("创建配置目录失败: %w", err)
	}

	configPath := filepath.Join(absDir, fmt.Sprintf("%s.ini", opts.ContainerName))

	// 生成INI格式的配置文件
	var config strings.Builder
	config.WriteString("[common]\n")
	config.WriteString(fmt.Sprintf("bind_port = %d\n", opts.HostPort))

	if opts.Token != "" {
		config.WriteString(fmt.Sprintf("token = %s\n", opts.Token))
	}

	if opts.DashboardPort > 0 {
		config.WriteString("dashboard_enable = true\n")
		config.WriteString(fmt.Sprintf("dashboard_port = %d\n", opts.DashboardPort))
		config.WriteString("dashboard_user = admin\n")
		// 使用用户提供的密码，如果没有则使用默认密码
		dashboardPwd := opts.DashboardPassword
		if dashboardPwd == "" {
			dashboardPwd = "admin"
		}
		config.WriteString(fmt.Sprintf("dashboard_pwd = %s\n", dashboardPwd))
	}

	// 写入文件
	if err := os.WriteFile(configPath, []byte(config.String()), 0644); err != nil {
		return "", fmt.Errorf("写入配置文件失败: %w", err)
	}

	d.logger.Infof("生成FRPS配置文件: %s", configPath)
	return configPath, nil
}

// RemoveContainer 删除容器（支持强制删除）
func (d *DockerClient) RemoveContainer(ctx context.Context, containerName string, force bool) error {
	// 先检查是否存在
	_, err := d.client.ContainerInspect(ctx, containerName)
	if err != nil {
		if client.IsErrNotFound(err) {
			// 已不存在则视为成功
			return nil
		}
		return fmt.Errorf("检查容器失败: %w", err)
	}

	opts := types.ContainerRemoveOptions{
		Force:         force,
		RemoveVolumes: true,
	}
	if err := d.client.ContainerRemove(ctx, containerName, opts); err != nil {
		// 如果是404也视为成功
		if client.IsErrNotFound(err) {
			return nil
		}
		// 适配直接调用导致的 http 状态码错误
		if strings.Contains(err.Error(), fmt.Sprintf("%d", http.StatusNotFound)) {
			return nil
		}
		return fmt.Errorf("删除容器失败: %w", err)
	}
	d.logger.Infof("容器删除成功: %s (force=%v)", containerName, force)
	return nil
}

// StopContainer 停止容器（视为暂停）
func (d *DockerClient) StopContainer(ctx context.Context, containerName string, timeout time.Duration) error {
	var stopTimeout *time.Duration
	if timeout >= 0 {
		stopTimeout = &timeout
	}

	if err := d.client.ContainerStop(ctx, containerName, stopTimeout); err != nil {
		if client.IsErrNotFound(err) {
			return nil
		}
		return fmt.Errorf("停止容器失败: %w", err)
	}

	d.logger.Infof("容器停止成功: %s", containerName)
	return nil
}

// StartContainer 启动容器（视为恢复）
func (d *DockerClient) StartContainer(ctx context.Context, containerName string) error {
	if err := d.client.ContainerStart(ctx, containerName, types.ContainerStartOptions{}); err != nil {
		if client.IsErrNotFound(err) {
			return fmt.Errorf("容器 %s 不存在", containerName)
		}
		return fmt.Errorf("启动容器失败: %w", err)
	}
	d.logger.Infof("容器启动成功: %s", containerName)
	return nil
}
