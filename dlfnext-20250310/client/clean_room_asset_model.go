// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCleanRoomAsset interface {
	dara.Model
	String() string
	GoString() string
	SetAlias(v string) *CleanRoomAsset
	GetAlias() *string
	SetAllColumns(v bool) *CleanRoomAsset
	GetAllColumns() *bool
	SetAssetId(v string) *CleanRoomAsset
	GetAssetId() *string
	SetAssetType(v string) *CleanRoomAsset
	GetAssetType() *string
	SetAssetVersion(v int32) *CleanRoomAsset
	GetAssetVersion() *int32
	SetCleanRoomId(v string) *CleanRoomAsset
	GetCleanRoomId() *string
	SetColumns(v []*CleanRoomAssetColumn) *CleanRoomAsset
	GetColumns() []*CleanRoomAssetColumn
	SetCreatedAt(v int64) *CleanRoomAsset
	GetCreatedAt() *int64
	SetCreatedBy(v string) *CleanRoomAsset
	GetCreatedBy() *string
	SetDataLevel(v string) *CleanRoomAsset
	GetDataLevel() *string
	SetOwnerAlias(v string) *CleanRoomAsset
	GetOwnerAlias() *string
	SetSourceCatalogId(v string) *CleanRoomAsset
	GetSourceCatalogId() *string
	SetSourceDatabaseName(v string) *CleanRoomAsset
	GetSourceDatabaseName() *string
	SetSourceTableName(v string) *CleanRoomAsset
	GetSourceTableName() *string
	SetStatus(v string) *CleanRoomAsset
	GetStatus() *string
	SetUpdatedAt(v int64) *CleanRoomAsset
	GetUpdatedAt() *int64
	SetUpdatedBy(v string) *CleanRoomAsset
	GetUpdatedBy() *string
}

