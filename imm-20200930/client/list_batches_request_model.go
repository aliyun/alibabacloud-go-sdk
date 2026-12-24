// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListBatchesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListBatchesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListBatchesRequest
	GetNextToken() *string
	SetOrder(v string) *ListBatchesRequest
	GetOrder() *string
	SetProjectName(v string) *ListBatchesRequest
	GetProjectName() *string
	SetSort(v string) *ListBatchesRequest
	GetSort() *string
	SetState(v string) *ListBatchesRequest
	GetState() *string
	SetTagSelector(v string) *ListBatchesRequest
	GetTagSelector() *string
}

type ListBatchesRequest struct {
	// The maximum number of files to return. Valid values: 0 to 100.
	//
	// If you do not specify this parameter or set it to 0, the default value is 100.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token.
	//
	// If the total number of files exceeds the value of MaxResults, this token is used for pagination. The list of file information is returned in lexicographical order starting from the NextToken value.
	//
	// Leave this parameter empty when you call this operation for the first time.
	//
	// example:
	//
	// MTIzNDU2Nzg6aW1tdGVzdDpleGFtcGxlYnVja2V0OmRhdGFzZXQwMDE6b3NzOi8vZXhhbXBsZWJ1Y2tldC9zYW1wbGVvYmplY3QxLmpwZw==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The sorting order. Valid values:
	//
	// - ASC: Ascending order. Default value.
	//
	// - DES: Descending order.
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
	// The field used for sorting. Valid values:
	//
	// - CreateTime: Sorts by task creation time.
	//
	// - UpdateTime: Sorts by task update time.
	//
	// example:
	//
	// 2020-11-11T06:51:17.5Z
	Sort *string `json:"Sort,omitempty" xml:"Sort,omitempty"`
	// The status of the batch task. Valid values:
	//
	// - Ready: The task is ready. A newly created task is in the Ready state.
	//
	// - Running: The task is running. This is the normal state of an executing task.
	//
	// - Failed: The task failed. An error occurred during task execution and the task cannot be automatically recovered.
	//
	// - Suspended: The task is suspended.
	//
	// - Succeeded: The task is completed.
	//
	// example:
	//
	// Succeed
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// The custom task tags. If the Tags parameter is specified when a task is created, you can use this parameter to search for tasks.
	//
	// example:
	//
	// test=val1
	TagSelector *string `json:"TagSelector,omitempty" xml:"TagSelector,omitempty"`
}

func (s ListBatchesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListBatchesRequest) GoString() string {
	return s.String()
}

func (s *ListBatchesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListBatchesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListBatchesRequest) GetOrder() *string {
	return s.Order
}

func (s *ListBatchesRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListBatchesRequest) GetSort() *string {
	return s.Sort
}

func (s *ListBatchesRequest) GetState() *string {
	return s.State
}

func (s *ListBatchesRequest) GetTagSelector() *string {
	return s.TagSelector
}

func (s *ListBatchesRequest) SetMaxResults(v int32) *ListBatchesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListBatchesRequest) SetNextToken(v string) *ListBatchesRequest {
	s.NextToken = &v
	return s
}

func (s *ListBatchesRequest) SetOrder(v string) *ListBatchesRequest {
	s.Order = &v
	return s
}

func (s *ListBatchesRequest) SetProjectName(v string) *ListBatchesRequest {
	s.ProjectName = &v
	return s
}

func (s *ListBatchesRequest) SetSort(v string) *ListBatchesRequest {
	s.Sort = &v
	return s
}

func (s *ListBatchesRequest) SetState(v string) *ListBatchesRequest {
	s.State = &v
	return s
}

func (s *ListBatchesRequest) SetTagSelector(v string) *ListBatchesRequest {
	s.TagSelector = &v
	return s
}

func (s *ListBatchesRequest) Validate() error {
	return dara.Validate(s)
}
