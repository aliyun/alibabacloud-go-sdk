// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAgenticResourceOwner interface {
	dara.Model
	String() string
	GoString() string
	SetCatalogAlias(v string) *AgenticResourceOwner
	GetCatalogAlias() *string
	SetCatalogDataSourceType(v string) *AgenticResourceOwner
	GetCatalogDataSourceType() *string
	SetCatalogEnvType(v string) *AgenticResourceOwner
	GetCatalogEnvType() *string
	SetCatalogHost(v string) *AgenticResourceOwner
	GetCatalogHost() *string
	SetCatalogPort(v string) *AgenticResourceOwner
	GetCatalogPort() *string
	SetCatalogUuid(v string) *AgenticResourceOwner
	GetCatalogUuid() *string
	SetDataSourceUuid(v string) *AgenticResourceOwner
	GetDataSourceUuid() *string
	SetDatabaseQualifiedName(v string) *AgenticResourceOwner
	GetDatabaseQualifiedName() *string
	SetDatabaseUuid(v string) *AgenticResourceOwner
	GetDatabaseUuid() *string
	SetGrantBy(v string) *AgenticResourceOwner
	GetGrantBy() *string
	SetGrantFrom(v string) *AgenticResourceOwner
	GetGrantFrom() *string
	SetOwnerPrincipalId(v string) *AgenticResourceOwner
	GetOwnerPrincipalId() *string
	SetOwnerPrincipalType(v string) *AgenticResourceOwner
	GetOwnerPrincipalType() *string
	SetResourceType(v string) *AgenticResourceOwner
	GetResourceType() *string
}

type AgenticResourceOwner struct {
	// 实例别名，来自资源所属 Catalog 的展示属性，仅用于前端展示，与数据权限列表对齐。仅「我的资产 / 负责的资源」查询场景回填，其余场景为 null
	//
	// example:
	//
	// 生产库
	CatalogAlias *string `json:"CatalogAlias,omitempty" xml:"CatalogAlias,omitempty"`
	// 实例数据源类型，仅用于前端展示。仅「我的资产 / 负责的资源」查询场景回填，其余场景为 null
	//
	// example:
	//
	// MYSQL
	CatalogDataSourceType *string `json:"CatalogDataSourceType,omitempty" xml:"CatalogDataSourceType,omitempty"`
	// 实例环境类型，仅用于前端展示。仅「我的资产 / 负责的资源」查询场景回填，其余场景为 null
	//
	// example:
	//
	// prod
	CatalogEnvType *string `json:"CatalogEnvType,omitempty" xml:"CatalogEnvType,omitempty"`
	// 实例 host，仅用于前端展示；内置示例数据源会脱敏为 ******。仅「我的资产 / 负责的资源」查询场景回填，其余场景为 null
	//
	// example:
	//
	// rm-xxxxxxxx.mysql.rds.aliyuncs.com
	CatalogHost *string `json:"CatalogHost,omitempty" xml:"CatalogHost,omitempty"`
	// 实例 port，仅用于前端展示；内置示例数据源会脱敏为 ******。仅「我的资产 / 负责的资源」查询场景回填，其余场景为 null
	//
	// example:
	//
	// 3306
	CatalogPort *string `json:"CatalogPort,omitempty" xml:"CatalogPort,omitempty"`
	// 资源所属 Catalog 的 uuid
	//
	// example:
	//
	// mc-HZ-5d9fbt8wW4AnGZNddXg4f
	CatalogUuid *string `json:"CatalogUuid,omitempty" xml:"CatalogUuid,omitempty"`
	// 资源所属实例数据源 uuid，仅用于前端展示与实例定位，非敏感连接信息不脱敏。仅「我的资产 / 负责的资源」查询场景回填，其余场景为 null
	//
	// example:
	//
	// dsc-HZ-3f2b9a7c1d
	DataSourceUuid *string `json:"DataSourceUuid,omitempty" xml:"DataSourceUuid,omitempty"`
	// 库限定名，仅 ResourceType=DATABASE 且下游回填时有值，便于前端直接展示。MySQL 系为库名本身，PostgreSQL / SQL Server 系为 库名.Schema 名
	//
	// example:
	//
	// finance.public
	DatabaseQualifiedName *string `json:"DatabaseQualifiedName,omitempty" xml:"DatabaseQualifiedName,omitempty"`
	// 库 uuid，仅 ResourceType=DATABASE 时有值
	//
	// example:
	//
	// md-HZ-vXR1ezNGjiDjiV13Gos1N
	DatabaseUuid *string `json:"DatabaseUuid,omitempty" xml:"DatabaseUuid,omitempty"`
	// 登记该归属关系的操作人主体 id。查「我的资产」场景下游不返回该字段，为 null
	//
	// example:
	//
	// usr_6ieggks7zuy6gpfdmgzsjdso
	GrantBy *string `json:"GrantBy,omitempty" xml:"GrantBy,omitempty"`
	// 归属来源渠道。CONSOLE=控制台人工登记；其余值由系统内建归属写入。查「我的资产」场景下游不返回该字段，为 null
	//
	// example:
	//
	// CONSOLE
	GrantFrom *string `json:"GrantFrom,omitempty" xml:"GrantFrom,omitempty"`
	// Owner 主体 id（usr_ / agt_ 前缀的网关内部主体 id，非阿里云 uid）
	//
	// example:
	//
	// usr_wlwp5a7uruanebg5bbdqqf5n
	OwnerPrincipalId *string `json:"OwnerPrincipalId,omitempty" xml:"OwnerPrincipalId,omitempty"`
	// Owner 主体类型。USER=人类用户；AGENT=托管 Agent
	//
	// example:
	//
	// USER
	OwnerPrincipalType *string `json:"OwnerPrincipalType,omitempty" xml:"OwnerPrincipalType,omitempty"`
	// 归属层级。INSTANCE=实例级归属（坐标只有 CatalogUuid）；DATABASE=库级归属（坐标为 CatalogUuid + DatabaseUuid）
	//
	// example:
	//
	// DATABASE
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
}

