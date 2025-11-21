package service

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/fengtu957/frps_manager/internal/common"
	"github.com/fengtu957/frps_manager/internal/conf"
	"github.com/fengtu957/frps_manager/internal/ierr"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	ecs "github.com/alibabacloud-go/ecs-20140526/v4/client"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/go-kratos/kratos/v2/log"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

// AliyunSgService 阿里云安全组服务
type AliyunSgService struct {
	logger *log.Helper
	cfg    *conf.ServerAliyun
}

func NewAliyunSgService(logger log.Logger, cfg *conf.ServerAliyun) *AliyunSgService {
	return &AliyunSgService{
		logger: log.NewHelper(logger),
		cfg:    cfg,
	}
}

// Routes 注册路由
func (s *AliyunSgService) Routes(r *khttp.Router) {
	r.GET("/api/aliyun/sg/rules", common.HandlerFunc(s.ListRulesHandler))
	r.POST("/api/aliyun/sg/rules", common.HandlerFunc(s.AddRuleHandler))
	r.DELETE("/api/aliyun/sg/rules", common.HandlerFunc(s.DeleteRuleHandler))
}

func (s *AliyunSgService) mustClient() (*ecs.Client, error) {
	if s.cfg == nil || s.cfg.AccessKeyID == "" || s.cfg.AccessKeySecret == "" || s.cfg.RegionID == "" || s.cfg.SecurityGroupID == "" {
		return nil, fmt.Errorf("阿里云配置不完整，请在config.yaml中配置aliyun.access_key_id/access_key_secret/region_id/security_group_id")
	}
	config := &openapi.Config{
		AccessKeyId:     tea.String(s.cfg.AccessKeyID),
		AccessKeySecret: tea.String(s.cfg.AccessKeySecret),
		RegionId:        tea.String(s.cfg.RegionID),
	}
	return ecs.NewClient(config)
}

// SgRuleDTO 规则传输对象（部分字段）
type SgRuleDTO struct {
	Direction      string `json:"direction"`        // ingress/egress
	IpProtocol     string `json:"ip_protocol"`      // tcp/udp/all
	PortRange      string `json:"port_range"`       // 80/80 或 10000/20000
	Policy         string `json:"policy"`           // Accept/Drop
	Priority       string `json:"priority"`         // 1-100
	NicType        string `json:"nic_type"`         // internet/intranet
	SourceCidrIp   string `json:"source_cidr_ip"`   // 入方向
	DestCidrIp     string `json:"dest_cidr_ip"`     // 出方向
	Description    string `json:"description"`      // 描述
	IPv6SourceCidr string `json:"ipv6_source_cidr"` // 可选
	IPv6DestCidr   string `json:"ipv6_dest_cidr"`   // 可选
}

// ListRulesHandler 获取安全组当前规则（只展示关键字段）
func (s *AliyunSgService) ListRulesHandler(ctx khttp.Context) (any, error) {
	client, err := s.mustClient()
	if err != nil {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, err.Error())
	}
	req := &ecs.DescribeSecurityGroupAttributeRequest{
		RegionId:        tea.String(s.cfg.RegionID),
		SecurityGroupId: tea.String(s.cfg.SecurityGroupID),
	}
	resp, err := client.DescribeSecurityGroupAttribute(req)
	if err != nil {
		return nil, ierr.NewError(ierr.CodeInternalError, fmt.Sprintf("查询安全组规则失败: %v", err))
	}
	perms := []*ecs.DescribeSecurityGroupAttributeResponseBodyPermissionsPermission{}
	if resp != nil && resp.Body != nil && resp.Body.Permissions != nil && resp.Body.Permissions.Permission != nil {
		perms = resp.Body.Permissions.Permission
	}
	result := make([]map[string]string, 0, len(perms))
	for _, p := range perms {
		item := map[string]string{
			"direction":        strings.ToLower(tea.StringValue(p.Direction)),
			"ip_protocol":      tea.StringValue(p.IpProtocol),
			"port_range":       tea.StringValue(p.PortRange),
			"policy":           tea.StringValue(p.Policy),
			"priority":         tea.StringValue(p.Priority),
			"nic_type":         tea.StringValue(p.NicType),
			"source_cidr_ip":   tea.StringValue(p.SourceCidrIp),
			"dest_cidr_ip":     tea.StringValue(p.DestCidrIp),
			"description":      tea.StringValue(p.Description),
			"ipv6_source_cidr": tea.StringValue(p.Ipv6SourceCidrIp),
			"ipv6_dest_cidr":   tea.StringValue(p.Ipv6DestCidrIp),
		}
		result = append(result, item)
	}
	return map[string]any{
		"security_group_id": s.cfg.SecurityGroupID,
		"region_id":         s.cfg.RegionID,
		"rules":             result,
	}, nil
}

