package service

import "github.com/google/wire"

var ProviderSet = wire.NewSet(
	NewHealthService,
	NewAuthService,
	NewSessionManager,
	NewStaticService,
	NewDockerClient,
	NewFrpsService,
	NewAliyunSgService,
)
