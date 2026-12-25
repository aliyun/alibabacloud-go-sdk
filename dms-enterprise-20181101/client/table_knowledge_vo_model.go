// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTableKnowledgeVO interface {
	dara.Model
	String() string
	GoString() string
	SetAssetCreatedGmt(v string) *TableKnowledgeVO
	GetAssetCreatedGmt() *string
	SetAssetDescription(v string) *TableKnowledgeVO
	GetAssetDescription() *string
	SetAssetModifiedGmt(v string) *TableKnowledgeVO
	GetAssetModifiedGmt() *string
	SetDbId(v int32) *TableKnowledgeVO
	GetDbId() *int32
	SetDbName(v string) *TableKnowledgeVO
	GetDbName() *string
	SetDbType(v string) *TableKnowledgeVO
	GetDbType() *string
	SetDescription(v string) *TableKnowledgeVO
	GetDescription() *string
	SetEnvType(v string) *TableKnowledgeVO
	GetEnvType() *string
	SetHotLevel(v int32) *TableKnowledgeVO
	GetHotLevel() *int32
	SetInstanceId(v int32) *TableKnowledgeVO
	GetInstanceId() *int32
	SetInstanceName(v string) *TableKnowledgeVO
	GetInstanceName() *string
	SetLevel(v int32) *TableKnowledgeVO
	GetLevel() *int32
	SetLevelType(v string) *TableKnowledgeVO
	GetLevelType() *string
	SetLogic(v bool) *TableKnowledgeVO
	GetLogic() *bool
	SetNumRows(v int64) *TableKnowledgeVO
	GetNumRows() *int64
	SetSchemaName(v string) *TableKnowledgeVO
	GetSchemaName() *string
	SetSize(v int64) *TableKnowledgeVO
	GetSize() *int64
	SetSummary(v string) *TableKnowledgeVO
	GetSummary() *string
	SetTableId(v int64) *TableKnowledgeVO
	GetTableId() *int64
	SetTableName(v string) *TableKnowledgeVO
	GetTableName() *string
	SetTitle(v string) *TableKnowledgeVO
	GetTitle() *string
}

