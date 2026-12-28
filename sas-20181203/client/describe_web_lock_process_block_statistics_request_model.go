// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWebLockProcessBlockStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeWebLockProcessBlockStatisticsRequest
	GetCurrentPage() *int32
	SetPageSize(v int32) *DescribeWebLockProcessBlockStatisticsRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeWebLockProcessBlockStatisticsRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeWebLockProcessBlockStatisticsRequest struct {
	// Specifies the page number of the returned results. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies the maximum number of entries to return on each page for a paged query. Default value: 20. If this parameter is left empty, 20 entries are returned by default. Do not leave this parameter empty.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member account in the resource directory (Alibaba Cloud account). You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeWebLockProcessBlockStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeWebLockProcessBlockStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeWebLockProcessBlockStatisticsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeWebLockProcessBlockStatisticsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeWebLockProcessBlockStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeWebLockProcessBlockStatisticsRequest) SetCurrentPage(v int32) *DescribeWebLockProcessBlockStatisticsRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeWebLockProcessBlockStatisticsRequest) SetPageSize(v int32) *DescribeWebLockProcessBlockStatisticsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeWebLockProcessBlockStatisticsRequest) SetResourceDirectoryAccountId(v int64) *DescribeWebLockProcessBlockStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeWebLockProcessBlockStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
