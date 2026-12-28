// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSiteMonitorsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListSiteMonitorsShrinkRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListSiteMonitorsShrinkRequest
	GetNextToken() *string
	SetResourceGroupId(v string) *ListSiteMonitorsShrinkRequest
	GetResourceGroupId() *string
	SetTagsShrink(v string) *ListSiteMonitorsShrinkRequest
	GetTagsShrink() *string
	SetTaskId(v string) *ListSiteMonitorsShrinkRequest
	GetTaskId() *string
	SetTaskLabels(v string) *ListSiteMonitorsShrinkRequest
	GetTaskLabels() *string
	SetTaskState(v int32) *ListSiteMonitorsShrinkRequest
	GetTaskState() *int32
	SetTaskType(v string) *ListSiteMonitorsShrinkRequest
	GetTaskType() *string
}

type ListSiteMonitorsShrinkRequest struct {
	// The maximum number of tasks to return on a single page. If this parameter is omitted or set to 0, the value 10 is used. If the value exceeds 200, the value 200 is used.
	//
	// example:
	//
	// 1
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token. Omit this parameter for the first query. To query subsequent pages, keep the filter conditions and page size unchanged, and pass the nextToken value returned in the previous response as is.
	//
	// example:
	//
	// AQIDBAUGBwgJCgsMDQ4PEA
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-aek2example1234
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The resource tags.
	TagsShrink *string `json:"tags,omitempty" xml:"tags,omitempty"`
	// The ID of the site monitoring task used for filtering. You can use the value from siteMonitors[].taskId in the response. Resource pagination supports only one task ID at a time.
	//
	// example:
	//
	// b6e69c04-8034-4cec-8c57-74dbf437f045
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The JSON object string used to filter tasks by label. The keys of the object are label names, and the values are label values.
	//
	// example:
	//
	// {"workspace":"demo"}
	TaskLabels *string `json:"taskLabels,omitempty" xml:"taskLabels,omitempty"`
	// Filters tasks by running status. A value of 1 indicates that the task is running.
	//
	// example:
	//
	// 1
	TaskState *int32 `json:"taskState,omitempty" xml:"taskState,omitempty"`
	// The type of the probe task used for filtering, such as HTTP, PING, or DNS.
	//
	// example:
	//
	// HTTP
	TaskType *string `json:"taskType,omitempty" xml:"taskType,omitempty"`
}

func (s ListSiteMonitorsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSiteMonitorsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListSiteMonitorsShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSiteMonitorsShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSiteMonitorsShrinkRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListSiteMonitorsShrinkRequest) GetTagsShrink() *string {
	return s.TagsShrink
}

func (s *ListSiteMonitorsShrinkRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *ListSiteMonitorsShrinkRequest) GetTaskLabels() *string {
	return s.TaskLabels
}

func (s *ListSiteMonitorsShrinkRequest) GetTaskState() *int32 {
	return s.TaskState
}

func (s *ListSiteMonitorsShrinkRequest) GetTaskType() *string {
	return s.TaskType
}

func (s *ListSiteMonitorsShrinkRequest) SetMaxResults(v int32) *ListSiteMonitorsShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListSiteMonitorsShrinkRequest) SetNextToken(v string) *ListSiteMonitorsShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListSiteMonitorsShrinkRequest) SetResourceGroupId(v string) *ListSiteMonitorsShrinkRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListSiteMonitorsShrinkRequest) SetTagsShrink(v string) *ListSiteMonitorsShrinkRequest {
	s.TagsShrink = &v
	return s
}

func (s *ListSiteMonitorsShrinkRequest) SetTaskId(v string) *ListSiteMonitorsShrinkRequest {
	s.TaskId = &v
	return s
}

func (s *ListSiteMonitorsShrinkRequest) SetTaskLabels(v string) *ListSiteMonitorsShrinkRequest {
	s.TaskLabels = &v
	return s
}

func (s *ListSiteMonitorsShrinkRequest) SetTaskState(v int32) *ListSiteMonitorsShrinkRequest {
	s.TaskState = &v
	return s
}

func (s *ListSiteMonitorsShrinkRequest) SetTaskType(v string) *ListSiteMonitorsShrinkRequest {
	s.TaskType = &v
	return s
}

func (s *ListSiteMonitorsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