type TableKnowledgeVO struct {
	// The creation time of the business knowledge. The format is yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-10-22 10:00:00
	AssetCreatedGmt *string `json:"AssetCreatedGmt,omitempty" xml:"AssetCreatedGmt,omitempty"`
	// The business knowledge content of the table.
	//
	// example:
	//
	// Stores orders and their associated business information
	AssetDescription *string `json:"AssetDescription,omitempty" xml:"AssetDescription,omitempty"`
	// The last modification time of the business knowledge. The format is yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-10-22 10:30:00
	AssetModifiedGmt *string `json:"AssetModifiedGmt,omitempty" xml:"AssetModifiedGmt,omitempty"`
	// The database ID in DMS.
	//
	// example:
	//
	// 101
	DbId *int32 `json:"DbId,omitempty" xml:"DbId,omitempty"`
	// The database name.
	//
	// example:
	//
	// business_db
	DbName *string `json:"DbName,omitempty" xml:"DbName,omitempty"`
	// The database type. For example, mysql indicates MySQL.
	//
	// example:
	//
	// mysql
	DbType *string `json:"DbType,omitempty" xml:"DbType,omitempty"`
	// The table comment in the CREATE TABLE statement.
	//
	// example:
	//
	// Order table
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The environment type of the instance.
	//
	// example:
	//
	// product
	EnvType *string `json:"EnvType,omitempty" xml:"EnvType,omitempty"`
	// The knowledge popularity level. A value of 0 indicates that no popularity score is available. Values from 1 to 5 indicate popularity levels from low to high.
	//
	// example:
	//
	// 3
	HotLevel *int32 `json:"HotLevel,omitempty" xml:"HotLevel,omitempty"`
	// The instance ID in DMS.
	//
	// example:
	//
	// 10
	InstanceId *int32 `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The instance name.
	//
	// example:
	//
	// Business database instance
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The knowledge level. This parameter is used to distinguish the generation, confirmation, and lock statuses of the knowledge. A value greater than 3 indicates the locked status.
	//
	// example:
	//
	// 5
	Level *int32 `json:"Level,omitempty" xml:"Level,omitempty"`
	// The knowledge status. Valid values:
	//
	// - to_completed: To be supplemented.
	//
	// - to_verify: To be verified.
	//
	// - verified: Verified.
	//
	// - verify_failed: Verification failed.
	//
	// - is_delete: Deleted.
	//
	// - unlocked: Unlocked.
	//
	// - locked: Locked.
	//
	// example:
	//
	// locked
	LevelType *string `json:"LevelType,omitempty" xml:"LevelType,omitempty"`
	// Specifies whether the table is a logical table. Valid values:
	//
	// - true: The table is a logical table.
	//
	// - false: The table is a physical table.
	Logic *bool `json:"Logic,omitempty" xml:"Logic,omitempty"`
	// The number of rows in the table.
	//
	// example:
	//
	// 10000
	NumRows *int64 `json:"NumRows,omitempty" xml:"NumRows,omitempty"`
	// The schema name of the database.
	//
	// example:
	//
	// business_db
	SchemaName *string `json:"SchemaName,omitempty" xml:"SchemaName,omitempty"`
	// The storage capacity of the table. Unit: MB.
	//
	// example:
	//
	// 128
	Size *int64 `json:"Size,omitempty" xml:"Size,omitempty"`
	// The summary of the business knowledge for the table.
	//
	// example:
	//
	// Order business data
	Summary *string `json:"Summary,omitempty" xml:"Summary,omitempty"`
	// The table ID in DMS.
	//
	// example:
	//
	// 1001
	TableId *int64 `json:"TableId,omitempty" xml:"TableId,omitempty"`
	// The table name.
	//
	// example:
	//
	// orders
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
	// The business title of the table.
	//
	// example:
	//
	// Order information
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s TableKnowledgeVO) String() string {
	return dara.Prettify(s)
}

func (s TableKnowledgeVO) GoString() string {
	return s.String()
}

func (s *TableKnowledgeVO) GetAssetCreatedGmt() *string {
	return s.AssetCreatedGmt
}

func (s *TableKnowledgeVO) GetAssetDescription() *string {
	return s.AssetDescription
}

func (s *TableKnowledgeVO) GetAssetModifiedGmt() *string {
	return s.AssetModifiedGmt
}

func (s *TableKnowledgeVO) GetDbId() *int32 {
	return s.DbId
}

func (s *TableKnowledgeVO) GetDbName() *string {
	return s.DbName
}

func (s *TableKnowledgeVO) GetDbType() *string {
	return s.DbType
}

func (s *TableKnowledgeVO) GetDescription() *string {
	return s.Description
}

func (s *TableKnowledgeVO) GetEnvType() *string {
	return s.EnvType
}

func (s *TableKnowledgeVO) GetHotLevel() *int32 {
	return s.HotLevel
}

func (s *TableKnowledgeVO) GetInstanceId() *int32 {
	return s.InstanceId
}

func (s *TableKnowledgeVO) GetInstanceName() *string {
	return s.InstanceName
}

func (s *TableKnowledgeVO) GetLevel() *int32 {
	return s.Level
}

func (s *TableKnowledgeVO) GetLevelType() *string {
	return s.LevelType
}

func (s *TableKnowledgeVO) GetLogic() *bool {
	return s.Logic
}

func (s *TableKnowledgeVO) GetNumRows() *int64 {
	return s.NumRows
}

func (s *TableKnowledgeVO) GetSchemaName() *string {
	return s.SchemaName
}

func (s *TableKnowledgeVO) GetSize() *int64 {
	return s.Size
}

func (s *TableKnowledgeVO) GetSummary() *string {
	return s.Summary
}

func (s *TableKnowledgeVO) GetTableId() *int64 {
	return s.TableId
}

func (s *TableKnowledgeVO) GetTableName() *string {
	return s.TableName
}

func (s *TableKnowledgeVO) GetTitle() *string {
	return s.Title
}

func (s *TableKnowledgeVO) SetAssetCreatedGmt(v string) *TableKnowledgeVO {
	s.AssetCreatedGmt = &v
	return s
}

func (s *TableKnowledgeVO) SetAssetDescription(v string) *TableKnowledgeVO {
	s.AssetDescription = &v
	return s
}

func (s *TableKnowledgeVO) SetAssetModifiedGmt(v string) *TableKnowledgeVO {
	s.AssetModifiedGmt = &v
	return s
}

func (s *TableKnowledgeVO) SetDbId(v int32) *TableKnowledgeVO {
	s.DbId = &v
	return s
}

func (s *TableKnowledgeVO) SetDbName(v string) *TableKnowledgeVO {
	s.DbName = &v
	return s
}

func (s *TableKnowledgeVO) SetDbType(v string) *TableKnowledgeVO {
	s.DbType = &v
	return s
}

func (s *TableKnowledgeVO) SetDescription(v string) *TableKnowledgeVO {
	s.Description = &v
	return s
}

func (s *TableKnowledgeVO) SetEnvType(v string) *TableKnowledgeVO {
	s.EnvType = &v
	return s
}

func (s *TableKnowledgeVO) SetHotLevel(v int32) *TableKnowledgeVO {
	s.HotLevel = &v
	return s
}

func (s *TableKnowledgeVO) SetInstanceId(v int32) *TableKnowledgeVO {
	s.InstanceId = &v
	return s
}

func (s *TableKnowledgeVO) SetInstanceName(v string) *TableKnowledgeVO {
	s.InstanceName = &v
	return s
}

func (s *TableKnowledgeVO) SetLevel(v int32) *TableKnowledgeVO {
	s.Level = &v
	return s
}

func (s *TableKnowledgeVO) SetLevelType(v string) *TableKnowledgeVO {
	s.LevelType = &v
	return s
}

func (s *TableKnowledgeVO) SetLogic(v bool) *TableKnowledgeVO {
	s.Logic = &v
	return s
}

func (s *TableKnowledgeVO) SetNumRows(v int64) *TableKnowledgeVO {
	s.NumRows = &v
	return s
}

func (s *TableKnowledgeVO) SetSchemaName(v string) *TableKnowledgeVO {
	s.SchemaName = &v
	return s
}

func (s *TableKnowledgeVO) SetSize(v int64) *TableKnowledgeVO {
	s.Size = &v
	return s
}

func (s *TableKnowledgeVO) SetSummary(v string) *TableKnowledgeVO {
	s.Summary = &v
	return s
}

func (s *TableKnowledgeVO) SetTableId(v int64) *TableKnowledgeVO {
	s.TableId = &v
	return s
}

func (s *TableKnowledgeVO) SetTableName(v string) *TableKnowledgeVO {
	s.TableName = &v
	return s
}

func (s *TableKnowledgeVO) SetTitle(v string) *TableKnowledgeVO {
	s.Title = &v
	return s
}

func (s *TableKnowledgeVO) Validate() error {
	return dara.Validate(s)
}
