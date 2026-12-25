// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iColumnKnowledgeVO interface {
	dara.Model
	String() string
	GoString() string
	SetAssetDescription(v string) *ColumnKnowledgeVO
	GetAssetDescription() *string
	SetAssetModifiedGmt(v string) *ColumnKnowledgeVO
	GetAssetModifiedGmt() *string
	SetAutoIncrement(v bool) *ColumnKnowledgeVO
	GetAutoIncrement() *bool
	SetColumnId(v int64) *ColumnKnowledgeVO
	GetColumnId() *int64
	SetColumnKeyType(v string) *ColumnKnowledgeVO
	GetColumnKeyType() *string
	SetColumnName(v string) *ColumnKnowledgeVO
	GetColumnName() *string
	SetColumnType(v string) *ColumnKnowledgeVO
	GetColumnType() *string
	SetDescription(v string) *ColumnKnowledgeVO
	GetDescription() *string
	SetHotLevel(v int32) *ColumnKnowledgeVO
	GetHotLevel() *int32
	SetLevel(v int32) *ColumnKnowledgeVO
	GetLevel() *int32
	SetLevelType(v string) *ColumnKnowledgeVO
	GetLevelType() *string
	SetNullable(v bool) *ColumnKnowledgeVO
	GetNullable() *bool
	SetPlain(v bool) *ColumnKnowledgeVO
	GetPlain() *bool
	SetPosition(v int32) *ColumnKnowledgeVO
	GetPosition() *int32
	SetSecurityLevel(v string) *ColumnKnowledgeVO
	GetSecurityLevel() *string
	SetTableId(v int64) *ColumnKnowledgeVO
	GetTableId() *int64
	SetTitle(v string) *ColumnKnowledgeVO
	GetTitle() *string
	SetUserSensitivityLevel(v string) *ColumnKnowledgeVO
	GetUserSensitivityLevel() *string
}

type ColumnKnowledgeVO struct {
	// The business knowledge content of the column.
	//
	// example:
	//
	// Uniquely identifies an order
	AssetDescription *string `json:"AssetDescription,omitempty" xml:"AssetDescription,omitempty"`
	// The last modification time of the business knowledge, in the yyyy-MM-dd HH:mm:ss format.
	//
	// example:
	//
	// 2026-10-22 10:30:00
	AssetModifiedGmt *string `json:"AssetModifiedGmt,omitempty" xml:"AssetModifiedGmt,omitempty"`
	// Specifies whether the column is auto-incremented. Valid values:
	//
	// - true: The column is auto-incremented.
	//
	// - false: The column is not auto-incremented.
	AutoIncrement *bool `json:"AutoIncrement,omitempty" xml:"AutoIncrement,omitempty"`
	// The ID of the column in DMS.
	//
	// example:
	//
	// 10001
	ColumnId *int64 `json:"ColumnId,omitempty" xml:"ColumnId,omitempty"`
	// The key type of the column. Valid values:
	//
	// - PRIMARY: Primary key.
	//
	// - UNIQUE: Unique key.
	//
	// - INDEX: Index column.
	//
	// - FOREIGN: Foreign key.
	//
	// If the column has multiple key attributes, the value is returned based on the preceding priority order.
	//
	// example:
	//
	// PRIMARY
	ColumnKeyType *string `json:"ColumnKeyType,omitempty" xml:"ColumnKeyType,omitempty"`
	// The name of the column.
	//
	// example:
	//
	// order_id
	ColumnName *string `json:"ColumnName,omitempty" xml:"ColumnName,omitempty"`
	// The data type of the column, including the length or precision of the type.
	//
	// example:
	//
	// bigint
	ColumnType *string `json:"ColumnType,omitempty" xml:"ColumnType,omitempty"`
	// The column comment in the table creation statement.
	//
	// example:
	//
	// Order number
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The knowledge popularity level. A value of 0 indicates no popularity score. Values from 1 to 5 indicate popularity levels from low to high.
	//
	// example:
	//
	// 3
	HotLevel *int32 `json:"HotLevel,omitempty" xml:"HotLevel,omitempty"`
	// The knowledge level. This level is used to distinguish the generation, confirmation, and lock statuses of the knowledge. A value greater than 3 indicates the locked status.
	//
	// example:
	//
	// 5
	Level *int32 `json:"Level,omitempty" xml:"Level,omitempty"`
	// The knowledge status. Valid values:
	//
	// - to_completed: Pending completion.
	//
	// - to_verify: Pending verification.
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
	// Specifies whether the column allows null values. Valid values:
	//
	// - true: Null values are allowed.
	//
	// - false: Null values are not allowed.
	Nullable *bool `json:"Nullable,omitempty" xml:"Nullable,omitempty"`
	// Specifies whether the current user has plaintext access permissions for the column. Valid values:
	//
	// - true: Plaintext access is allowed.
	//
	// - false: Plaintext access is not allowed.
	Plain *bool `json:"Plain,omitempty" xml:"Plain,omitempty"`
	// The ordinal position of the column in the table definition.
	//
	// example:
	//
	// 1
	Position *int32 `json:"Position,omitempty" xml:"Position,omitempty"`
	// The security level of the column. Valid values:
	//
	// - UNKNOWN: Unknown.
	//
	// - INNER: Internal.
	//
	// - SENSITIVE: Sensitive.
	//
	// - CONFIDENTIAL: Confidential.
	//
	// example:
	//
	// INNER
	SecurityLevel *string `json:"SecurityLevel,omitempty" xml:"SecurityLevel,omitempty"`
	// The ID of the table in DMS.
	//
	// example:
	//
	// 1001
	TableId *int64 `json:"TableId,omitempty" xml:"TableId,omitempty"`
	// The Chinese business name of the column.
	//
	// example:
	//
	// Order number
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The sensitivity level identifier of the column configured by the tenant.
	//
	// example:
	//
	// S1
	UserSensitivityLevel *string `json:"UserSensitivityLevel,omitempty" xml:"UserSensitivityLevel,omitempty"`
}

