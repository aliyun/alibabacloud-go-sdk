// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeTasksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *DescribeTasksRequest
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeTasksRequest
	GetNextToken() *string
	SetTaskStatus(v string) *DescribeTasksRequest
	GetTaskStatus() *string
	SetTaskType(v string) *DescribeTasksRequest
	GetTaskType() *string
}

type DescribeTasksRequest struct {
	// The maximum number of entries to return. Valid values: 10 to 500. Default value: If this parameter is not specified or is set to a value less than 10, the default value is 10. If the value is greater than 500, the default value is 500.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token. Set this parameter to the value of NextToken that is returned from the previous API call. For more information about how to view the returned data, see the operation description above.
	//
	// example:
	//
	// cae**********699
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The task status.
	//
	// example:
	//
	// RUNNING
	TaskStatus *string `json:"TaskStatus,omitempty" xml:"TaskStatus,omitempty"`
	// The task type. You can specify multiple task types separated by commas (,).
	//
	// example:
	//
	// UPDATE_RESOURCES
	TaskType *string `json:"TaskType,omitempty" xml:"TaskType,omitempty"`
}

func (s DescribeTasksRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeTasksRequest) GoString() string {
	return s.String()
}

func (s *DescribeTasksRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeTasksRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeTasksRequest) GetTaskStatus() *string {
	return s.TaskStatus
}

func (s *DescribeTasksRequest) GetTaskType() *string {
	return s.TaskType
}

func (s *DescribeTasksRequest) SetMaxResults(v int32) *DescribeTasksRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeTasksRequest) SetNextToken(v string) *DescribeTasksRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeTasksRequest) SetTaskStatus(v string) *DescribeTasksRequest {
	s.TaskStatus = &v
	return s
}

func (s *DescribeTasksRequest) SetTaskType(v string) *DescribeTasksRequest {
	s.TaskType = &v
	return s
}

func (s *DescribeTasksRequest) Validate() error {
	return dara.Validate(s)
}