func (s AgenticResourceOwner) String() string {
	return dara.Prettify(s)
}

func (s AgenticResourceOwner) GoString() string {
	return s.String()
}

func (s *AgenticResourceOwner) GetCatalogAlias() *string {
	return s.CatalogAlias
}

func (s *AgenticResourceOwner) GetCatalogDataSourceType() *string {
	return s.CatalogDataSourceType
}

func (s *AgenticResourceOwner) GetCatalogEnvType() *string {
	return s.CatalogEnvType
}

func (s *AgenticResourceOwner) GetCatalogHost() *string {
	return s.CatalogHost
}

func (s *AgenticResourceOwner) GetCatalogPort() *string {
	return s.CatalogPort
}

func (s *AgenticResourceOwner) GetCatalogUuid() *string {
	return s.CatalogUuid
}

func (s *AgenticResourceOwner) GetDataSourceUuid() *string {
	return s.DataSourceUuid
}

func (s *AgenticResourceOwner) GetDatabaseQualifiedName() *string {
	return s.DatabaseQualifiedName
}

func (s *AgenticResourceOwner) GetDatabaseUuid() *string {
	return s.DatabaseUuid
}

func (s *AgenticResourceOwner) GetGrantBy() *string {
	return s.GrantBy
}

func (s *AgenticResourceOwner) GetGrantFrom() *string {
	return s.GrantFrom
}

func (s *AgenticResourceOwner) GetOwnerPrincipalId() *string {
	return s.OwnerPrincipalId
}

func (s *AgenticResourceOwner) GetOwnerPrincipalType() *string {
	return s.OwnerPrincipalType
}

func (s *AgenticResourceOwner) GetResourceType() *string {
	return s.ResourceType
}

func (s *AgenticResourceOwner) SetCatalogAlias(v string) *AgenticResourceOwner {
	s.CatalogAlias = &v
	return s
}

func (s *AgenticResourceOwner) SetCatalogDataSourceType(v string) *AgenticResourceOwner {
	s.CatalogDataSourceType = &v
	return s
}

func (s *AgenticResourceOwner) SetCatalogEnvType(v string) *AgenticResourceOwner {
	s.CatalogEnvType = &v
	return s
}

func (s *AgenticResourceOwner) SetCatalogHost(v string) *AgenticResourceOwner {
	s.CatalogHost = &v
	return s
}

func (s *AgenticResourceOwner) SetCatalogPort(v string) *AgenticResourceOwner {
	s.CatalogPort = &v
	return s
}

func (s *AgenticResourceOwner) SetCatalogUuid(v string) *AgenticResourceOwner {
	s.CatalogUuid = &v
	return s
}

func (s *AgenticResourceOwner) SetDataSourceUuid(v string) *AgenticResourceOwner {
	s.DataSourceUuid = &v
	return s
}

func (s *AgenticResourceOwner) SetDatabaseQualifiedName(v string) *AgenticResourceOwner {
	s.DatabaseQualifiedName = &v
	return s
}

func (s *AgenticResourceOwner) SetDatabaseUuid(v string) *AgenticResourceOwner {
	s.DatabaseUuid = &v
	return s
}

func (s *AgenticResourceOwner) SetGrantBy(v string) *AgenticResourceOwner {
	s.GrantBy = &v
	return s
}

func (s *AgenticResourceOwner) SetGrantFrom(v string) *AgenticResourceOwner {
	s.GrantFrom = &v
	return s
}

func (s *AgenticResourceOwner) SetOwnerPrincipalId(v string) *AgenticResourceOwner {
	s.OwnerPrincipalId = &v
	return s
}

func (s *AgenticResourceOwner) SetOwnerPrincipalType(v string) *AgenticResourceOwner {
	s.OwnerPrincipalType = &v
	return s
}

func (s *AgenticResourceOwner) SetResourceType(v string) *AgenticResourceOwner {
	s.ResourceType = &v
	return s
}

func (s *AgenticResourceOwner) Validate() error {
	return dara.Validate(s)
}