// AddRuleHandler 新增规则（默认入方向ingress）
func (s *AliyunSgService) AddRuleHandler(ctx khttp.Context) (any, error) {
	client, err := s.mustClient()
	if err != nil {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, err.Error())
	}
	var reqBody SgRuleDTO
	if err := json.NewDecoder(ctx.Request().Body).Decode(&reqBody); err != nil {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("请求参数解析失败: %v", err))
	}
	if reqBody.PortRange == "" {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, "端口范围port_range不能为空，示例：\"7000/7000\"")
	}
	if reqBody.IpProtocol == "" {
		reqBody.IpProtocol = s.cfg.DefaultIpProtocol
	}
	if reqBody.Policy == "" {
		reqBody.Policy = s.cfg.DefaultPolicy
	}
	if reqBody.Priority == "" {
		reqBody.Priority = s.cfg.DefaultPriority
	}
	if reqBody.NicType == "" {
		reqBody.NicType = s.cfg.DefaultNicType
	}
	if reqBody.Description == "" {
		reqBody.Description = s.cfg.DefaultDescription
	}
	if reqBody.Direction == "" {
		reqBody.Direction = "ingress"
	}
	if strings.ToLower(reqBody.Direction) == "ingress" {
		if reqBody.SourceCidrIp == "" && reqBody.IPv6SourceCidr == "" {
			reqBody.SourceCidrIp = s.cfg.DefaultSourceCidr
		}
		authReq := &ecs.AuthorizeSecurityGroupRequest{
			RegionId:         tea.String(s.cfg.RegionID),
			SecurityGroupId:  tea.String(s.cfg.SecurityGroupID),
			IpProtocol:       tea.String(reqBody.IpProtocol),
			PortRange:        tea.String(reqBody.PortRange),
			Policy:           tea.String(reqBody.Policy),
			Priority:         tea.String(reqBody.Priority),
			NicType:          tea.String(reqBody.NicType),
			SourceCidrIp:     tea.String(reqBody.SourceCidrIp),
			Ipv6SourceCidrIp: tea.String(reqBody.IPv6SourceCidr),
			Description:      tea.String(reqBody.Description),
		}
		_, err = client.AuthorizeSecurityGroup(authReq)
		if err != nil {
			return nil, ierr.NewError(ierr.CodeInternalError, fmt.Sprintf("新增入方向规则失败: %v", err))
		}
	} else {
		if reqBody.DestCidrIp == "" && reqBody.IPv6DestCidr == "" {
			reqBody.DestCidrIp = s.cfg.DefaultSourceCidr
		}
		authReq := &ecs.AuthorizeSecurityGroupEgressRequest{
			RegionId:        tea.String(s.cfg.RegionID),
			SecurityGroupId: tea.String(s.cfg.SecurityGroupID),
			IpProtocol:      tea.String(reqBody.IpProtocol),
			PortRange:       tea.String(reqBody.PortRange),
			Policy:          tea.String(reqBody.Policy),
			Priority:        tea.String(reqBody.Priority),
			NicType:         tea.String(reqBody.NicType),
			DestCidrIp:      tea.String(reqBody.DestCidrIp),
			Ipv6DestCidrIp:  tea.String(reqBody.IPv6DestCidr),
			Description:     tea.String(reqBody.Description),
		}
		_, err = client.AuthorizeSecurityGroupEgress(authReq)
		if err != nil {
			return nil, ierr.NewError(ierr.CodeInternalError, fmt.Sprintf("新增出方向规则失败: %v", err))
		}
	}
	return map[string]string{"result": "success"}, nil
}

