// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTasksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTimeRange(v *TimeRange) *ListTasksRequest
	GetEndTimeRange() *TimeRange
	SetMaxResults(v int64) *ListTasksRequest
	GetMaxResults() *int64
	SetNextToken(v string) *ListTasksRequest
	GetNextToken() *string
	SetOrder(v string) *ListTasksRequest
	GetOrder() *string
	SetProjectName(v string) *ListTasksRequest
	GetProjectName() *string
	SetRequestDefinition(v bool) *ListTasksRequest
	GetRequestDefinition() *bool
	SetSort(v string) *ListTasksRequest
	GetSort() *string
	SetStartTimeRange(v *TimeRange) *ListTasksRequest
	GetStartTimeRange() *TimeRange
	SetStatus(v string) *ListTasksRequest
	GetStatus() *string
	SetTagSelector(v string) *ListTasksRequest
	GetTagSelector() *string
	SetTaskTypes(v []*string) *ListTasksRequest
	GetTaskTypes() []*string
}

type ListTasksRequest struct {
	// The time range for the task end time. You can use this parameter to filter tasks that ended within a specific time period.
	EndTimeRange *TimeRange `json:"EndTimeRange,omitempty" xml:"EndTimeRange,omitempty"`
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
	StartTimeRange *TimeRange `json:"StartTimeRange,omitempty" xml:"StartTimeRange,omitempty"`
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
	TaskTypes []*string `json:"TaskTypes,omitempty" xml:"TaskTypes,omitempty" type:"Repeated"`
}

func (s ListTasksRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTasksRequest) GoString() string {
	return s.String()
}

func (s *ListTasksRequest) GetEndTimeRange() *TimeRange {
	return s.EndTimeRange
}

func (s *ListTasksRequest) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *ListTasksRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTasksRequest) GetOrder() *string {
	return s.Order
}

func (s *ListTasksRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListTasksRequest) GetRequestDefinition() *bool {
	return s.RequestDefinition
}

func (s *ListTasksRequest) GetSort() *string {
	return s.Sort
}

func (s *ListTasksRequest) GetStartTimeRange() *TimeRange {
	return s.StartTimeRange
}

func (s *ListTasksRequest) GetStatus() *string {
	return s.Status
}

func (s *ListTasksRequest) GetTagSelector() *string {
	return s.TagSelector
}

func (s *ListTasksRequest) GetTaskTypes() []*string {
	return s.TaskTypes
}

func (s *ListTasksRequest) SetEndTimeRange(v *TimeRange) *ListTasksRequest {
	s.EndTimeRange = v
	return s
}

func (s *ListTasksRequest) SetMaxResults(v int64) *ListTasksRequest {
	s.MaxResults = &v
	return s
}

func (s *ListTasksRequest) SetNextToken(v string) *ListTasksRequest {
	s.NextToken = &v
	return s
}

func (s *ListTasksRequest) SetOrder(v string) *ListTasksRequest {
	s.Order = &v
	return s
}

func (s *ListTasksRequest) SetProjectName(v string) *ListTasksRequest {
	s.ProjectName = &v
	return s
}

func (s *ListTasksRequest) SetRequestDefinition(v bool) *ListTasksRequest {
	s.RequestDefinition = &v
	return s
}

func (s *ListTasksRequest) SetSort(v string) *ListTasksRequest {
	s.Sort = &v
	return s
}

func (s *ListTasksRequest) SetStartTimeRange(v *TimeRange) *ListTasksRequest {
	s.StartTimeRange = v
	return s
}

func (s *ListTasksRequest) SetStatus(v string) *ListTasksRequest {
	s.Status = &v
	return s
}

func (s *ListTasksRequest) SetTagSelector(v string) *ListTasksRequest {
	s.TagSelector = &v
	return s
}

func (s *ListTasksRequest) SetTaskTypes(v []*string) *ListTasksRequest {
	s.TaskTypes = v
	return s
}

func (s *ListTasksRequest) Validate() error {
	if s.EndTimeRange != nil {
		if err := s.EndTimeRange.Validate(); err != nil {
			return err
		}
	}
	if s.StartTimeRange != nil {
		if err := s.StartTimeRange.Validate(); err != nil {
			return err
		}
	}
	return nil
}
