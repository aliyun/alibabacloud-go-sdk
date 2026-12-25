// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeTasksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *DescribeTasksRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeTasksRequest
	GetPageSize() *int32
	SetSecurityToken(v string) *DescribeTasksRequest
	GetSecurityToken() *string
	SetTargetId(v string) *DescribeTasksRequest
	GetTargetId() *string
	SetTaskId(v string) *DescribeTasksRequest
	GetTaskId() *string
}

type DescribeTasksRequest struct {
	// The page number of the task list.
	//
	// - Minimum value: 1.
	//
	// - Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The paging Settings for the number of entries per page in a paged query.
	//
	// - Maximum value: 50.
	//
	// - Default value: 10.
	//
	// example:
	//
	// 10
	PageSize      *int32  `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The ID of the object to which the task belongs. The value can be a gateway ID or an express synchronization group ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// sync-0001xv757xl9sn548***
	TargetId *string `json:"TargetId,omitempty" xml:"TargetId,omitempty"`
	// The task ID. If this parameter is left empty, all tasks are listed.
	//
	// example:
	//
	// t-0001xv7je357xl9n***
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s DescribeTasksRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeTasksRequest) GoString() string {
	return s.String()
}

func (s *DescribeTasksRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeTasksRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeTasksRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeTasksRequest) GetTargetId() *string {
	return s.TargetId
}

func (s *DescribeTasksRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeTasksRequest) SetPageNumber(v int32) *DescribeTasksRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeTasksRequest) SetPageSize(v int32) *DescribeTasksRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeTasksRequest) SetSecurityToken(v string) *DescribeTasksRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeTasksRequest) SetTargetId(v string) *DescribeTasksRequest {
	s.TargetId = &v
	return s
}

func (s *DescribeTasksRequest) SetTaskId(v string) *DescribeTasksRequest {
	s.TaskId = &v
	return s
}

func (s *DescribeTasksRequest) Validate() error {
	return dara.Validate(s)
}
