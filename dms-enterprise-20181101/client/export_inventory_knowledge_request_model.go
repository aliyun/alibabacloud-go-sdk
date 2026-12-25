// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExportInventoryKnowledgeRequest interface {
  dara.Model
  String() string
  GoString() string
  SetJobId(v int64) *ExportInventoryKnowledgeRequest
  GetJobId() *int64 
  SetQuery(v string) *ExportInventoryKnowledgeRequest
  GetQuery() *string 
  SetShowType(v string) *ExportInventoryKnowledgeRequest
  GetShowType() *string 
  SetSortBy(v string) *ExportInventoryKnowledgeRequest
  GetSortBy() *string 
  SetSortOrder(v string) *ExportInventoryKnowledgeRequest
  GetSortOrder() *string 
}

type ExportInventoryKnowledgeRequest struct {
  // The ID of the inventory task.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 1001
  JobId *int64 `json:"JobId,omitempty" xml:"JobId,omitempty"`
  // The search keyword used for fuzzy matching of knowledge content.
  // 
  // example:
  // 
  // order
  Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
  // The filter for knowledge display types, such as TABLE, COLUMN, SQL, SEG, LINEAGE, and TERM.
  // 
  // example:
  // 
  // TABLE
  ShowType *string `json:"ShowType,omitempty" xml:"ShowType,omitempty"`
  // The field used for sorting. Valid values: confidence and entityId. Default value: confidence.
  // 
  // example:
  // 
  // confidence
  SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
  // The sort order. Valid values: asc for ascending order and desc for descending order. Default value: desc.
  // 
  // example:
  // 
  // desc
  SortOrder *string `json:"SortOrder,omitempty" xml:"SortOrder,omitempty"`
}

func (s ExportInventoryKnowledgeRequest) String() string {
  return dara.Prettify(s)
}

func (s ExportInventoryKnowledgeRequest) GoString() string {
  return s.String()
}

func (s *ExportInventoryKnowledgeRequest) GetJobId() *int64  {
  return s.JobId
}

func (s *ExportInventoryKnowledgeRequest) GetQuery() *string  {
  return s.Query
}

func (s *ExportInventoryKnowledgeRequest) GetShowType() *string  {
  return s.ShowType
}

func (s *ExportInventoryKnowledgeRequest) GetSortBy() *string  {
  return s.SortBy
}

func (s *ExportInventoryKnowledgeRequest) GetSortOrder() *string  {
  return s.SortOrder
}

func (s *ExportInventoryKnowledgeRequest) SetJobId(v int64) *ExportInventoryKnowledgeRequest {
  s.JobId = &v
  return s
}

func (s *ExportInventoryKnowledgeRequest) SetQuery(v string) *ExportInventoryKnowledgeRequest {
  s.Query = &v
  return s
}

func (s *ExportInventoryKnowledgeRequest) SetShowType(v string) *ExportInventoryKnowledgeRequest {
  s.ShowType = &v
  return s
}

func (s *ExportInventoryKnowledgeRequest) SetSortBy(v string) *ExportInventoryKnowledgeRequest {
  s.SortBy = &v
  return s
}

func (s *ExportInventoryKnowledgeRequest) SetSortOrder(v string) *ExportInventoryKnowledgeRequest {
  s.SortOrder = &v
  return s
}

func (s *ExportInventoryKnowledgeRequest) Validate() error {
  return dara.Validate(s)
}

