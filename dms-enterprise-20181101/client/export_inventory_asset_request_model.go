// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExportInventoryAssetRequest interface {
  dara.Model
  String() string
  GoString() string
  SetJobId(v int64) *ExportInventoryAssetRequest
  GetJobId() *int64 
  SetQuery(v string) *ExportInventoryAssetRequest
  GetQuery() *string 
  SetSortBy(v string) *ExportInventoryAssetRequest
  GetSortBy() *string 
  SetSortOrder(v string) *ExportInventoryAssetRequest
  GetSortOrder() *string 
}

type ExportInventoryAssetRequest struct {
  // The ID of the inventory task.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 1001
  JobId *int64 `json:"JobId,omitempty" xml:"JobId,omitempty"`
  // The search keyword used for fuzzy matching of asset information such as table names.
  // 
  // example:
  // 
  // order
  Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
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

func (s ExportInventoryAssetRequest) String() string {
  return dara.Prettify(s)
}

func (s ExportInventoryAssetRequest) GoString() string {
  return s.String()
}

func (s *ExportInventoryAssetRequest) GetJobId() *int64  {
  return s.JobId
}

func (s *ExportInventoryAssetRequest) GetQuery() *string  {
  return s.Query
}

func (s *ExportInventoryAssetRequest) GetSortBy() *string  {
  return s.SortBy
}

func (s *ExportInventoryAssetRequest) GetSortOrder() *string  {
  return s.SortOrder
}

func (s *ExportInventoryAssetRequest) SetJobId(v int64) *ExportInventoryAssetRequest {
  s.JobId = &v
  return s
}

func (s *ExportInventoryAssetRequest) SetQuery(v string) *ExportInventoryAssetRequest {
  s.Query = &v
  return s
}

func (s *ExportInventoryAssetRequest) SetSortBy(v string) *ExportInventoryAssetRequest {
  s.SortBy = &v
  return s
}

func (s *ExportInventoryAssetRequest) SetSortOrder(v string) *ExportInventoryAssetRequest {
  s.SortOrder = &v
  return s
}

func (s *ExportInventoryAssetRequest) Validate() error {
  return dara.Validate(s)
}

