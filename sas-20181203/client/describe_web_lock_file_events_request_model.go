// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWebLockFileEventsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeWebLockFileEventsRequest
	GetCurrentPage() *int32
	SetDealed(v string) *DescribeWebLockFileEventsRequest
	GetDealed() *string
	SetPageSize(v int32) *DescribeWebLockFileEventsRequest
	GetPageSize() *int32
	SetProcessName(v string) *DescribeWebLockFileEventsRequest
	GetProcessName() *string
	SetRemark(v string) *DescribeWebLockFileEventsRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *DescribeWebLockFileEventsRequest
	GetResourceDirectoryAccountId() *int64
	SetTsBegin(v int64) *DescribeWebLockFileEventsRequest
	GetTsBegin() *int64
	SetTsEnd(v int64) *DescribeWebLockFileEventsRequest
	GetTsEnd() *int64
}

type DescribeWebLockFileEventsRequest struct {
	// The page number of the returned results. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies whether the web tamper-proofing events to query are handled. Valid values:
	//
	// - **n**: unhandled
	//
	// - **y**: handled
	//
	// example:
	//
	// n
	Dealed *string `json:"Dealed,omitempty" xml:"Dealed,omitempty"`
	// The number of tamper-proofing events to return per page in a paged query. Default value: **10**, which indicates that 10 check results are displayed per page during paging.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The process name.
	//
	// example:
	//
	// sys_create
	ProcessName *string `json:"ProcessName,omitempty" xml:"ProcessName,omitempty"`
	// The asset name.
	//
	// > Call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to query the asset name.
	//
	// example:
	//
	// test-ecs
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The ID of the member accounts in the resource directory folder (Alibaba Cloud account).
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The start timestamp of the query.
	//
	// example:
	//
	// 1660649981419
	TsBegin *int64 `json:"TsBegin,omitempty" xml:"TsBegin,omitempty"`
	// The end timestamp of the query.
	//
	// example:
	//
	// 1660649981419
	TsEnd *int64 `json:"TsEnd,omitempty" xml:"TsEnd,omitempty"`
}

func (s DescribeWebLockFileEventsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeWebLockFileEventsRequest) GoString() string {
	return s.String()
}

func (s *DescribeWebLockFileEventsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeWebLockFileEventsRequest) GetDealed() *string {
	return s.Dealed
}

func (s *DescribeWebLockFileEventsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeWebLockFileEventsRequest) GetProcessName() *string {
	return s.ProcessName
}

func (s *DescribeWebLockFileEventsRequest) GetRemark() *string {
	return s.Remark
}

func (s *DescribeWebLockFileEventsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeWebLockFileEventsRequest) GetTsBegin() *int64 {
	return s.TsBegin
}

func (s *DescribeWebLockFileEventsRequest) GetTsEnd() *int64 {
	return s.TsEnd
}

func (s *DescribeWebLockFileEventsRequest) SetCurrentPage(v int32) *DescribeWebLockFileEventsRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeWebLockFileEventsRequest) SetDealed(v string) *DescribeWebLockFileEventsRequest {
	s.Dealed = &v
	return s
}

func (s *DescribeWebLockFileEventsRequest) SetPageSize(v int32) *DescribeWebLockFileEventsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeWebLockFileEventsRequest) SetProcessName(v string) *DescribeWebLockFileEventsRequest {
	s.ProcessName = &v
	return s
}

func (s *DescribeWebLockFileEventsRequest) SetRemark(v string) *DescribeWebLockFileEventsRequest {
	s.Remark = &v
	return s
}

func (s *DescribeWebLockFileEventsRequest) SetResourceDirectoryAccountId(v int64) *DescribeWebLockFileEventsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeWebLockFileEventsRequest) SetTsBegin(v int64) *DescribeWebLockFileEventsRequest {
	s.TsBegin = &v
	return s
}

func (s *DescribeWebLockFileEventsRequest) SetTsEnd(v int64) *DescribeWebLockFileEventsRequest {
	s.TsEnd = &v
	return s
}

func (s *DescribeWebLockFileEventsRequest) Validate() error {
	return dara.Validate(s)
}
