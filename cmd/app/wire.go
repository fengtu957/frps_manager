//go:build wireinject
// +build wireinject

package main

import (
	"github.com/fengtu957/frps_manager/internal/conf"
	"github.com/fengtu957/frps_manager/internal/dao"
	"github.com/fengtu957/frps_manager/internal/server"
	"github.com/fengtu957/frps_manager/internal/service"
	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

func initApp(bc *conf.Bootstrap, logger log.Logger) (*kratos.App, error) {
	wire.Build(
		provideServerConfig,
		provideAuthConfig,
		provideDatabaseConfig,
		provideDockerConfig,
		provideFrpsConfig,
		provideAliyunConfig,
		dao.ProviderSet,
		service.ProviderSet,
		server.ProviderSet,
		newApp,
	)
	return &kratos.App{}, nil
}

func provideServerConfig(bc *conf.Bootstrap) *conf.Server {
	return bc.Server
}

func provideAuthConfig(bc *conf.Bootstrap) *conf.ServerAuth {
	if bc.Server != nil && bc.Server.Auth != nil {
		return bc.Server.Auth
	}
	// 返回默认配置
	return &conf.ServerAuth{
		Username:       "admin",
		Password:       "admin123",
		SessionTimeout: 1800,
	}
}

func provideDatabaseConfig(bc *conf.Bootstrap) *conf.ServerDatabase {
	if bc.Server != nil && bc.Server.Database != nil {
		return bc.Server.Database
	}
	// 返回默认配置
	return &conf.ServerDatabase{
		SQLitePath: "./data/frps_manager.db",
	}
}

func provideDockerConfig(bc *conf.Bootstrap) *conf.ServerDocker {
	if bc.Server != nil && bc.Server.Docker != nil {
		return bc.Server.Docker
	}
	// 返回默认配置（从环境变量读取）
	return &conf.ServerDocker{
		Host:       "", // 留空则从环境变量读取
		APIVersion: "", // 留空则自动协商
	}
}

func provideFrpsConfig(bc *conf.Bootstrap) *conf.ServerFrps {
	if bc.Server != nil && bc.Server.Frps != nil {
		return bc.Server.Frps
	}
	// 返回默认配置
	return &conf.ServerFrps{
		Image:     "snowdreamtech/frps:latest",
		ConfigDir: "./data/frps_configs",
	}
}

func provideAliyunConfig(bc *conf.Bootstrap) *conf.ServerAliyun {
	if bc.Server != nil && bc.Server.Aliyun != nil {
		return bc.Server.Aliyun
	}
	// 返回默认（为空，表示未配置阿里云）
	return &conf.ServerAliyun{
		DefaultNicType:     "internet",
		DefaultPolicy:      "Accept",
		DefaultPriority:    "1",
		DefaultSourceCidr:  "0.0.0.0/0",
		DefaultIpProtocol:  "tcp",
		DefaultDescription: "managed by frps-manager",
	}
}
