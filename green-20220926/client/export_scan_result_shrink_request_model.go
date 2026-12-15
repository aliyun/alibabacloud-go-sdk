// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExportScanResultShrinkRequest interface {
  dara.Model
  String() string
  GoString() string
  SetCurrentPage(v int32) *ExportScanResultShrinkRequest
  GetCurrentPage() *int32 
  SetEndDate(v string) *ExportScanResultShrinkRequest
  GetEndDate() *string 
  SetExportMode(v string) *ExportScanResultShrinkRequest
  GetExportMode() *string 
  SetExportName(v string) *ExportScanResultShrinkRequest
  GetExportName() *string 
  SetPageSize(v int32) *ExportScanResultShrinkRequest
  GetPageSize() *int32 
  SetQueryShrink(v string) *ExportScanResultShrinkRequest
  GetQueryShrink() *string 
  SetRegionId(v string) *ExportScanResultShrinkRequest
  GetRegionId() *string 
  SetResourceType(v string) *ExportScanResultShrinkRequest
  GetResourceType() *string 
  SetScene(v string) *ExportScanResultShrinkRequest
  GetScene() *string 
  SetSortShrink(v string) *ExportScanResultShrinkRequest
  GetSortShrink() *string 
  SetStartDate(v string) *ExportScanResultShrinkRequest
  GetStartDate() *string 
}

type ExportScanResultShrinkRequest struct {
  // The current page number.
  // 
  // example:
  // 
  // 1
  CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
  // The end time of the query. Specify the time in the yyyy-MM-dd HH:mm:ss format.
  // 
  // example:
  // 
  // 2024-03-11 10:00:00
  EndDate *string `json:"EndDate,omitempty" xml:"EndDate,omitempty"`
  // The export mode.
  // 
  // example:
  // 
  // async
  ExportMode *string `json:"ExportMode,omitempty" xml:"ExportMode,omitempty"`
  // The export name.
  // 
  // example:
  // 
  // Model Protection-2026-12-09 00:00:00 to 2026-12-15 23:59:59
  ExportName *string `json:"ExportName,omitempty" xml:"ExportName,omitempty"`
  // The number of entries per page.
  // 
  // example:
  // 
  // 20
  PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
  // The query content.
  // 
  // example:
  // 
  // {"RequestId":"D83A46FF-9EA6-1477-A0C3-C8FD57C6F572"}
  QueryShrink *string `json:"Query,omitempty" xml:"Query,omitempty"`
  // The region ID.
  // 
  // example:
  // 
  // cn-shanghai
  RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
  // The resource type.
  // 
  // example:
  // 
  // text
  ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
  // The export scenario.
  // 
  // example:
  // 
  // SCAN_RESULT_EXPORT_MODEL_PROTECTION
  Scene *string `json:"Scene,omitempty" xml:"Scene,omitempty"`
  // The sort field.
  // 
  // example:
  // 
  // {"RequestTime":"desc"}
  SortShrink *string `json:"Sort,omitempty" xml:"Sort,omitempty"`
  // The start time of the query. Specify the time in the yyyy-MM-dd HH:mm:ss format.
  // 
  // example:
  // 
  // 2024-03-10 10:00:00
  StartDate *string `json:"StartDate,omitempty" xml:"StartDate,omitempty"`
}

func (s ExportScanResultShrinkRequest) String() string {
  return dara.Prettify(s)
}

func (s ExportScanResultShrinkRequest) GoString() string {
  return s.String()
}

func (s *ExportScanResultShrinkRequest) GetCurrentPage() *int32  {
  return s.CurrentPage
}

func (s *ExportScanResultShrinkRequest) GetEndDate() *string  {
  return s.EndDate
}

func (s *ExportScanResultShrinkRequest) GetExportMode() *string  {
  return s.ExportMode
}

func (s *ExportScanResultShrinkRequest) GetExportName() *string  {
  return s.ExportName
}

func (s *ExportScanResultShrinkRequest) GetPageSize() *int32  {
  return s.PageSize
}

func (s *ExportScanResultShrinkRequest) GetQueryShrink() *string  {
  return s.QueryShrink
}

func (s *ExportScanResultShrinkRequest) GetRegionId() *string  {
  return s.RegionId
}

func (s *ExportScanResultShrinkRequest) GetResourceType() *string  {
  return s.ResourceType
}

func (s *ExportScanResultShrinkRequest) GetScene() *string  {
  return s.Scene
}

func (s *ExportScanResultShrinkRequest) GetSortShrink() *string  {
  return s.SortShrink
}

func (s *ExportScanResultShrinkRequest) GetStartDate() *string  {
  return s.StartDate
}

func (s *ExportScanResultShrinkRequest) SetCurrentPage(v int32) *ExportScanResultShrinkRequest {
  s.CurrentPage = &v
  return s
}

func (s *ExportScanResultShrinkRequest) SetEndDate(v string) *ExportScanResultShrinkRequest {
  s.EndDate = &v
  return s
}

func (s *ExportScanResultShrinkRequest) SetExportMode(v string) *ExportScanResultShrinkRequest {
  s.ExportMode = &v
  return s
}

func (s *ExportScanResultShrinkRequest) SetExportName(v string) *ExportScanResultShrinkRequest {
  s.ExportName = &v
  return s
}

func (s *ExportScanResultShrinkRequest) SetPageSize(v int32) *ExportScanResultShrinkRequest {
  s.PageSize = &v
  return s
}

func (s *ExportScanResultShrinkRequest) SetQueryShrink(v string) *ExportScanResultShrinkRequest {
  s.QueryShrink = &v
  return s
}

func (s *ExportScanResultShrinkRequest) SetRegionId(v string) *ExportScanResultShrinkRequest {
  s.RegionId = &v
  return s
}

func (s *ExportScanResultShrinkRequest) SetResourceType(v string) *ExportScanResultShrinkRequest {
  s.ResourceType = &v
  return s
}

func (s *ExportScanResultShrinkRequest) SetScene(v string) *ExportScanResultShrinkRequest {
  s.Scene = &v
  return s
}

func (s *ExportScanResultShrinkRequest) SetSortShrink(v string) *ExportScanResultShrinkRequest {
  s.SortShrink = &v
  return s
}

func (s *ExportScanResultShrinkRequest) SetStartDate(v string) *ExportScanResultShrinkRequest {
  s.StartDate = &v
  return s
}

func (s *ExportScanResultShrinkRequest) Validate() error {
  return dara.Validate(s)
}

