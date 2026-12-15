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
	// The alias of the asset in the Clean Room. The alias must be unique within the same participant and match the regular expression [a-z][a-z0-9_]{0,63}.
	//
	// This parameter is required.
	//
	// example:
	//
	// users
	Alias *string `json:"alias,omitempty" xml:"alias,omitempty"`
	// Specifies whether to authorize all columns of the source table. Valid values:
	//
	// - true: Authorizes all columns. The columns parameter must be empty.
	//
	// - false: Authorizes only the columns specified by the columns parameter.
	//
	// example:
	//
	// false
	AllColumns *bool `json:"allColumns,omitempty" xml:"allColumns,omitempty"`
	// The object type of the asset to register. Currently, only TABLE is supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// TABLE
	AssetType *string `json:"assetType,omitempty" xml:"assetType,omitempty"`
	// The ID of the DLF Paimon catalog where the source table resides. The catalog must belong to the caller\"s account, be in the RUNNING state, and be a non-shared Paimon catalog.
	//
	// This parameter is required.
	//
	// example:
	//
	// clg-paimon-0123456789abcdef0123456789abcdef
	CatalogId *string `json:"catalogId,omitempty" xml:"catalogId,omitempty"`
	// The subset of column names authorized to be visible in the Clean Room. This parameter must be omitted or left empty when allColumns is set to true, and must not be empty when allColumns is set to false. If both allColumns and columns are omitted, all columns are authorized by default.
	Columns []*string `json:"columns,omitempty" xml:"columns,omitempty" type:"Repeated"`
	// The data security level of the asset. Currently, only L1 is supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// L1
	DataLevel *string `json:"dataLevel,omitempty" xml:"dataLevel,omitempty"`
	// The name of the database where the source table resides.
	//
	// This parameter is required.
	//
	// example:
	//
	// analytics_db
	DatabaseName *string `json:"databaseName,omitempty" xml:"databaseName,omitempty"`
	// The name of the source managed Paimon table. External tables, branch tables, SSE-KMS encrypted tables, and tables containing BLOB columns are not supported. The caller must have the SELECT permission on the table.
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
