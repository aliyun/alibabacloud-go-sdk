// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRLJobDataSourceConfig interface {
	dara.Model
	String() string
	GoString() string
	SetAccessPointId(v string) *RLJobDataSourceConfig
	GetAccessPointId() *string
	SetDataSourceId(v string) *RLJobDataSourceConfig
	GetDataSourceId() *string
	SetDataSourceVersion(v string) *RLJobDataSourceConfig
	GetDataSourceVersion() *string
	SetEnableCache(v bool) *RLJobDataSourceConfig
	GetEnableCache() *bool
	SetModelId(v string) *RLJobDataSourceConfig
	GetModelId() *string
	SetMountAccess(v string) *RLJobDataSourceConfig
	GetMountAccess() *string
	SetMountPath(v string) *RLJobDataSourceConfig
	GetMountPath() *string
	SetOptions(v string) *RLJobDataSourceConfig
	GetOptions() *string
	SetRoleArn(v string) *RLJobDataSourceConfig
	GetRoleArn() *string
	SetRoleChain(v string) *RLJobDataSourceConfig
	GetRoleChain() *string
	SetUri(v string) *RLJobDataSourceConfig
	GetUri() *string
}

type RLJobDataSourceConfig struct {
	// 智算 CPFS 接入点 ID
	//
	// example:
	//
	// ap-example
	AccessPointId *string `json:"AccessPointId,omitempty" xml:"AccessPointId,omitempty"`
	// 数据源 ID，与 Uri、ModelId 三选一
	//
	// example:
	//
	// d-gx8xxxxx
	DataSourceId *string `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
	// 数据源版本
	//
	// example:
	//
	// v1
	DataSourceVersion *string `json:"DataSourceVersion,omitempty" xml:"DataSourceVersion,omitempty"`
	// 是否启用数据缓存
	//
	// example:
	//
	// false
	EnableCache *bool `json:"EnableCache,omitempty" xml:"EnableCache,omitempty"`
	// 要挂载的 ModelGallery 模型 ID，使用有权访问的模型最新版本。与 DataSourceId、Uri 三选一；模型挂载仅支持只读访问。
	//
	// example:
	//
	// model-v63llpfh7u824imbni
	ModelId *string `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// 挂载访问模式
	//
	// example:
	//
	// RO
	MountAccess *string `json:"MountAccess,omitempty" xml:"MountAccess,omitempty"`
	// 工作容器内的绝对挂载路径，RLJob 数据源必填
	//
	// This parameter is required.
	//
	// example:
	//
	// /mnt/input
	MountPath *string `json:"MountPath,omitempty" xml:"MountPath,omitempty"`
	// 数据源扩展配置
	//
	// example:
	//
	// {}
	Options *string `json:"Options,omitempty" xml:"Options,omitempty"`
	// 访问该数据源使用的 RAM 角色 ARN
	//
	// example:
	//
	// acs:ram::1872xxxxxxxxx:role/account-pai-prod
	RoleArn *string `json:"RoleArn,omitempty" xml:"RoleArn,omitempty"`
	// 访问数据源使用的角色链 JSON 字符串
	//
	// example:
	//
	// []
	RoleChain *string `json:"RoleChain,omitempty" xml:"RoleChain,omitempty"`
	// 数据源 URI，与 DataSourceId、ModelId 三选一
	//
	// example:
	//
	// oss://example-bucket/data/
	Uri *string `json:"Uri,omitempty" xml:"Uri,omitempty"`
}

func (s RLJobDataSourceConfig) String() string {
	return dara.Prettify(s)
}

func (s RLJobDataSourceConfig) GoString() string {
	return s.String()
}

func (s *RLJobDataSourceConfig) GetAccessPointId() *string {
	return s.AccessPointId
}

func (s *RLJobDataSourceConfig) GetDataSourceId() *string {
	return s.DataSourceId
}

func (s *RLJobDataSourceConfig) GetDataSourceVersion() *string {
	return s.DataSourceVersion
}

func (s *RLJobDataSourceConfig) GetEnableCache() *bool {
	return s.EnableCache
}

func (s *RLJobDataSourceConfig) GetModelId() *string {
	return s.ModelId
}

func (s *RLJobDataSourceConfig) GetMountAccess() *string {
	return s.MountAccess
}

func (s *RLJobDataSourceConfig) GetMountPath() *string {
	return s.MountPath
}

func (s *RLJobDataSourceConfig) GetOptions() *string {
	return s.Options
}

func (s *RLJobDataSourceConfig) GetRoleArn() *string {
	return s.RoleArn
}

func (s *RLJobDataSourceConfig) GetRoleChain() *string {
	return s.RoleChain
}

func (s *RLJobDataSourceConfig) GetUri() *string {
	return s.Uri
}

func (s *RLJobDataSourceConfig) SetAccessPointId(v string) *RLJobDataSourceConfig {
	s.AccessPointId = &v
	return s
}

func (s *RLJobDataSourceConfig) SetDataSourceId(v string) *RLJobDataSourceConfig {
	s.DataSourceId = &v
	return s
}

func (s *RLJobDataSourceConfig) SetDataSourceVersion(v string) *RLJobDataSourceConfig {
	s.DataSourceVersion = &v
	return s
}

func (s *RLJobDataSourceConfig) SetEnableCache(v bool) *RLJobDataSourceConfig {
	s.EnableCache = &v
	return s
}

func (s *RLJobDataSourceConfig) SetModelId(v string) *RLJobDataSourceConfig {
	s.ModelId = &v
	return s
}

func (s *RLJobDataSourceConfig) SetMountAccess(v string) *RLJobDataSourceConfig {
	s.MountAccess = &v
	return s
}

func (s *RLJobDataSourceConfig) SetMountPath(v string) *RLJobDataSourceConfig {
	s.MountPath = &v
	return s
}

func (s *RLJobDataSourceConfig) SetOptions(v string) *RLJobDataSourceConfig {
	s.Options = &v
	return s
}

func (s *RLJobDataSourceConfig) SetRoleArn(v string) *RLJobDataSourceConfig {
	s.RoleArn = &v
	return s
}

func (s *RLJobDataSourceConfig) SetRoleChain(v string) *RLJobDataSourceConfig {
	s.RoleChain = &v
	return s
}

func (s *RLJobDataSourceConfig) SetUri(v string) *RLJobDataSourceConfig {
	s.Uri = &v
	return s
}

func (s *RLJobDataSourceConfig) Validate() error {
	return dara.Validate(s)
}