// DeleteRuleHandler 删除规则（通过匹配参数撤销）
func (s *AliyunSgService) DeleteRuleHandler(ctx khttp.Context) (any, error) {
	client, err := s.mustClient()
	if err != nil {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, err.Error())
	}
	var reqBody SgRuleDTO
	if err := json.NewDecoder(ctx.Request().Body).Decode(&reqBody); err != nil {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, fmt.Sprintf("请求参数解析失败: %v", err))
	}
	if reqBody.PortRange == "" || reqBody.IpProtocol == "" {
		return nil, ierr.NewError(ierr.CodeInvalidArgument, "删除规则需要提供 ip_protocol 与 port_range")
	}
	if reqBody.Priority == "" {
		reqBody.Priority = s.cfg.DefaultPriority
	}
	if reqBody.NicType == "" {
		reqBody.NicType = s.cfg.DefaultNicType
	}
	if reqBody.Direction == "" {
		reqBody.Direction = "ingress"
	}
	if strings.ToLower(reqBody.Direction) == "ingress" {
		revokeReq := &ecs.RevokeSecurityGroupRequest{
			RegionId:         tea.String(s.cfg.RegionID),
			SecurityGroupId:  tea.String(s.cfg.SecurityGroupID),
			IpProtocol:       tea.String(reqBody.IpProtocol),
			PortRange:        tea.String(reqBody.PortRange),
			NicType:          tea.String(reqBody.NicType),
			Priority:         tea.String(reqBody.Priority),
			SourceCidrIp:     tea.String(reqBody.SourceCidrIp),
			Ipv6SourceCidrIp: tea.String(reqBody.IPv6SourceCidr),
		}
		_, err = client.RevokeSecurityGroup(revokeReq)
		if err != nil {
			return nil, ierr.NewError(ierr.CodeInternalError, fmt.Sprintf("删除入方向规则失败: %v", err))
		}
	} else {
		revokeReq := &ecs.RevokeSecurityGroupEgressRequest{
			RegionId:        tea.String(s.cfg.RegionID),
			SecurityGroupId: tea.String(s.cfg.SecurityGroupID),
			IpProtocol:      tea.String(reqBody.IpProtocol),
			PortRange:       tea.String(reqBody.PortRange),
			NicType:         tea.String(reqBody.NicType),
			Priority:        tea.String(reqBody.Priority),
			DestCidrIp:      tea.String(reqBody.DestCidrIp),
			Ipv6DestCidrIp:  tea.String(reqBody.IPv6DestCidr),
		}
		_, err = client.RevokeSecurityGroupEgress(revokeReq)
		if err != nil {
			return nil, ierr.NewError(ierr.CodeInternalError, fmt.Sprintf("删除出方向规则失败: %v", err))
		}
	}
	return map[string]string{"result": "success"}, nil
}

