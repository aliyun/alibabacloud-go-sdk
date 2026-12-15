// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExportScanResultRequest interface {
  dara.Model
  String() string
  GoString() string
  SetCurrentPage(v int32) *ExportScanResultRequest
  GetCurrentPage() *int32 
  SetEndDate(v string) *ExportScanResultRequest
  GetEndDate() *string 
  SetExportMode(v string) *ExportScanResultRequest
  GetExportMode() *string 
  SetExportName(v string) *ExportScanResultRequest
  GetExportName() *string 
  SetPageSize(v int32) *ExportScanResultRequest
  GetPageSize() *int32 
  SetQuery(v map[string]*string) *ExportScanResultRequest
  GetQuery() map[string]*string 
  SetRegionId(v string) *ExportScanResultRequest
  GetRegionId() *string 
  SetResourceType(v string) *ExportScanResultRequest
  GetResourceType() *string 
  SetScene(v string) *ExportScanResultRequest
  GetScene() *string 
  SetSort(v map[string]*string) *ExportScanResultRequest
  GetSort() map[string]*string 
  SetStartDate(v string) *ExportScanResultRequest
  GetStartDate() *string 
}

type ExportScanResultRequest struct {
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
  Query map[string]*string `json:"Query,omitempty" xml:"Query,omitempty"`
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
  Sort map[string]*string `json:"Sort,omitempty" xml:"Sort,omitempty"`
  // The start time of the query. Specify the time in the yyyy-MM-dd HH:mm:ss format.
  // 
  // example:
  // 
  // 2024-03-10 10:00:00
  StartDate *string `json:"StartDate,omitempty" xml:"StartDate,omitempty"`
}

func (s ExportScanResultRequest) String() string {
  return dara.Prettify(s)
}

func (s ExportScanResultRequest) GoString() string {
  return s.String()
}

func (s *ExportScanResultRequest) GetCurrentPage() *int32  {
  return s.CurrentPage
}

func (s *ExportScanResultRequest) GetEndDate() *string  {
  return s.EndDate
}

func (s *ExportScanResultRequest) GetExportMode() *string  {
  return s.ExportMode
}

func (s *ExportScanResultRequest) GetExportName() *string  {
  return s.ExportName
}

func (s *ExportScanResultRequest) GetPageSize() *int32  {
  return s.PageSize
}

func (s *ExportScanResultRequest) GetQuery() map[string]*string  {
  return s.Query
}

func (s *ExportScanResultRequest) GetRegionId() *string  {
  return s.RegionId
}

func (s *ExportScanResultRequest) GetResourceType() *string  {
  return s.ResourceType
}

func (s *ExportScanResultRequest) GetScene() *string  {
  return s.Scene
}

func (s *ExportScanResultRequest) GetSort() map[string]*string  {
  return s.Sort
}

func (s *ExportScanResultRequest) GetStartDate() *string  {
  return s.StartDate
}

func (s *ExportScanResultRequest) SetCurrentPage(v int32) *ExportScanResultRequest {
  s.CurrentPage = &v
  return s
}

func (s *ExportScanResultRequest) SetEndDate(v string) *ExportScanResultRequest {
  s.EndDate = &v
  return s
}

func (s *ExportScanResultRequest) SetExportMode(v string) *ExportScanResultRequest {
  s.ExportMode = &v
  return s
}

func (s *ExportScanResultRequest) SetExportName(v string) *ExportScanResultRequest {
  s.ExportName = &v
  return s
}

func (s *ExportScanResultRequest) SetPageSize(v int32) *ExportScanResultRequest {
  s.PageSize = &v
  return s
}

func (s *ExportScanResultRequest) SetQuery(v map[string]*string) *ExportScanResultRequest {
  s.Query = v
  return s
}

func (s *ExportScanResultRequest) SetRegionId(v string) *ExportScanResultRequest {
  s.RegionId = &v
  return s
}

func (s *ExportScanResultRequest) SetResourceType(v string) *ExportScanResultRequest {
  s.ResourceType = &v
  return s
}

func (s *ExportScanResultRequest) SetScene(v string) *ExportScanResultRequest {
  s.Scene = &v
  return s
}

func (s *ExportScanResultRequest) SetSort(v map[string]*string) *ExportScanResultRequest {
  s.Sort = v
  return s
}

func (s *ExportScanResultRequest) SetStartDate(v string) *ExportScanResultRequest {
  s.StartDate = &v
  return s
}

func (s *ExportScanResultRequest) Validate() error {
  return dara.Validate(s)
}

