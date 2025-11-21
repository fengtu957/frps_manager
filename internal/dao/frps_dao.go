package dao

import (
	"github.com/fengtu957/frps_manager/internal/domain"
)

// FrpsDAO FRPS数据访问对象
type FrpsDAO struct {
	db *DB
}

// NewFrpsDAO 创建FRPS DAO
func NewFrpsDAO(db *DB) *FrpsDAO {
	return &FrpsDAO{db: db}
}

// Create 创建FRPS实例
func (d *FrpsDAO) Create(instance *domain.FrpsInstance) error {
	return d.db.GetDB().Create(instance).Error
}

// GetByID 根据ID获取实例
func (d *FrpsDAO) GetByID(id uint) (*domain.FrpsInstance, error) {
	var instance domain.FrpsInstance
	err := d.db.GetDB().First(&instance, id).Error
	if err != nil {
		return nil, err
	}
	return &instance, nil
}

// GetByName 根据名称获取实例
func (d *FrpsDAO) GetByName(name string) (*domain.FrpsInstance, error) {
	var instance domain.FrpsInstance
	err := d.db.GetDB().Where("name = ?", name).First(&instance).Error
	if err != nil {
		return nil, err
	}
	return &instance, nil
}

// GetByDockerName 根据Docker容器名称获取实例
func (d *FrpsDAO) GetByDockerName(dockerName string) (*domain.FrpsInstance, error) {
	var instance domain.FrpsInstance
	err := d.db.GetDB().Where("docker_name = ?", dockerName).First(&instance).Error
	if err != nil {
		return nil, err
	}
	return &instance, nil
}

// List 获取所有实例列表
func (d *FrpsDAO) List() ([]*domain.FrpsInstance, error) {
	var instances []*domain.FrpsInstance
	err := d.db.GetDB().Order("created_at DESC").Find(&instances).Error
	return instances, err
}

// Update 更新实例
func (d *FrpsDAO) Update(instance *domain.FrpsInstance) error {
	return d.db.GetDB().Save(instance).Error
}

// Delete 删除实例
func (d *FrpsDAO) Delete(id uint) error {
	return d.db.GetDB().Unscoped().Delete(&domain.FrpsInstance{}, id).Error
}

// CountByStatus 统计不同状态的实例数量（需要配合Docker状态使用）
func (d *FrpsDAO) Count() (int64, error) {
	var count int64
	err := d.db.GetDB().Model(&domain.FrpsInstance{}).Count(&count).Error
	return count, err
}

// GetByHostPort 根据监听端口获取实例
func (d *FrpsDAO) GetByHostPort(hostPort int) (*domain.FrpsInstance, error) {
	var instance domain.FrpsInstance
	err := d.db.GetDB().Where("host_port = ?", hostPort).First(&instance).Error
	if err != nil {
		return nil, err
	}
	return &instance, nil
}

// GetByProxyPort 根据代理端口获取实例
func (d *FrpsDAO) GetByProxyPort(proxyPort int) (*domain.FrpsInstance, error) {
	if proxyPort <= 0 {
		return nil, nil // 代理端口为0或未设置，不检查
	}
	var instance domain.FrpsInstance
	err := d.db.GetDB().Where("proxy_port = ? AND proxy_port > 0", proxyPort).First(&instance).Error
	if err != nil {
		return nil, err
	}
	return &instance, nil
}
