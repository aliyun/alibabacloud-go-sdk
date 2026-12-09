// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOperationProcessDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListOperationProcessDetailRequest
	GetCurrentPage() *int32
	SetEndTime(v int64) *ListOperationProcessDetailRequest
	GetEndTime() *int64
	SetLang(v string) *ListOperationProcessDetailRequest
	GetLang() *string
	SetPageSize(v int32) *ListOperationProcessDetailRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListOperationProcessDetailRequest
	GetResourceDirectoryAccountId() *int64
	SetStartTime(v int64) *ListOperationProcessDetailRequest
	GetStartTime() *int64
	SetStatusCodes(v []*int32) *ListOperationProcessDetailRequest
	GetStatusCodes() []*int32
	SetTaskIds(v []*string) *ListOperationProcessDetailRequest
	GetTaskIds() []*string
}

type ListOperationProcessDetailRequest struct {
	// The current page number for paging in a paged query. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The end time of the query based on the task completion time. Unit: milliseconds.
	//
	// example:
	//
	// 1731555850000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the Resource Directory member account (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The start time of the query based on the task creation time. Unit: milliseconds.
	//
	// example:
	//
	// 1731469330000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The list of status codes for the operation subtasks.
	StatusCodes []*int32 `json:"StatusCodes,omitempty" xml:"StatusCodes,omitempty" type:"Repeated"`
	// The list of operation task IDs. You can obtain valid values by calling ListOperationProcess. This parameter is required. If it is not provided, the API returns a 400 CspmParamIllegal error.
	TaskIds []*string `json:"TaskIds,omitempty" xml:"TaskIds,omitempty" type:"Repeated"`
}

func (s ListOperationProcessDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s ListOperationProcessDetailRequest) GoString() string {
	return s.String()
}

func (s *ListOperationProcessDetailRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListOperationProcessDetailRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListOperationProcessDetailRequest) GetLang() *string {
	return s.Lang
}

func (s *ListOperationProcessDetailRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListOperationProcessDetailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListOperationProcessDetailRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListOperationProcessDetailRequest) GetStatusCodes() []*int32 {
	return s.StatusCodes
}

func (s *ListOperationProcessDetailRequest) GetTaskIds() []*string {
	return s.TaskIds
}

func (s *ListOperationProcessDetailRequest) SetCurrentPage(v int32) *ListOperationProcessDetailRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListOperationProcessDetailRequest) SetEndTime(v int64) *ListOperationProcessDetailRequest {
	s.EndTime = &v
	return s
}

func (s *ListOperationProcessDetailRequest) SetLang(v string) *ListOperationProcessDetailRequest {
	s.Lang = &v
	return s
}

func (s *ListOperationProcessDetailRequest) SetPageSize(v int32) *ListOperationProcessDetailRequest {
	s.PageSize = &v
	return s
}

func (s *ListOperationProcessDetailRequest) SetResourceDirectoryAccountId(v int64) *ListOperationProcessDetailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListOperationProcessDetailRequest) SetStartTime(v int64) *ListOperationProcessDetailRequest {
	s.StartTime = &v
	return s
}

func (s *ListOperationProcessDetailRequest) SetStatusCodes(v []*int32) *ListOperationProcessDetailRequest {
	s.StatusCodes = v
	return s
}

func (s *ListOperationProcessDetailRequest) SetTaskIds(v []*string) *ListOperationProcessDetailRequest {
	s.TaskIds = v
	return s
}

func (s *ListOperationProcessDetailRequest) Validate() error {
	return dara.Validate(s)
}
