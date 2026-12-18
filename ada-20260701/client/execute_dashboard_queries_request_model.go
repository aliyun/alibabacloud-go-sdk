// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecuteDashboardQueriesRequest interface {
  dara.Model
  String() string
  GoString() string
  SetAutoPin(v bool) *ExecuteDashboardQueriesRequest
  GetAutoPin() *bool 
  SetDashboardId(v string) *ExecuteDashboardQueriesRequest
  GetDashboardId() *string 
  SetDashboardVersion(v string) *ExecuteDashboardQueriesRequest
  GetDashboardVersion() *string 
  SetFilterValues(v string) *ExecuteDashboardQueriesRequest
  GetFilterValues() *string 
  SetQueryIds(v []*string) *ExecuteDashboardQueriesRequest
  GetQueryIds() []*string 
  SetReuseSucceededResults(v bool) *ExecuteDashboardQueriesRequest
  GetReuseSucceededResults() *bool 
}

type ExecuteDashboardQueriesRequest struct {
  // Default value: `false`. If this parameter is set to `true` (only allowed for `EDIT` or `OWNER`), the results are automatically pinned to the target version and the current `FilterValues` are confirmed after all queries in the batch succeed. If the target is a published version, the data for readers is updated immediately.
  // 
  // example:
  // 
  // false
  AutoPin *bool `json:"AutoPin,omitempty" xml:"AutoPin,omitempty"`
  // The unique identifier of the target dashboard.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // dash_0123456789abcdef0123456789abcdef
  DashboardId *string `json:"DashboardId,omitempty" xml:"DashboardId,omitempty"`
  // The saved dashboard version number to which the queries to be executed belong. The value is a positive integer string.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 2
  DashboardVersion *string `json:"DashboardVersion,omitempty" xml:"DashboardVersion,omitempty"`
  // The filter value mapping used for this execution. The value is a JSON object string where the key is `filterId`. The size cannot exceed 2 MiB. If this parameter is not specified, the saved filter values of the target version are used.
  // 
  // example:
  // 
  // {"region":"cn-hangzhou"}
  FilterValues *string `json:"FilterValues,omitempty" xml:"FilterValues,omitempty"`
  // The array of logical query IDs to be executed. You can specify 1 to 50 items, and duplicates are not allowed. If this parameter is omitted, all queries in the target version are executed.
  // 
  // example:
  // 
  // ["q_revenue_daily"]
  QueryIds []*string `json:"QueryIds,omitempty" xml:"QueryIds,omitempty" type:"Repeated"`
  // Specifies whether to reuse pinned successful results that have identical inputs. Default value: `false`. If this parameter is set to `true` and a reuse hit occurs, the corresponding item returns `Status: "REUSED"`. Only pinned results are reused, and unpinned executions are not reused. The `READ` role does not reuse author results.
  // 
  // example:
  // 
  // false
  ReuseSucceededResults *bool `json:"ReuseSucceededResults,omitempty" xml:"ReuseSucceededResults,omitempty"`
}

func (s ExecuteDashboardQueriesRequest) String() string {
  return dara.Prettify(s)
}

func (s ExecuteDashboardQueriesRequest) GoString() string {
  return s.String()
}

func (s *ExecuteDashboardQueriesRequest) GetAutoPin() *bool  {
  return s.AutoPin
}

func (s *ExecuteDashboardQueriesRequest) GetDashboardId() *string  {
  return s.DashboardId
}

func (s *ExecuteDashboardQueriesRequest) GetDashboardVersion() *string  {
  return s.DashboardVersion
}

func (s *ExecuteDashboardQueriesRequest) GetFilterValues() *string  {
  return s.FilterValues
}

func (s *ExecuteDashboardQueriesRequest) GetQueryIds() []*string  {
  return s.QueryIds
}

func (s *ExecuteDashboardQueriesRequest) GetReuseSucceededResults() *bool  {
  return s.ReuseSucceededResults
}

func (s *ExecuteDashboardQueriesRequest) SetAutoPin(v bool) *ExecuteDashboardQueriesRequest {
  s.AutoPin = &v
  return s
}

func (s *ExecuteDashboardQueriesRequest) SetDashboardId(v string) *ExecuteDashboardQueriesRequest {
  s.DashboardId = &v
  return s
}

func (s *ExecuteDashboardQueriesRequest) SetDashboardVersion(v string) *ExecuteDashboardQueriesRequest {
  s.DashboardVersion = &v
  return s
}

func (s *ExecuteDashboardQueriesRequest) SetFilterValues(v string) *ExecuteDashboardQueriesRequest {
  s.FilterValues = &v
  return s
}

func (s *ExecuteDashboardQueriesRequest) SetQueryIds(v []*string) *ExecuteDashboardQueriesRequest {
  s.QueryIds = v
  return s
}

func (s *ExecuteDashboardQueriesRequest) SetReuseSucceededResults(v bool) *ExecuteDashboardQueriesRequest {
  s.ReuseSucceededResults = &v
  return s
}

func (s *ExecuteDashboardQueriesRequest) Validate() error {
  return dara.Validate(s)
}

