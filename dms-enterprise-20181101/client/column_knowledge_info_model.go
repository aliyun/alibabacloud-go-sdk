// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iColumnKnowledgeInfo interface {
	dara.Model
	String() string
	GoString() string
	SetAssetDescription(v string) *ColumnKnowledgeInfo
	GetAssetDescription() *string
	SetAssetModifiedGmt(v string) *ColumnKnowledgeInfo
	GetAssetModifiedGmt() *string
	SetColumnName(v string) *ColumnKnowledgeInfo
	GetColumnName() *string
	SetColumnType(v string) *ColumnKnowledgeInfo
	GetColumnType() *string
	SetDescription(v string) *ColumnKnowledgeInfo
	GetDescription() *string
	SetLevel(v int32) *ColumnKnowledgeInfo
	GetLevel() *int32
	SetPosition(v int32) *ColumnKnowledgeInfo
	GetPosition() *int32
}

type ColumnKnowledgeInfo struct {
	// The business knowledge content of the field, which can be edited by calling EditMetaKnowledgeAsset.
	//
	// example:
	//
	// Uniquely identifies an order
	AssetDescription *string `json:"AssetDescription,omitempty" xml:"AssetDescription,omitempty"`
	// The time when the business knowledge was last modified, in the yyyy-MM-dd HH:mm:ss format.
	//
	// example:
	//
	// 2026-10-22 10:30:00
	AssetModifiedGmt *string `json:"AssetModifiedGmt,omitempty" xml:"AssetModifiedGmt,omitempty"`
	// The name of the field.
	//
	// example:
	//
	// order_id
	ColumnName *string `json:"ColumnName,omitempty" xml:"ColumnName,omitempty"`
	// The data type of the field, including its length or precision.
	//
	// example:
	//
	// bigint
	ColumnType *string `json:"ColumnType,omitempty" xml:"ColumnType,omitempty"`
	// The field description in the table creation statement.
	//
	// example:
	//
	// Order ID
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The knowledge level, which is used to distinguish the generation, confirmation, and lock statuses of the knowledge. A value greater than 3 indicates the locked status.
	//
	// example:
	//
	// 5
	Level *int32 `json:"Level,omitempty" xml:"Level,omitempty"`
	// The ordinal position of the field in the table definition.
	//
	// example:
	//
	// 1
	Position *int32 `json:"Position,omitempty" xml:"Position,omitempty"`
}

func (s ColumnKnowledgeInfo) String() string {
	return dara.Prettify(s)
}

func (s ColumnKnowledgeInfo) GoString() string {
	return s.String()
}

func (s *ColumnKnowledgeInfo) GetAssetDescription() *string {
	return s.AssetDescription
}

func (s *ColumnKnowledgeInfo) GetAssetModifiedGmt() *string {
	return s.AssetModifiedGmt
}

func (s *ColumnKnowledgeInfo) GetColumnName() *string {
	return s.ColumnName
}

func (s *ColumnKnowledgeInfo) GetColumnType() *string {
	return s.ColumnType
}

func (s *ColumnKnowledgeInfo) GetDescription() *string {
	return s.Description
}

func (s *ColumnKnowledgeInfo) GetLevel() *int32 {
	return s.Level
}

func (s *ColumnKnowledgeInfo) GetPosition() *int32 {
	return s.Position
}

func (s *ColumnKnowledgeInfo) SetAssetDescription(v string) *ColumnKnowledgeInfo {
	s.AssetDescription = &v
	return s
}

func (s *ColumnKnowledgeInfo) SetAssetModifiedGmt(v string) *ColumnKnowledgeInfo {
	s.AssetModifiedGmt = &v
	return s
}

func (s *ColumnKnowledgeInfo) SetColumnName(v string) *ColumnKnowledgeInfo {
	s.ColumnName = &v
	return s
}

func (s *ColumnKnowledgeInfo) SetColumnType(v string) *ColumnKnowledgeInfo {
	s.ColumnType = &v
	return s
}

func (s *ColumnKnowledgeInfo) SetDescription(v string) *ColumnKnowledgeInfo {
	s.Description = &v
	return s
}

func (s *ColumnKnowledgeInfo) SetLevel(v int32) *ColumnKnowledgeInfo {
	s.Level = &v
	return s
}

func (s *ColumnKnowledgeInfo) SetPosition(v int32) *ColumnKnowledgeInfo {
	s.Position = &v
	return s
}

func (s *ColumnKnowledgeInfo) Validate() error {
	return dara.Validate(s)
}
