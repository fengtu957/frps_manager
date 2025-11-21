package conf

type Bootstrap struct {
	Server *Server `json:"server" yaml:"server"`
}

type Server struct {
	HTTP     *ServerHTTP     `json:"http" yaml:"http"`
	Auth     *ServerAuth     `json:"auth" yaml:"auth"`
	Database *ServerDatabase `json:"database" yaml:"database"`
	Docker   *ServerDocker   `json:"docker" yaml:"docker"`
	Frps     *ServerFrps     `json:"frps" yaml:"frps"`
	Aliyun   *ServerAliyun   `json:"aliyun" yaml:"aliyun"`
}

type ServerHTTP struct {
	Addr    string `json:"addr" yaml:"addr"`
	Timeout int64  `json:"timeout" yaml:"timeout"`
}

type ServerAuth struct {
	Username       string `json:"username" yaml:"username"`
	Password       string `json:"password" yaml:"password"`
	SessionTimeout int64  `json:"session_timeout" yaml:"session_timeout"` // 会话过期时间（秒）
}

type ServerDatabase struct {
	SQLitePath string `json:"sqlite_path" yaml:"sqlite_path"` // SQLite数据库文件路径
}

type ServerDocker struct {
	Host       string `json:"host" yaml:"host"`               // Docker连接地址
	APIVersion string `json:"api_version" yaml:"api_version"` // Docker API版本，留空则自动协商
}

type ServerFrps struct {
	Image           string            `json:"image" yaml:"image"`                         // FRPS镜像名称，例如: snowdreamtech/frps:latest
	ConfigDir       string            `json:"config_dir" yaml:"config_dir"`               // FRPS配置文件存放目录（容器内路径）
	DockerConfigDir string            `json:"docker_config_dir" yaml:"docker_config_dir"` // FRPS配置文件在宿主机上的物理路径（用于Docker挂载）
	Client          *ServerFrpsClient `json:"client" yaml:"client"`                       // FRPC客户端相关配置
	ServerHost      string            `json:"server_host" yaml:"server_host"`             // FRPS服务器地址
}

// ServerFrpsClient 客户端相关配置
type ServerFrpsClient struct {
	Image string `json:"image" yaml:"image"` // FRPC镜像名称，例如: snowdreamtech/frpc:latest
}

// ServerAliyun 阿里云相关配置
type ServerAliyun struct {
	AccessKeyID     string `json:"access_key_id" yaml:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret" yaml:"access_key_secret"`
	RegionID        string `json:"region_id" yaml:"region_id"`
	SecurityGroupID string `json:"security_group_id" yaml:"security_group_id"`
	// 默认参数
	DefaultNicType     string `json:"default_nic_type" yaml:"default_nic_type"`       // internet/intranet，默认 internet
	DefaultPolicy      string `json:"default_policy" yaml:"default_policy"`           // Accept/Drop，默认 Accept
	DefaultPriority    string `json:"default_priority" yaml:"default_priority"`       // 1-100，默认 1
	DefaultSourceCidr  string `json:"default_source_cidr" yaml:"default_source_cidr"` // 默认 0.0.0.0/0
	DefaultIpProtocol  string `json:"default_ip_protocol" yaml:"default_ip_protocol"` // tcp/udp，默认 tcp
	DefaultDescription string `json:"default_description" yaml:"default_description"` // 规则描述默认值
}