func (s ColumnKnowledgeVO) String() string {
	return dara.Prettify(s)
}

func (s ColumnKnowledgeVO) GoString() string {
	return s.String()
}

func (s *ColumnKnowledgeVO) GetAssetDescription() *string {
	return s.AssetDescription
}

func (s *ColumnKnowledgeVO) GetAssetModifiedGmt() *string {
	return s.AssetModifiedGmt
}

func (s *ColumnKnowledgeVO) GetAutoIncrement() *bool {
	return s.AutoIncrement
}

func (s *ColumnKnowledgeVO) GetColumnId() *int64 {
	return s.ColumnId
}

func (s *ColumnKnowledgeVO) GetColumnKeyType() *string {
	return s.ColumnKeyType
}

func (s *ColumnKnowledgeVO) GetColumnName() *string {
	return s.ColumnName
}

func (s *ColumnKnowledgeVO) GetColumnType() *string {
	return s.ColumnType
}

func (s *ColumnKnowledgeVO) GetDescription() *string {
	return s.Description
}

func (s *ColumnKnowledgeVO) GetHotLevel() *int32 {
	return s.HotLevel
}

func (s *ColumnKnowledgeVO) GetLevel() *int32 {
	return s.Level
}

func (s *ColumnKnowledgeVO) GetLevelType() *string {
	return s.LevelType
}

func (s *ColumnKnowledgeVO) GetNullable() *bool {
	return s.Nullable
}

func (s *ColumnKnowledgeVO) GetPlain() *bool {
	return s.Plain
}

func (s *ColumnKnowledgeVO) GetPosition() *int32 {
	return s.Position
}

func (s *ColumnKnowledgeVO) GetSecurityLevel() *string {
	return s.SecurityLevel
}

func (s *ColumnKnowledgeVO) GetTableId() *int64 {
	return s.TableId
}

func (s *ColumnKnowledgeVO) GetTitle() *string {
	return s.Title
}

func (s *ColumnKnowledgeVO) GetUserSensitivityLevel() *string {
	return s.UserSensitivityLevel
}

func (s *ColumnKnowledgeVO) SetAssetDescription(v string) *ColumnKnowledgeVO {
	s.AssetDescription = &v
	return s
}

func (s *ColumnKnowledgeVO) SetAssetModifiedGmt(v string) *ColumnKnowledgeVO {
	s.AssetModifiedGmt = &v
	return s
}

func (s *ColumnKnowledgeVO) SetAutoIncrement(v bool) *ColumnKnowledgeVO {
	s.AutoIncrement = &v
	return s
}

func (s *ColumnKnowledgeVO) SetColumnId(v int64) *ColumnKnowledgeVO {
	s.ColumnId = &v
	return s
}

func (s *ColumnKnowledgeVO) SetColumnKeyType(v string) *ColumnKnowledgeVO {
	s.ColumnKeyType = &v
	return s
}

func (s *ColumnKnowledgeVO) SetColumnName(v string) *ColumnKnowledgeVO {
	s.ColumnName = &v
	return s
}

func (s *ColumnKnowledgeVO) SetColumnType(v string) *ColumnKnowledgeVO {
	s.ColumnType = &v
	return s
}

func (s *ColumnKnowledgeVO) SetDescription(v string) *ColumnKnowledgeVO {
	s.Description = &v
	return s
}

func (s *ColumnKnowledgeVO) SetHotLevel(v int32) *ColumnKnowledgeVO {
	s.HotLevel = &v
	return s
}

func (s *ColumnKnowledgeVO) SetLevel(v int32) *ColumnKnowledgeVO {
	s.Level = &v
	return s
}

func (s *ColumnKnowledgeVO) SetLevelType(v string) *ColumnKnowledgeVO {
	s.LevelType = &v
	return s
}

func (s *ColumnKnowledgeVO) SetNullable(v bool) *ColumnKnowledgeVO {
	s.Nullable = &v
	return s
}

func (s *ColumnKnowledgeVO) SetPlain(v bool) *ColumnKnowledgeVO {
	s.Plain = &v
	return s
}

func (s *ColumnKnowledgeVO) SetPosition(v int32) *ColumnKnowledgeVO {
	s.Position = &v
	return s
}

func (s *ColumnKnowledgeVO) SetSecurityLevel(v string) *ColumnKnowledgeVO {
	s.SecurityLevel = &v
	return s
}

func (s *ColumnKnowledgeVO) SetTableId(v int64) *ColumnKnowledgeVO {
	s.TableId = &v
	return s
}

func (s *ColumnKnowledgeVO) SetTitle(v string) *ColumnKnowledgeVO {
	s.Title = &v
	return s
}

func (s *ColumnKnowledgeVO) SetUserSensitivityLevel(v string) *ColumnKnowledgeVO {
	s.UserSensitivityLevel = &v
	return s
}

func (s *ColumnKnowledgeVO) Validate() error {
	return dara.Validate(s)
}