// AddRule 添加安全组规则（内部方法，供其他服务调用）
func (s *AliyunSgService) AddRule(rule SgRuleDTO) error {
	client, err := s.mustClient()
	if err != nil {
		return err
	}
	if rule.PortRange == "" {
		return fmt.Errorf("端口范围port_range不能为空")
	}
	if rule.IpProtocol == "" {
		rule.IpProtocol = s.cfg.DefaultIpProtocol
	}
	if rule.Policy == "" {
		rule.Policy = s.cfg.DefaultPolicy
	}
	if rule.Priority == "" {
		rule.Priority = s.cfg.DefaultPriority
	}
	if rule.NicType == "" {
		rule.NicType = s.cfg.DefaultNicType
	}
	if rule.Description == "" {
		rule.Description = s.cfg.DefaultDescription
	}
	if rule.Direction == "" {
		rule.Direction = "ingress"
	}
	if strings.ToLower(rule.Direction) == "ingress" {
		if rule.SourceCidrIp == "" && rule.IPv6SourceCidr == "" {
			rule.SourceCidrIp = s.cfg.DefaultSourceCidr
		}
		authReq := &ecs.AuthorizeSecurityGroupRequest{
			RegionId:         tea.String(s.cfg.RegionID),
			SecurityGroupId:  tea.String(s.cfg.SecurityGroupID),
			IpProtocol:       tea.String(rule.IpProtocol),
			PortRange:        tea.String(rule.PortRange),
			Policy:           tea.String(rule.Policy),
			Priority:         tea.String(rule.Priority),
			NicType:          tea.String(rule.NicType),
			SourceCidrIp:     tea.String(rule.SourceCidrIp),
			Ipv6SourceCidrIp: tea.String(rule.IPv6SourceCidr),
			Description:      tea.String(rule.Description),
		}
		_, err = client.AuthorizeSecurityGroup(authReq)
		if err != nil {
			return fmt.Errorf("新增入方向规则失败: %v", err)
		}
	} else {
		if rule.DestCidrIp == "" && rule.IPv6DestCidr == "" {
			rule.DestCidrIp = s.cfg.DefaultSourceCidr
		}
		authReq := &ecs.AuthorizeSecurityGroupEgressRequest{
			RegionId:        tea.String(s.cfg.RegionID),
			SecurityGroupId: tea.String(s.cfg.SecurityGroupID),
			IpProtocol:      tea.String(rule.IpProtocol),
			PortRange:       tea.String(rule.PortRange),
			Policy:          tea.String(rule.Policy),
			Priority:        tea.String(rule.Priority),
			NicType:         tea.String(rule.NicType),
			DestCidrIp:      tea.String(rule.DestCidrIp),
			Ipv6DestCidrIp:  tea.String(rule.IPv6DestCidr),
			Description:     tea.String(rule.Description),
		}
		_, err = client.AuthorizeSecurityGroupEgress(authReq)
		if err != nil {
			return fmt.Errorf("新增出方向规则失败: %v", err)
		}
	}
	return nil
}

// DeleteRule 删除安全组规则（内部方法，供其他服务调用）
func (s *AliyunSgService) DeleteRule(rule SgRuleDTO) error {
	client, err := s.mustClient()
	if err != nil {
		return err
	}
	if rule.PortRange == "" || rule.IpProtocol == "" {
		return fmt.Errorf("删除规则需要提供 ip_protocol 与 port_range")
	}
	if rule.Priority == "" {
		rule.Priority = s.cfg.DefaultPriority
	}
	if rule.NicType == "" {
		rule.NicType = s.cfg.DefaultNicType
	}
	if rule.Direction == "" {
		rule.Direction = "ingress"
	}
	if strings.ToLower(rule.Direction) == "ingress" {
		revokeReq := &ecs.RevokeSecurityGroupRequest{
			RegionId:         tea.String(s.cfg.RegionID),
			SecurityGroupId:  tea.String(s.cfg.SecurityGroupID),
			IpProtocol:       tea.String(rule.IpProtocol),
			PortRange:        tea.String(rule.PortRange),
			NicType:          tea.String(rule.NicType),
			Priority:         tea.String(rule.Priority),
			SourceCidrIp:     tea.String(rule.SourceCidrIp),
			Ipv6SourceCidrIp: tea.String(rule.IPv6SourceCidr),
		}
		_, err = client.RevokeSecurityGroup(revokeReq)
		if err != nil {
			return fmt.Errorf("删除入方向规则失败: %v", err)
		}
	} else {
		revokeReq := &ecs.RevokeSecurityGroupEgressRequest{
			RegionId:        tea.String(s.cfg.RegionID),
			SecurityGroupId: tea.String(s.cfg.SecurityGroupID),
			IpProtocol:      tea.String(rule.IpProtocol),
			PortRange:       tea.String(rule.PortRange),
			NicType:         tea.String(rule.NicType),
			Priority:        tea.String(rule.Priority),
			DestCidrIp:      tea.String(rule.DestCidrIp),
			Ipv6DestCidrIp:  tea.String(rule.IPv6DestCidr),
		}
		_, err = client.RevokeSecurityGroupEgress(revokeReq)
		if err != nil {
			return fmt.Errorf("删除出方向规则失败: %v", err)
		}
	}
	return nil
}
