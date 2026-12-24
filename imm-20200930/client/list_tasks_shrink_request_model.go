// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTasksShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTimeRangeShrink(v string) *ListTasksShrinkRequest
	GetEndTimeRangeShrink() *string
	SetMaxResults(v int64) *ListTasksShrinkRequest
	GetMaxResults() *int64
	SetNextToken(v string) *ListTasksShrinkRequest
	GetNextToken() *string
	SetOrder(v string) *ListTasksShrinkRequest
	GetOrder() *string
	SetProjectName(v string) *ListTasksShrinkRequest
	GetProjectName() *string
	SetRequestDefinition(v bool) *ListTasksShrinkRequest
	GetRequestDefinition() *bool
	SetSort(v string) *ListTasksShrinkRequest
	GetSort() *string
	SetStartTimeRangeShrink(v string) *ListTasksShrinkRequest
	GetStartTimeRangeShrink() *string
	SetStatus(v string) *ListTasksShrinkRequest
	GetStatus() *string
	SetTagSelector(v string) *ListTasksShrinkRequest
	GetTagSelector() *string
	SetTaskTypesShrink(v string) *ListTasksShrinkRequest
	GetTaskTypesShrink() *string
}

type ListTasksShrinkRequest struct {
	// The time range for the task end time. You can use this parameter to filter tasks that ended within a specific time period.
	EndTimeRangeShrink *string `json:"EndTimeRange,omitempty" xml:"EndTimeRange,omitempty"`
	// The maximum number of tasks to return. Valid values: 1 to 100. Default value: 100.
	//
	// example:
	//
	// 1
	MaxResults *int64 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token.
	//
	// If the total number of files exceeds the specified MaxResults value, this token is used for pagination. The list of file information is returned in lexicographical order starting from the NextToken.
	//
	// > Leave this parameter empty when you call this operation for the first time in a query.
	//
	// example:
	//
	// MTIzNDU2Nzg6aW1tdGVzdDpleGFtcGxlYnVja2V0OmRhdGFzZXQwMDE6b3NzOi8vZXhhbXBsZWJ1Y2tldC9zYW1wbGVvYmplY3QxLmpwZw==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The sort order. Valid values:
	//
	// - asc (default): ascending order
	//
	// - desc: descending order
	//
	// example:
	//
	// asc
	Order *string `json:"Order,omitempty" xml:"Order,omitempty"`
	// The name of the project. For more information about how to obtain the project name, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// test-project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// Specifies whether to return the initial request parameters used to create the task. Default value: false.
	//
	// example:
	//
	// True
	RequestDefinition *bool `json:"RequestDefinition,omitempty" xml:"RequestDefinition,omitempty"`
	// The sorting rules for the returned node information list. Valid values:
	//
	// - TaskId (default): the node ID.
	//
	// - StartTime: the node start time.
	//
	// - EndTime: the node end time.
	//
	// example:
	//
	// TaskId
	Sort *string `json:"Sort,omitempty" xml:"Sort,omitempty"`
	// The time range for the task start time. You can use this parameter to filter tasks that started within a specific time period.
	StartTimeRangeShrink *string `json:"StartTimeRange,omitempty" xml:"StartTimeRange,omitempty"`
	// The running status of the task. Valid values:
	//
	// - Running: The task is running.
	//
	// - Succeeded: The task execution succeeded.
	//
	// - Failed: The task execution failed.
	//
	// example:
	//
	// Succeeded
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The custom task tag. If you specified the Tag parameter when creating a task, you can use this parameter to search for the task.
	//
	// example:
	//
	// test=val1
	TagSelector *string `json:"TagSelector,omitempty" xml:"TagSelector,omitempty"`
	// The list of task types to query.
	TaskTypesShrink *string `json:"TaskTypes,omitempty" xml:"TaskTypes,omitempty"`
}

func (s ListTasksShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTasksShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListTasksShrinkRequest) GetEndTimeRangeShrink() *string {
	return s.EndTimeRangeShrink
}

func (s *ListTasksShrinkRequest) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *ListTasksShrinkRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTasksShrinkRequest) GetOrder() *string {
	return s.Order
}

func (s *ListTasksShrinkRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListTasksShrinkRequest) GetRequestDefinition() *bool {
	return s.RequestDefinition
}

func (s *ListTasksShrinkRequest) GetSort() *string {
	return s.Sort
}

func (s *ListTasksShrinkRequest) GetStartTimeRangeShrink() *string {
	return s.StartTimeRangeShrink
}

func (s *ListTasksShrinkRequest) GetStatus() *string {
	return s.Status
}

func (s *ListTasksShrinkRequest) GetTagSelector() *string {
	return s.TagSelector
}

func (s *ListTasksShrinkRequest) GetTaskTypesShrink() *string {
	return s.TaskTypesShrink
}

func (s *ListTasksShrinkRequest) SetEndTimeRangeShrink(v string) *ListTasksShrinkRequest {
	s.EndTimeRangeShrink = &v
	return s
}

func (s *ListTasksShrinkRequest) SetMaxResults(v int64) *ListTasksShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *ListTasksShrinkRequest) SetNextToken(v string) *ListTasksShrinkRequest {
	s.NextToken = &v
	return s
}

func (s *ListTasksShrinkRequest) SetOrder(v string) *ListTasksShrinkRequest {
	s.Order = &v
	return s
}

func (s *ListTasksShrinkRequest) SetProjectName(v string) *ListTasksShrinkRequest {
	s.ProjectName = &v
	return s
}

func (s *ListTasksShrinkRequest) SetRequestDefinition(v bool) *ListTasksShrinkRequest {
	s.RequestDefinition = &v
	return s
}

func (s *ListTasksShrinkRequest) SetSort(v string) *ListTasksShrinkRequest {
	s.Sort = &v
	return s
}

func (s *ListTasksShrinkRequest) SetStartTimeRangeShrink(v string) *ListTasksShrinkRequest {
	s.StartTimeRangeShrink = &v
	return s
}

func (s *ListTasksShrinkRequest) SetStatus(v string) *ListTasksShrinkRequest {
	s.Status = &v
	return s
}

func (s *ListTasksShrinkRequest) SetTagSelector(v string) *ListTasksShrinkRequest {
	s.TagSelector = &v
	return s
}

func (s *ListTasksShrinkRequest) SetTaskTypesShrink(v string) *ListTasksShrinkRequest {
	s.TaskTypesShrink = &v
	return s
}

func (s *ListTasksShrinkRequest) Validate() error {
	return dara.Validate(s)
}
