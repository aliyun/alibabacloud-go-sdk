// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSiteMonitorsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListSiteMonitorsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListSiteMonitorsResponseBody
	GetNextToken() *string
	SetPageNumber(v string) *ListSiteMonitorsResponseBody
	GetPageNumber() *string
	SetRequestId(v string) *ListSiteMonitorsResponseBody
	GetRequestId() *string
	SetSiteMonitors(v []*ListSiteMonitorsResponseBodySiteMonitors) *ListSiteMonitorsResponseBody
	GetSiteMonitors() []*ListSiteMonitorsResponseBodySiteMonitors
	SetTotalCount(v int32) *ListSiteMonitorsResponseBody
	GetTotalCount() *int32
}

type ListSiteMonitorsResponseBody struct {
	// The maximum number of entries returned on a single page for this query.
	//
	// example:
	//
	// 1
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token used to query the next page. Pass this value as is to the nextToken parameter in the next request.
	//
	// example:
	//
	// AQIDBAUGBwgJCgsMDQ4PEA
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The page number in the paginated results, returned as a string. When filtering by resource group or resource tag, 1 is returned. To continue querying, use nextToken.
	//
	// example:
	//
	// 1
	PageNumber *string `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The unique identifier of the request, which can be used to query call records and troubleshoot issues.
	//
	// example:
	//
	// F2691B24-5D17-4F88-9D37-7BA39E621F54
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The list of site monitoring tasks returned by this query.
	SiteMonitors []*ListSiteMonitorsResponseBodySiteMonitors `json:"siteMonitors,omitempty" xml:"siteMonitors,omitempty" type:"Repeated"`
	// The total number of tasks that meet the query conditions.
	//
	// example:
	//
	// 2
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListSiteMonitorsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSiteMonitorsResponseBody) GoString() string {
	return s.String()
}

func (s *ListSiteMonitorsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSiteMonitorsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSiteMonitorsResponseBody) GetPageNumber() *string {
	return s.PageNumber
}

func (s *ListSiteMonitorsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSiteMonitorsResponseBody) GetSiteMonitors() []*ListSiteMonitorsResponseBodySiteMonitors {
	return s.SiteMonitors
}

func (s *ListSiteMonitorsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListSiteMonitorsResponseBody) SetMaxResults(v int32) *ListSiteMonitorsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListSiteMonitorsResponseBody) SetNextToken(v string) *ListSiteMonitorsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListSiteMonitorsResponseBody) SetPageNumber(v string) *ListSiteMonitorsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListSiteMonitorsResponseBody) SetRequestId(v string) *ListSiteMonitorsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSiteMonitorsResponseBody) SetSiteMonitors(v []*ListSiteMonitorsResponseBodySiteMonitors) *ListSiteMonitorsResponseBody {
	s.SiteMonitors = v
	return s
}

func (s *ListSiteMonitorsResponseBody) SetTotalCount(v int32) *ListSiteMonitorsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListSiteMonitorsResponseBody) Validate() error {
	if s.SiteMonitors != nil {
		for _, item := range s.SiteMonitors {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSiteMonitorsResponseBodySiteMonitors struct {
	// The address of the monitored object for the node. The address format varies depending on the probe task type.
	//
	// example:
	//
	// https://example.com/health
	Address *string `json:"address,omitempty" xml:"address,omitempty"`
	// The type of the detection point group that executes the probe. A value of PC indicates a PC detection point group.
	//
	// example:
	//
	// PC
	AgentGroup *string `json:"agentGroup,omitempty" xml:"agentGroup,omitempty"`
	// The time when the site monitoring task was created, returned as a datetime string.
	//
	// example:
	//
	// 2026-11-15 09:30:00
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The interval for scheduled probing. The interval is measured in minutes for minute-level tasks and in milliseconds for millisecond-level tasks. A value of 0 indicates a one-time probe.
	//
	// example:
	//
	// 1
	Interval *int32 `json:"interval,omitempty" xml:"interval,omitempty"`
	// The probe task configuration, returned as a JSON string. The configuration content varies depending on the task type. For example, HTTP probes can include the request method and timeout period.
	//
	// example:
	//
	// {"diagnosis_ping":false,"http_method":"get","ip_network":"v4","diagnosis_mtr":false,"assertions":[{"type":"response_time","operator":"lessThan","target":5000}],"time_out":60000}
	Option *string `json:"option,omitempty" xml:"option,omitempty"`
	// The region of the resource.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-aek2example1234
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The resource tags.
	Tags []*ListSiteMonitorsResponseBodySiteMonitorsTags `json:"tags,omitempty" xml:"tags,omitempty" type:"Repeated"`
	// The ID of the site monitoring task, which can be used as a filter value for the taskId request parameter.
	//
	// example:
	//
	// b6e69c04-8034-4cec-8c57-74dbf437f045
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The name of the site monitoring task.
	//
	// example:
	//
	// health-check
	TaskName *string `json:"taskName,omitempty" xml:"taskName,omitempty"`
	// The running status of the site monitoring task. A value of 1 indicates that the task is running.
	//
	// example:
	//
	// 1
	TaskState *int32 `json:"taskState,omitempty" xml:"taskState,omitempty"`
	// The probe type of the site monitoring task, such as HTTP, PING, or DNS.
	//
	// example:
	//
	// HTTP
	TaskType *string `json:"taskType,omitempty" xml:"taskType,omitempty"`
	// The time when the site monitoring task record was updated, returned as a datetime string.
	//
	// example:
	//
	// 2026-11-16 10:45:00
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
}

func (s ListSiteMonitorsResponseBodySiteMonitors) String() string {
	return dara.Prettify(s)
}

func (s ListSiteMonitorsResponseBodySiteMonitors) GoString() string {
	return s.String()
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) GetAddress() *string {
	return s.Address
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) GetAgentGroup() *string {
	return s.AgentGroup
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) GetInterval() *int32 {
	return s.Interval
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) GetOption() *string {
	return s.Option
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) GetRegionId() *string {
	return s.RegionId
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) GetTags() []*ListSiteMonitorsResponseBodySiteMonitorsTags {
	return s.Tags
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) GetTaskId() *string {
	return s.TaskId
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) GetTaskName() *string {
	return s.TaskName
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) GetTaskState() *int32 {
	return s.TaskState
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) GetTaskType() *string {
	return s.TaskType
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) SetAddress(v string) *ListSiteMonitorsResponseBodySiteMonitors {
	s.Address = &v
	return s
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) SetAgentGroup(v string) *ListSiteMonitorsResponseBodySiteMonitors {
	s.AgentGroup = &v
	return s
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) SetCreateTime(v string) *ListSiteMonitorsResponseBodySiteMonitors {
	s.CreateTime = &v
	return s
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) SetInterval(v int32) *ListSiteMonitorsResponseBodySiteMonitors {
	s.Interval = &v
	return s
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) SetOption(v string) *ListSiteMonitorsResponseBodySiteMonitors {
	s.Option = &v
	return s
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) SetRegionId(v string) *ListSiteMonitorsResponseBodySiteMonitors {
	s.RegionId = &v
	return s
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) SetResourceGroupId(v string) *ListSiteMonitorsResponseBodySiteMonitors {
	s.ResourceGroupId = &v
	return s
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) SetTags(v []*ListSiteMonitorsResponseBodySiteMonitorsTags) *ListSiteMonitorsResponseBodySiteMonitors {
	s.Tags = v
	return s
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) SetTaskId(v string) *ListSiteMonitorsResponseBodySiteMonitors {
	s.TaskId = &v
	return s
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) SetTaskName(v string) *ListSiteMonitorsResponseBodySiteMonitors {
	s.TaskName = &v
	return s
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) SetTaskState(v int32) *ListSiteMonitorsResponseBodySiteMonitors {
	s.TaskState = &v
	return s
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) SetTaskType(v string) *ListSiteMonitorsResponseBodySiteMonitors {
	s.TaskType = &v
	return s
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) SetUpdateTime(v string) *ListSiteMonitorsResponseBodySiteMonitors {
	s.UpdateTime = &v
	return s
}

func (s *ListSiteMonitorsResponseBodySiteMonitors) Validate() error {
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSiteMonitorsResponseBodySiteMonitorsTags struct {
	// The key of the resource tag.
	//
	// example:
	//
	// team
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The value of the resource tag, paired with the key of the same tag.
	//
	// example:
	//
	// a
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s ListSiteMonitorsResponseBodySiteMonitorsTags) String() string {
	return dara.Prettify(s)
}

func (s ListSiteMonitorsResponseBodySiteMonitorsTags) GoString() string {
	return s.String()
}

func (s *ListSiteMonitorsResponseBodySiteMonitorsTags) GetKey() *string {
	return s.Key
}

func (s *ListSiteMonitorsResponseBodySiteMonitorsTags) GetValue() *string {
	return s.Value
}

func (s *ListSiteMonitorsResponseBodySiteMonitorsTags) SetKey(v string) *ListSiteMonitorsResponseBodySiteMonitorsTags {
	s.Key = &v
	return s
}

func (s *ListSiteMonitorsResponseBodySiteMonitorsTags) SetValue(v string) *ListSiteMonitorsResponseBodySiteMonitorsTags {
	s.Value = &v
	return s
}

func (s *ListSiteMonitorsResponseBodySiteMonitorsTags) Validate() error {
	return dara.Validate(s)
}