type CleanRoomAsset struct {
	// 资产在 Clean Room 内的别名，在同一参与方内唯一，匹配 [a-z][a-z0-9_]{0,63}。
	//
	// example:
	//
	// users
	Alias *string `json:"alias,omitempty" xml:"alias,omitempty"`
	// 是否授权源表全部列（true 表示全部列，false 表示仅授权指定列子集）。
	//
	// example:
	//
	// false
	AllColumns *bool `json:"allColumns,omitempty" xml:"allColumns,omitempty"`
	// 资产唯一标识，由服务端生成，格式为 crd- 加 UUID。
	//
	// example:
	//
	// crd-123e4567-e89b-12d3-a456-426614174000
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// 资产对象类型，当前取值：TABLE。
	//
	// example:
	//
	// TABLE
	AssetType *string `json:"assetType,omitempty" xml:"assetType,omitempty"`
	// 资产可见范围版本号，从 1 开始，每次变更可见列或源表 schema 后递增；修改资产可见列时需传入该值作为乐观锁。
	//
	// example:
	//
	// 1
	AssetVersion *int32 `json:"assetVersion,omitempty" xml:"assetVersion,omitempty"`
	// 资产所属 Clean Room 的 ID。
	//
	// example:
	//
	// cr-123e4567-e89b-12d3-a456-426614174000
	CleanRoomId *string `json:"cleanRoomId,omitempty" xml:"cleanRoomId,omitempty"`
	// 授权给 Clean Room 可见的列名称与数据类型列表。
	Columns []*CleanRoomAssetColumn `json:"columns,omitempty" xml:"columns,omitempty" type:"Repeated"`
	// 资产注册时间，Unix 毫秒时间戳。
	//
	// example:
	//
	// 1735689600000
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// 注册该资产的调用方主体 ARN。
	//
	// example:
	//
	// acs:ram::1234567890123456:root
	CreatedBy *string `json:"createdBy,omitempty" xml:"createdBy,omitempty"`
	// 资产的数据等级，当前取值：L1。
	//
	// example:
	//
	// L1
	DataLevel *string `json:"dataLevel,omitempty" xml:"dataLevel,omitempty"`
	// 注册该资产的参与方别名。
	//
	// example:
	//
	// partner_a
	OwnerAlias *string `json:"ownerAlias,omitempty" xml:"ownerAlias,omitempty"`
	// 源表所属 DLF Paimon catalog ID，仅对资产所有方返回，对其他参与方隐藏。
	//
	// example:
	//
	// clg-paimon-0123456789abcdef0123456789abcdef
	SourceCatalogId *string `json:"sourceCatalogId,omitempty" xml:"sourceCatalogId,omitempty"`
	// 源表所属数据库名称，仅对资产所有方返回，对其他参与方隐藏。
	//
	// example:
	//
	// analytics_db
	SourceDatabaseName *string `json:"sourceDatabaseName,omitempty" xml:"sourceDatabaseName,omitempty"`
	// 源表名称，仅对资产所有方返回，对其他参与方隐藏。
	//
	// example:
	//
	// user_profiles
	SourceTableName *string `json:"sourceTableName,omitempty" xml:"sourceTableName,omitempty"`
	// 资产当前状态，取值：ACTIVE。
	//
	// example:
	//
	// ACTIVE
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 资产最近一次更新时间，Unix 毫秒时间戳。
	//
	// example:
	//
	// 1735693200000
	UpdatedAt *int64 `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// 最近一次更新该资产的调用方主体 ARN。
	//
	// example:
	//
	// acs:ram::1234567890123456:root
	UpdatedBy *string `json:"updatedBy,omitempty" xml:"updatedBy,omitempty"`
}

func (s CleanRoomAsset) String() string {
	return dara.Prettify(s)
}

func (s CleanRoomAsset) GoString() string {
	return s.String()
}

func (s *CleanRoomAsset) GetAlias() *string {
	return s.Alias
}

func (s *CleanRoomAsset) GetAllColumns() *bool {
	return s.AllColumns
}

func (s *CleanRoomAsset) GetAssetId() *string {
	return s.AssetId
}

func (s *CleanRoomAsset) GetAssetType() *string {
	return s.AssetType
}

func (s *CleanRoomAsset) GetAssetVersion() *int32 {
	return s.AssetVersion
}

func (s *CleanRoomAsset) GetCleanRoomId() *string {
	return s.CleanRoomId
}

func (s *CleanRoomAsset) GetColumns() []*CleanRoomAssetColumn {
	return s.Columns
}

func (s *CleanRoomAsset) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *CleanRoomAsset) GetCreatedBy() *string {
	return s.CreatedBy
}

func (s *CleanRoomAsset) GetDataLevel() *string {
	return s.DataLevel
}

func (s *CleanRoomAsset) GetOwnerAlias() *string {
	return s.OwnerAlias
}

func (s *CleanRoomAsset) GetSourceCatalogId() *string {
	return s.SourceCatalogId
}

func (s *CleanRoomAsset) GetSourceDatabaseName() *string {
	return s.SourceDatabaseName
}

func (s *CleanRoomAsset) GetSourceTableName() *string {
	return s.SourceTableName
}

func (s *CleanRoomAsset) GetStatus() *string {
	return s.Status
}

func (s *CleanRoomAsset) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *CleanRoomAsset) GetUpdatedBy() *string {
	return s.UpdatedBy
}

func (s *CleanRoomAsset) SetAlias(v string) *CleanRoomAsset {
	s.Alias = &v
	return s
}

func (s *CleanRoomAsset) SetAllColumns(v bool) *CleanRoomAsset {
	s.AllColumns = &v
	return s
}

func (s *CleanRoomAsset) SetAssetId(v string) *CleanRoomAsset {
	s.AssetId = &v
	return s
}

func (s *CleanRoomAsset) SetAssetType(v string) *CleanRoomAsset {
	s.AssetType = &v
	return s
}

func (s *CleanRoomAsset) SetAssetVersion(v int32) *CleanRoomAsset {
	s.AssetVersion = &v
	return s
}

func (s *CleanRoomAsset) SetCleanRoomId(v string) *CleanRoomAsset {
	s.CleanRoomId = &v
	return s
}

func (s *CleanRoomAsset) SetColumns(v []*CleanRoomAssetColumn) *CleanRoomAsset {
	s.Columns = v
	return s
}

func (s *CleanRoomAsset) SetCreatedAt(v int64) *CleanRoomAsset {
	s.CreatedAt = &v
	return s
}

func (s *CleanRoomAsset) SetCreatedBy(v string) *CleanRoomAsset {
	s.CreatedBy = &v
	return s
}

func (s *CleanRoomAsset) SetDataLevel(v string) *CleanRoomAsset {
	s.DataLevel = &v
	return s
}

func (s *CleanRoomAsset) SetOwnerAlias(v string) *CleanRoomAsset {
	s.OwnerAlias = &v
	return s
}

func (s *CleanRoomAsset) SetSourceCatalogId(v string) *CleanRoomAsset {
	s.SourceCatalogId = &v
	return s
}

func (s *CleanRoomAsset) SetSourceDatabaseName(v string) *CleanRoomAsset {
	s.SourceDatabaseName = &v
	return s
}

func (s *CleanRoomAsset) SetSourceTableName(v string) *CleanRoomAsset {
	s.SourceTableName = &v
	return s
}

func (s *CleanRoomAsset) SetStatus(v string) *CleanRoomAsset {
	s.Status = &v
	return s
}

func (s *CleanRoomAsset) SetUpdatedAt(v int64) *CleanRoomAsset {
	s.UpdatedAt = &v
	return s
}

func (s *CleanRoomAsset) SetUpdatedBy(v string) *CleanRoomAsset {
	s.UpdatedBy = &v
	return s
}

func (s *CleanRoomAsset) Validate() error {
	if s.Columns != nil {
		for _, item := range s.Columns {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
