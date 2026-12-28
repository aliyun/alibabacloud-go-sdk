// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSiteMonitorsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListSiteMonitorsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListSiteMonitorsRequest
	GetNextToken() *string
	SetResourceGroupId(v string) *ListSiteMonitorsRequest
	GetResourceGroupId() *string
	SetTags(v []*ListSiteMonitorsRequestTags) *ListSiteMonitorsRequest
	GetTags() []*ListSiteMonitorsRequestTags
	SetTaskId(v string) *ListSiteMonitorsRequest
	GetTaskId() *string
	SetTaskLabels(v string) *ListSiteMonitorsRequest
	GetTaskLabels() *string
	SetTaskState(v int32) *ListSiteMonitorsRequest
	GetTaskState() *int32
	SetTaskType(v string) *ListSiteMonitorsRequest
	GetTaskType() *string
}

type ListSiteMonitorsRequest struct {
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
	Tags []*ListSiteMonitorsRequestTags `json:"tags,omitempty" xml:"tags,omitempty" type:"Repeated"`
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

func (s ListSiteMonitorsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSiteMonitorsRequest) GoString() string {
	return s.String()
}

func (s *ListSiteMonitorsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSiteMonitorsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSiteMonitorsRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListSiteMonitorsRequest) GetTags() []*ListSiteMonitorsRequestTags {
	return s.Tags
}

func (s *ListSiteMonitorsRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *ListSiteMonitorsRequest) GetTaskLabels() *string {
	return s.TaskLabels
}

func (s *ListSiteMonitorsRequest) GetTaskState() *int32 {
	return s.TaskState
}

func (s *ListSiteMonitorsRequest) GetTaskType() *string {
	return s.TaskType
}

func (s *ListSiteMonitorsRequest) SetMaxResults(v int32) *ListSiteMonitorsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListSiteMonitorsRequest) SetNextToken(v string) *ListSiteMonitorsRequest {
	s.NextToken = &v
	return s
}

func (s *ListSiteMonitorsRequest) SetResourceGroupId(v string) *ListSiteMonitorsRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListSiteMonitorsRequest) SetTags(v []*ListSiteMonitorsRequestTags) *ListSiteMonitorsRequest {
	s.Tags = v
	return s
}

func (s *ListSiteMonitorsRequest) SetTaskId(v string) *ListSiteMonitorsRequest {
	s.TaskId = &v
	return s
}

func (s *ListSiteMonitorsRequest) SetTaskLabels(v string) *ListSiteMonitorsRequest {
	s.TaskLabels = &v
	return s
}

func (s *ListSiteMonitorsRequest) SetTaskState(v int32) *ListSiteMonitorsRequest {
	s.TaskState = &v
	return s
}

func (s *ListSiteMonitorsRequest) SetTaskType(v string) *ListSiteMonitorsRequest {
	s.TaskType = &v
	return s
}

func (s *ListSiteMonitorsRequest) Validate() error {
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

type ListSiteMonitorsRequestTags struct {
	// The key of the resource tag used for filtering.
	//
	// example:
	//
	// team
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The value of the resource tag used for filtering, paired with the key of the same tag.
	//
	// example:
	//
	// a
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s ListSiteMonitorsRequestTags) String() string {
	return dara.Prettify(s)
}

func (s ListSiteMonitorsRequestTags) GoString() string {
	return s.String()
}

func (s *ListSiteMonitorsRequestTags) GetKey() *string {
	return s.Key
}

func (s *ListSiteMonitorsRequestTags) GetValue() *string {
	return s.Value
}

func (s *ListSiteMonitorsRequestTags) SetKey(v string) *ListSiteMonitorsRequestTags {
	s.Key = &v
	return s
}

func (s *ListSiteMonitorsRequestTags) SetValue(v string) *ListSiteMonitorsRequestTags {
	s.Value = &v
	return s
}

func (s *ListSiteMonitorsRequestTags) Validate() error {
	return dara.Validate(s)
}
