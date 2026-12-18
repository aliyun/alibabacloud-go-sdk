// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPaiDashboardImportMount interface {
	dara.Model
	String() string
	GoString() string
	SetDataSourceId(v string) *PaiDashboardImportMount
	GetDataSourceId() *string
	SetDataSourceType(v string) *PaiDashboardImportMount
	GetDataSourceType() *string
	SetDataSourceVersion(v string) *PaiDashboardImportMount
	GetDataSourceVersion() *string
	SetId(v string) *PaiDashboardImportMount
	GetId() *string
	SetMountPath(v string) *PaiDashboardImportMount
	GetMountPath() *string
	SetRoleArn(v string) *PaiDashboardImportMount
	GetRoleArn() *string
	SetSourceSubPath(v string) *PaiDashboardImportMount
	GetSourceSubPath() *string
	SetUri(v string) *PaiDashboardImportMount
	GetUri() *string
}

type PaiDashboardImportMount struct {
	// The dataset ID of the current workspace.
	//
	// example:
	//
	// d-example
	DataSourceId *string `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
	// The storage type.
	//
	// example:
	//
	// nas
	DataSourceType *string `json:"DataSourceType,omitempty" xml:"DataSourceType,omitempty"`
	// The dataset version.
	//
	// example:
	//
	// v2
	DataSourceVersion *string `json:"DataSourceVersion,omitempty" xml:"DataSourceVersion,omitempty"`
	// The container mount identifier.
	//
	// example:
	//
	// a1b2c3d4e5f6
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The read-only container path assigned by the platform.
	//
	// example:
	//
	// /mnt/imports/a1b2c3d4e5f6
	MountPath *string `json:"MountPath,omitempty" xml:"MountPath,omitempty"`
	// The RAM role ARN used for OSS mounting.
	//
	// example:
	//
	// acs:ram::1234567890123456:role/oss-readonly
	RoleArn *string `json:"RoleArn,omitempty" xml:"RoleArn,omitempty"`
	// The subdirectory relative to the dataset root directory.
	//
	// example:
	//
	// experiments/2026
	SourceSubPath *string `json:"SourceSubPath,omitempty" xml:"SourceSubPath,omitempty"`
	// The direct mount URI of the read-only import directory.
	//
	// example:
	//
	// oss://example-bucket.oss-cn-hangzhou-internal.aliyuncs.com/logs/
	Uri *string `json:"Uri,omitempty" xml:"Uri,omitempty"`
}

func (s PaiDashboardImportMount) String() string {
	return dara.Prettify(s)
}

func (s PaiDashboardImportMount) GoString() string {
	return s.String()
}

func (s *PaiDashboardImportMount) GetDataSourceId() *string {
	return s.DataSourceId
}

func (s *PaiDashboardImportMount) GetDataSourceType() *string {
	return s.DataSourceType
}

func (s *PaiDashboardImportMount) GetDataSourceVersion() *string {
	return s.DataSourceVersion
}

func (s *PaiDashboardImportMount) GetId() *string {
	return s.Id
}

func (s *PaiDashboardImportMount) GetMountPath() *string {
	return s.MountPath
}

func (s *PaiDashboardImportMount) GetRoleArn() *string {
	return s.RoleArn
}

func (s *PaiDashboardImportMount) GetSourceSubPath() *string {
	return s.SourceSubPath
}

func (s *PaiDashboardImportMount) GetUri() *string {
	return s.Uri
}

func (s *PaiDashboardImportMount) SetDataSourceId(v string) *PaiDashboardImportMount {
	s.DataSourceId = &v
	return s
}

func (s *PaiDashboardImportMount) SetDataSourceType(v string) *PaiDashboardImportMount {
	s.DataSourceType = &v
	return s
}

func (s *PaiDashboardImportMount) SetDataSourceVersion(v string) *PaiDashboardImportMount {
	s.DataSourceVersion = &v
	return s
}

func (s *PaiDashboardImportMount) SetId(v string) *PaiDashboardImportMount {
	s.Id = &v
	return s
}

func (s *PaiDashboardImportMount) SetMountPath(v string) *PaiDashboardImportMount {
	s.MountPath = &v
	return s
}

func (s *PaiDashboardImportMount) SetRoleArn(v string) *PaiDashboardImportMount {
	s.RoleArn = &v
	return s
}

func (s *PaiDashboardImportMount) SetSourceSubPath(v string) *PaiDashboardImportMount {
	s.SourceSubPath = &v
	return s
}

func (s *PaiDashboardImportMount) SetUri(v string) *PaiDashboardImportMount {
	s.Uri = &v
	return s
}

func (s *PaiDashboardImportMount) Validate() error {
	return dara.Validate(s)
}
