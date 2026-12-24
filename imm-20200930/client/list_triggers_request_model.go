// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTriggersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListTriggersRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListTriggersRequest
	GetNextToken() *string
	SetOrder(v string) *ListTriggersRequest
	GetOrder() *string
	SetProjectName(v string) *ListTriggersRequest
	GetProjectName() *string
	SetSort(v string) *ListTriggersRequest
	GetSort() *string
	SetState(v string) *ListTriggersRequest
	GetState() *string
	SetTagSelector(v string) *ListTriggersRequest
	GetTagSelector() *string
}

type ListTriggersRequest struct {
	// The maximum number of files to return. Valid values: 0 to 100.
	//
	// If this parameter is not specified or is set to 0, the default value is 100.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token.
	//
	// If the total number of files exceeds the value of MaxResults, this token is used for pagination. The list of file information is returned in lexicographical order starting from NextToken.
	//
	// Leave this parameter empty when you call this operation for the first time.
	//
	// example:
	//
	// MTIzNDU2Nzg6aW1tdGVzdDpleGFtcGxlYnVja2V0OmRhdGFzZXQwMDE6b3NzOi8vZXhhbXBsZWJ1Y2tldC9zYW1wbGVvYmplY3QxLmpwZw==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The sort order. Default value: DESC. Valid values:
	//
	// - ASC: Ascending order.
	//
	// - DESC: Descending order.
	//
	// example:
	//
	// ASC
	Order *string `json:"Order,omitempty" xml:"Order,omitempty"`
	// The name of the project. For information about how to obtain the project name, see [Create a project](https://help.aliyun.com/document_detail/478153.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// test-project
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// The sort field. Valid values:
	//
	// - CreateTime: Sorts by task creation time.
	//
	// - UpdateTime: Sorts by task update time.
	//
	// example:
	//
	// 2020-11-11T06:51:17.5Z
	Sort *string `json:"Sort,omitempty" xml:"Sort,omitempty"`
	// The task status. Valid values:
	//
	// - Ready: The task is ready. Newly created tasks are in the Ready state.
	//
	// - Running: The task is running. This is the normal state of a running task.
	//
	// - Failed: The task failed. An error occurred during task execution and the task cannot be automatically recovered.
	//
	// - Suspended: The task is suspended.
	//
	// - Succeeded: The task is completed.
	//
	// example:
	//
	// Succeeded
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// The custom task tags. If you specified the Tags parameter when creating a task, you can use this parameter to search for the task.
	//
	// example:
	//
	// test=val1
	TagSelector *string `json:"TagSelector,omitempty" xml:"TagSelector,omitempty"`
}

func (s ListTriggersRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTriggersRequest) GoString() string {
	return s.String()
}

func (s *ListTriggersRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTriggersRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTriggersRequest) GetOrder() *string {
	return s.Order
}

func (s *ListTriggersRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListTriggersRequest) GetSort() *string {
	return s.Sort
}

func (s *ListTriggersRequest) GetState() *string {
	return s.State
}

func (s *ListTriggersRequest) GetTagSelector() *string {
	return s.TagSelector
}

func (s *ListTriggersRequest) SetMaxResults(v int32) *ListTriggersRequest {
	s.MaxResults = &v
	return s
}

func (s *ListTriggersRequest) SetNextToken(v string) *ListTriggersRequest {
	s.NextToken = &v
	return s
}

func (s *ListTriggersRequest) SetOrder(v string) *ListTriggersRequest {
	s.Order = &v
	return s
}

func (s *ListTriggersRequest) SetProjectName(v string) *ListTriggersRequest {
	s.ProjectName = &v
	return s
}

func (s *ListTriggersRequest) SetSort(v string) *ListTriggersRequest {
	s.Sort = &v
	return s
}

func (s *ListTriggersRequest) SetState(v string) *ListTriggersRequest {
	s.State = &v
	return s
}

func (s *ListTriggersRequest) SetTagSelector(v string) *ListTriggersRequest {
	s.TagSelector = &v
	return s
}

func (s *ListTriggersRequest) Validate() error {
	return dara.Validate(s)
}
