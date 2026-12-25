// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTableKnowledgeInfo interface {
	dara.Model
	String() string
	GoString() string
	SetAssetDescription(v string) *TableKnowledgeInfo
	GetAssetDescription() *string
	SetAssetModifiedGmt(v string) *TableKnowledgeInfo
	GetAssetModifiedGmt() *string
	SetColumnList(v []*ColumnKnowledgeInfo) *TableKnowledgeInfo
	GetColumnList() []*ColumnKnowledgeInfo
	SetDescription(v string) *TableKnowledgeInfo
	GetDescription() *string
	SetLevel(v int32) *TableKnowledgeInfo
	GetLevel() *int32
	SetSummary(v string) *TableKnowledgeInfo
	GetSummary() *string
	SetTableName(v string) *TableKnowledgeInfo
	GetTableName() *string
}

type TableKnowledgeInfo struct {
	// The usage instructions for the table.
	//
	// example:
	//
	// Use order_id to locate orders when querying orders
	AssetDescription *string `json:"AssetDescription,omitempty" xml:"AssetDescription,omitempty"`
	// The last modification time of the business knowledge, in the yyyy-MM-dd HH:mm:ss format.
	//
	// example:
	//
	// 2026-10-22 10:30:00
	AssetModifiedGmt *string `json:"AssetModifiedGmt,omitempty" xml:"AssetModifiedGmt,omitempty"`
	// The column list information.
	ColumnList []*ColumnKnowledgeInfo `json:"ColumnList,omitempty" xml:"ColumnList,omitempty" type:"Repeated"`
	// The table description in the table creation statement.
	//
	// example:
	//
	// Order table
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The knowledge level. It is used to distinguish the generation, confirmation, and lock statuses of the knowledge. A value greater than 3 indicates the locked status.
	//
	// example:
	//
	// 5
	Level *int32 `json:"Level,omitempty" xml:"Level,omitempty"`
	// The business description of the table, which can be edited by calling EditMetaKnowledgeAsset.
	//
	// example:
	//
	// Stores order business data
	Summary *string `json:"Summary,omitempty" xml:"Summary,omitempty"`
	// The table name.
	//
	// example:
	//
	// orders
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
}

func (s TableKnowledgeInfo) String() string {
	return dara.Prettify(s)
}

func (s TableKnowledgeInfo) GoString() string {
	return s.String()
}

func (s *TableKnowledgeInfo) GetAssetDescription() *string {
	return s.AssetDescription
}

func (s *TableKnowledgeInfo) GetAssetModifiedGmt() *string {
	return s.AssetModifiedGmt
}

func (s *TableKnowledgeInfo) GetColumnList() []*ColumnKnowledgeInfo {
	return s.ColumnList
}

func (s *TableKnowledgeInfo) GetDescription() *string {
	return s.Description
}

func (s *TableKnowledgeInfo) GetLevel() *int32 {
	return s.Level
}

func (s *TableKnowledgeInfo) GetSummary() *string {
	return s.Summary
}

func (s *TableKnowledgeInfo) GetTableName() *string {
	return s.TableName
}

func (s *TableKnowledgeInfo) SetAssetDescription(v string) *TableKnowledgeInfo {
	s.AssetDescription = &v
	return s
}

func (s *TableKnowledgeInfo) SetAssetModifiedGmt(v string) *TableKnowledgeInfo {
	s.AssetModifiedGmt = &v
	return s
}

func (s *TableKnowledgeInfo) SetColumnList(v []*ColumnKnowledgeInfo) *TableKnowledgeInfo {
	s.ColumnList = v
	return s
}

func (s *TableKnowledgeInfo) SetDescription(v string) *TableKnowledgeInfo {
	s.Description = &v
	return s
}

func (s *TableKnowledgeInfo) SetLevel(v int32) *TableKnowledgeInfo {
	s.Level = &v
	return s
}

func (s *TableKnowledgeInfo) SetSummary(v string) *TableKnowledgeInfo {
	s.Summary = &v
	return s
}

func (s *TableKnowledgeInfo) SetTableName(v string) *TableKnowledgeInfo {
	s.TableName = &v
	return s
}

func (s *TableKnowledgeInfo) Validate() error {
	if s.ColumnList != nil {
		for _, item := range s.ColumnList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
