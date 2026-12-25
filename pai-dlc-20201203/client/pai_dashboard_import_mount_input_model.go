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
	// 与 Uri 二选一。
	//
	// example:
	//
	// d-example
	DataSourceId *string `json:"DataSourceId,omitempty" xml:"DataSourceId,omitempty"`
	// 仅适用于 DataSourceId。
	//
	// example:
	//
	// v2
	DataSourceVersion *string `json:"DataSourceVersion,omitempty" xml:"DataSourceVersion,omitempty"`
	// 12 位小写十六进制字符串。可省略，更换来源、版本、子目录或角色时使用新标识。
	//
	// example:
	//
	// a1b2c3d4e5f6
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// 仅适用于 OSS 数据集 ID 或 oss:// 直挂地址。请指定同一账号下已授权的角色。工作空间策略要求指定角色时必填。
	//
	// example:
	//
	// acs:ram::1234567890123456:role/oss-readonly
	RoleArn *string `json:"RoleArn,omitempty" xml:"RoleArn,omitempty"`
	// 仅适用于 DataSourceId。省略时挂载整个数据集目录。
	//
	// example:
	//
	// experiments/2026
	SourceSubPath *string `json:"SourceSubPath,omitempty" xml:"SourceSubPath,omitempty"`
	// 与 DataSourceId 二选一。支持 nas://、oss://、cpfs:// 和 bmcpfs://。将目录写在 URI 中，勿包含密钥、签名或查询参数。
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
