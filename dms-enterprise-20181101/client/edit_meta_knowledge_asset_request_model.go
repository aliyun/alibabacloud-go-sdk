// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEditMetaKnowledgeAssetRequest interface {
  dara.Model
  String() string
  GoString() string
  SetAssetDescription(v string) *EditMetaKnowledgeAssetRequest
  GetAssetDescription() *string 
  SetColumnName(v string) *EditMetaKnowledgeAssetRequest
  GetColumnName() *string 
  SetDbId(v int32) *EditMetaKnowledgeAssetRequest
  GetDbId() *int32 
  SetTableName(v string) *EditMetaKnowledgeAssetRequest
  GetTableName() *string 
  SetTableSchemaName(v string) *EditMetaKnowledgeAssetRequest
  GetTableSchemaName() *string 
}

type EditMetaKnowledgeAssetRequest struct {
  // The business knowledge content edited by the user.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // test
  AssetDescription *string `json:"AssetDescription,omitempty" xml:"AssetDescription,omitempty"`
  // The column name. This parameter is used when the content to be edited is a column.
  // 
  // example:
  // 
  // test_column
  ColumnName *string `json:"ColumnName,omitempty" xml:"ColumnName,omitempty"`
  // The physical database ID. You can call the [SearchDatabase](https://help.aliyun.com/document_detail/141876.html) operation to obtain this value.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 1930****
  DbId *int32 `json:"DbId,omitempty" xml:"DbId,omitempty"`
  // The table name.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // table_name
  TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
  // The table schema name. This parameter is passed as the schema name only for SQL Server.
  // 
  // example:
  // 
  // dbo
  TableSchemaName *string `json:"TableSchemaName,omitempty" xml:"TableSchemaName,omitempty"`
}

func (s EditMetaKnowledgeAssetRequest) String() string {
  return dara.Prettify(s)
}

func (s EditMetaKnowledgeAssetRequest) GoString() string {
  return s.String()
}

func (s *EditMetaKnowledgeAssetRequest) GetAssetDescription() *string  {
  return s.AssetDescription
}

func (s *EditMetaKnowledgeAssetRequest) GetColumnName() *string  {
  return s.ColumnName
}

func (s *EditMetaKnowledgeAssetRequest) GetDbId() *int32  {
  return s.DbId
}

func (s *EditMetaKnowledgeAssetRequest) GetTableName() *string  {
  return s.TableName
}

func (s *EditMetaKnowledgeAssetRequest) GetTableSchemaName() *string  {
  return s.TableSchemaName
}

func (s *EditMetaKnowledgeAssetRequest) SetAssetDescription(v string) *EditMetaKnowledgeAssetRequest {
  s.AssetDescription = &v
  return s
}

func (s *EditMetaKnowledgeAssetRequest) SetColumnName(v string) *EditMetaKnowledgeAssetRequest {
  s.ColumnName = &v
  return s
}

func (s *EditMetaKnowledgeAssetRequest) SetDbId(v int32) *EditMetaKnowledgeAssetRequest {
  s.DbId = &v
  return s
}

func (s *EditMetaKnowledgeAssetRequest) SetTableName(v string) *EditMetaKnowledgeAssetRequest {
  s.TableName = &v
  return s
}

func (s *EditMetaKnowledgeAssetRequest) SetTableSchemaName(v string) *EditMetaKnowledgeAssetRequest {
  s.TableSchemaName = &v
  return s
}

func (s *EditMetaKnowledgeAssetRequest) Validate() error {
  return dara.Validate(s)
}

