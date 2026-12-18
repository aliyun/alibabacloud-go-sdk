// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPaiDashboardImportMountInput interface {
	dara.Model
	String() string
	GoString() string
	SetDataSourceId(v string) *PaiDashboardImportMountInput
	GetDataSourceId() *string
	SetDataSourceVersion(v string) *PaiDashboardImportMountInput
	GetDataSourceVersion() *string
	SetId(v string) *PaiDashboardImportMountInput
	GetId() *string
	SetRoleArn(v string) *PaiDashboardImportMountInput
	GetRoleArn() *string
	SetSourceSubPath(v string) *PaiDashboardImportMountInput
	GetSourceSubPath() *string
	SetUri(v string) *PaiDashboardImportMountInput
	GetUri() *string
}

type PaiDashboardImportMountInput struct {
	// This parameter is mutually exclusive with Uri.
	//
	// example:
	//
	// d-example
	DataSourceId *string `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
	// This parameter applies only to DataSourceId.
	//
	// example:
	//
	// v2
	DataSourceVersion *string `json:"DataSourceVersion,omitempty" xml:"DataSourceVersion,omitempty"`
	// The 12-character lowercase hexadecimal string. This parameter is optional. Use a new identifier when you change the source, version, subdirectory, or role.
	//
	// example:
	//
	// a1b2c3d4e5f6
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// This parameter applies only to OSS dataset IDs or oss:// inline mount addresses. Specify an authorized role within the same account. This parameter is required if the workspace policy requires you to specify a role.
	//
	// example:
	//
	// acs:ram::1234567890123456:role/oss-readonly
	RoleArn *string `json:"RoleArn,omitempty" xml:"RoleArn,omitempty"`
	// This parameter applies only to DataSourceId. If this parameter is omitted, the entire dataset directory is mounted.
	//
	// example:
	//
	// experiments/2026
	SourceSubPath *string `json:"SourceSubPath,omitempty" xml:"SourceSubPath,omitempty"`
	// This parameter is mutually exclusive with DataSourceId. Supported URI schemes include nas://, oss://, cpfs://, and bmcpfs://. Include the directory in the URI. Do not include keys, signatures, or query parameters.
	//
	// example:
	//
	// oss://example-bucket.oss-cn-hangzhou-internal.aliyuncs.com/logs/
	Uri *string `json:"Uri,omitempty" xml:"Uri,omitempty"`
}

func (s PaiDashboardImportMountInput) String() string {
	return dara.Prettify(s)
}

func (s PaiDashboardImportMountInput) GoString() string {
	return s.String()
}

func (s *PaiDashboardImportMountInput) GetDataSourceId() *string {
	return s.DataSourceId
}

func (s *PaiDashboardImportMountInput) GetDataSourceVersion() *string {
	return s.DataSourceVersion
}

func (s *PaiDashboardImportMountInput) GetId() *string {
	return s.Id
}

func (s *PaiDashboardImportMountInput) GetRoleArn() *string {
	return s.RoleArn
}

func (s *PaiDashboardImportMountInput) GetSourceSubPath() *string {
	return s.SourceSubPath
}

func (s *PaiDashboardImportMountInput) GetUri() *string {
	return s.Uri
}

func (s *PaiDashboardImportMountInput) SetDataSourceId(v string) *PaiDashboardImportMountInput {
	s.DataSourceId = &v
	return s
}

func (s *PaiDashboardImportMountInput) SetDataSourceVersion(v string) *PaiDashboardImportMountInput {
	s.DataSourceVersion = &v
	return s
}

func (s *PaiDashboardImportMountInput) SetId(v string) *PaiDashboardImportMountInput {
	s.Id = &v
	return s
}

func (s *PaiDashboardImportMountInput) SetRoleArn(v string) *PaiDashboardImportMountInput {
	s.RoleArn = &v
	return s
}

func (s *PaiDashboardImportMountInput) SetSourceSubPath(v string) *PaiDashboardImportMountInput {
	s.SourceSubPath = &v
	return s
}

func (s *PaiDashboardImportMountInput) SetUri(v string) *PaiDashboardImportMountInput {
	s.Uri = &v
	return s
}

func (s *PaiDashboardImportMountInput) Validate() error {
	return dara.Validate(s)
}
