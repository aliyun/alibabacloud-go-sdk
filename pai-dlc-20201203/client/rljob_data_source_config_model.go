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
	// The AI computing CPFS access point ID.
	//
	// example:
	//
	// ap-example
	AccessPointId *string `json:"AccessPointId,omitempty" xml:"AccessPointId,omitempty"`
	// The datasource ID. You must specify one of DataSourceId, Uri, or ModelId.
	//
	// example:
	//
	// d-gx8xxxxx
	DataSourceId *string `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
	// The datasource version.
	//
	// example:
	//
	// v1
	DataSourceVersion *string `json:"DataSourceVersion,omitempty" xml:"DataSourceVersion,omitempty"`
	// Specifies whether to enable data caching.
	//
	// example:
	//
	// false
	EnableCache *bool `json:"EnableCache,omitempty" xml:"EnableCache,omitempty"`
	// The ModelGallery model ID to mount. The latest version of the model that you have access to is used. You must specify one of DataSourceId, Uri, or ModelId. Model mounting supports read-only access only.
	//
	// example:
	//
	// model-v63llpfh7u824imbni
	ModelId *string `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The mount access mode.
	//
	// example:
	//
	// RO
	MountAccess *string `json:"MountAccess,omitempty" xml:"MountAccess,omitempty"`
	// The absolute mount path in the worker container. This parameter is required for RLJob datasources.
	//
	// This parameter is required.
	//
	// example:
	//
	// /mnt/input
	MountPath *string `json:"MountPath,omitempty" xml:"MountPath,omitempty"`
	// The extended datasource configuration.
	//
	// example:
	//
	// {}
	Options *string `json:"Options,omitempty" xml:"Options,omitempty"`
	// The ARN of the RAM role used to access the datasource.
	//
	// example:
	//
	// acs:ram::1872xxxxxxxxx:role/account-pai-prod
	RoleArn *string `json:"RoleArn,omitempty" xml:"RoleArn,omitempty"`
	// The JSON string of the role chain used to access the datasource.
	//
	// example:
	//
	// []
	RoleChain *string `json:"RoleChain,omitempty" xml:"RoleChain,omitempty"`
	// The datasource URI. You must specify one of DataSourceId, Uri, or ModelId.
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
