// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCleanRoomAssetSpec interface {
	dara.Model
	String() string
	GoString() string
	SetAlias(v string) *CleanRoomAssetSpec
	GetAlias() *string
	SetAllColumns(v bool) *CleanRoomAssetSpec
	GetAllColumns() *bool
	SetAssetType(v string) *CleanRoomAssetSpec
	GetAssetType() *string
	SetCatalogId(v string) *CleanRoomAssetSpec
	GetCatalogId() *string
	SetColumns(v []*string) *CleanRoomAssetSpec
	GetColumns() []*string
	SetDataLevel(v string) *CleanRoomAssetSpec
	GetDataLevel() *string
	SetDatabaseName(v string) *CleanRoomAssetSpec
	GetDatabaseName() *string
	SetTableName(v string) *CleanRoomAssetSpec
	GetTableName() *string
}

type CleanRoomAssetSpec struct {
	// 资产在 Clean Room 内的别名，在同一参与方内唯一，匹配 [a-z][a-z0-9_]{0,63}。
	//
	// This parameter is required.
	//
	// example:
	//
	// users
	Alias *string `json:"alias,omitempty" xml:"alias,omitempty"`
	// 显式指定是否授权源表全部列（true 表示全部列且 columns 必须为空；false 表示仅授权 columns 指定的列）。
	//
	// example:
	//
	// false
	AllColumns *bool `json:"allColumns,omitempty" xml:"allColumns,omitempty"`
	// 要注册的资产对象类型，当前仅支持 TABLE。
	//
	// This parameter is required.
	//
	// example:
	//
	// TABLE
	AssetType *string `json:"assetType,omitempty" xml:"assetType,omitempty"`
	// 源表所在的 DLF Paimon catalog ID，必须属于调用方账号且处于 RUNNING 状态的非共享 Paimon catalog。
	//
	// This parameter is required.
	//
	// example:
	//
	// clg-paimon-0123456789abcdef0123456789abcdef
	CatalogId *string `json:"catalogId,omitempty" xml:"catalogId,omitempty"`
	// 授权给 Clean Room 可见的列名子集。传入 allColumns=true 时必须省略或为空；传入 allColumns=false 时必须非空；省略 allColumns 且省略 columns 时默认授权全部列。
	Columns []*string `json:"columns,omitempty" xml:"columns,omitempty" type:"Repeated"`
	// 资产的数据等级，当前仅支持 L1。
	//
	// This parameter is required.
	//
	// example:
	//
	// L1
	DataLevel *string `json:"dataLevel,omitempty" xml:"dataLevel,omitempty"`
	// 源表所在的数据库名称。
	//
	// This parameter is required.
	//
	// example:
	//
	// analytics_db
	DatabaseName *string `json:"databaseName,omitempty" xml:"databaseName,omitempty"`
	// 源托管 Paimon 表名称（不支持外表、分支表、SSE-KMS 加密表及含 BLOB 列的表；调用方须具备该表的 SELECT 权限）。
	//
	// This parameter is required.
	//
	// example:
	//
	// user_profiles
	TableName *string `json:"tableName,omitempty" xml:"tableName,omitempty"`
}

func (s CleanRoomAssetSpec) String() string {
	return dara.Prettify(s)
}

func (s CleanRoomAssetSpec) GoString() string {
	return s.String()
}

func (s *CleanRoomAssetSpec) GetAlias() *string {
	return s.Alias
}

func (s *CleanRoomAssetSpec) GetAllColumns() *bool {
	return s.AllColumns
}

func (s *CleanRoomAssetSpec) GetAssetType() *string {
	return s.AssetType
}

func (s *CleanRoomAssetSpec) GetCatalogId() *string {
	return s.CatalogId
}

func (s *CleanRoomAssetSpec) GetColumns() []*string {
	return s.Columns
}

func (s *CleanRoomAssetSpec) GetDataLevel() *string {
	return s.DataLevel
}

func (s *CleanRoomAssetSpec) GetDatabaseName() *string {
	return s.DatabaseName
}

func (s *CleanRoomAssetSpec) GetTableName() *string {
	return s.TableName
}

func (s *CleanRoomAssetSpec) SetAlias(v string) *CleanRoomAssetSpec {
	s.Alias = &v
	return s
}

func (s *CleanRoomAssetSpec) SetAllColumns(v bool) *CleanRoomAssetSpec {
	s.AllColumns = &v
	return s
}

func (s *CleanRoomAssetSpec) SetAssetType(v string) *CleanRoomAssetSpec {
	s.AssetType = &v
	return s
}

func (s *CleanRoomAssetSpec) SetCatalogId(v string) *CleanRoomAssetSpec {
	s.CatalogId = &v
	return s
}

func (s *CleanRoomAssetSpec) SetColumns(v []*string) *CleanRoomAssetSpec {
	s.Columns = v
	return s
}

func (s *CleanRoomAssetSpec) SetDataLevel(v string) *CleanRoomAssetSpec {
	s.DataLevel = &v
	return s
}

func (s *CleanRoomAssetSpec) SetDatabaseName(v string) *CleanRoomAssetSpec {
	s.DatabaseName = &v
	return s
}

func (s *CleanRoomAssetSpec) SetTableName(v string) *CleanRoomAssetSpec {
	s.TableName = &v
	return s
}

func (s *CleanRoomAssetSpec) Validate() error {
	return dara.Validate(s)
}
