// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTableInstructionsVO interface {
	dara.Model
	String() string
	GoString() string
	SetAssetCreatedGmt(v string) *TableInstructionsVO
	GetAssetCreatedGmt() *string
	SetAssetDescription(v string) *TableInstructionsVO
	GetAssetDescription() *string
	SetAssetModifiedGmt(v string) *TableInstructionsVO
	GetAssetModifiedGmt() *string
	SetDbId(v int32) *TableInstructionsVO
	GetDbId() *int32
	SetDbType(v string) *TableInstructionsVO
	GetDbType() *string
	SetSummary(v string) *TableInstructionsVO
	GetSummary() *string
	SetTableName(v string) *TableInstructionsVO
	GetTableName() *string
}

type TableInstructionsVO struct {
	// The creation time of the business knowledge, in the yyyy-MM-dd HH:mm:ss format.
	//
	// example:
	//
	// 2026-10-22 10:00:00
	AssetCreatedGmt *string `json:"AssetCreatedGmt,omitempty" xml:"AssetCreatedGmt,omitempty"`
	// The usage instructions for the table, derived from the instructions content in the table knowledge parsing result.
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
	// The database ID in DMS.
	//
	// example:
	//
	// 101
	DbId *int32 `json:"DbId,omitempty" xml:"DbId,omitempty"`
	// The database type, such as mysql for MySQL.
	//
	// example:
	//
	// mysql
	DbType *string `json:"DbType,omitempty" xml:"DbType,omitempty"`
	// The summary of the business knowledge for the table.
	//
	// example:
	//
	// Order business data
	Summary *string `json:"Summary,omitempty" xml:"Summary,omitempty"`
	// The table name.
	//
	// example:
	//
	// orders
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
}

func (s TableInstructionsVO) String() string {
	return dara.Prettify(s)
}

func (s TableInstructionsVO) GoString() string {
	return s.String()
}

func (s *TableInstructionsVO) GetAssetCreatedGmt() *string {
	return s.AssetCreatedGmt
}

func (s *TableInstructionsVO) GetAssetDescription() *string {
	return s.AssetDescription
}

func (s *TableInstructionsVO) GetAssetModifiedGmt() *string {
	return s.AssetModifiedGmt
}

func (s *TableInstructionsVO) GetDbId() *int32 {
	return s.DbId
}

func (s *TableInstructionsVO) GetDbType() *string {
	return s.DbType
}

func (s *TableInstructionsVO) GetSummary() *string {
	return s.Summary
}

func (s *TableInstructionsVO) GetTableName() *string {
	return s.TableName
}

func (s *TableInstructionsVO) SetAssetCreatedGmt(v string) *TableInstructionsVO {
	s.AssetCreatedGmt = &v
	return s
}

func (s *TableInstructionsVO) SetAssetDescription(v string) *TableInstructionsVO {
	s.AssetDescription = &v
	return s
}

func (s *TableInstructionsVO) SetAssetModifiedGmt(v string) *TableInstructionsVO {
	s.AssetModifiedGmt = &v
	return s
}

func (s *TableInstructionsVO) SetDbId(v int32) *TableInstructionsVO {
	s.DbId = &v
	return s
}

func (s *TableInstructionsVO) SetDbType(v string) *TableInstructionsVO {
	s.DbType = &v
	return s
}

func (s *TableInstructionsVO) SetSummary(v string) *TableInstructionsVO {
	s.Summary = &v
	return s
}

func (s *TableInstructionsVO) SetTableName(v string) *TableInstructionsVO {
	s.TableName = &v
	return s
}

func (s *TableInstructionsVO) Validate() error {
	return dara.Validate(s)
}
