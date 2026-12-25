// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWebLockFileChangeStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeWebLockFileChangeStatisticsRequest
	GetCurrentPage() *int32
	SetPageSize(v int32) *DescribeWebLockFileChangeStatisticsRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeWebLockFileChangeStatisticsRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeWebLockFileChangeStatisticsRequest struct {
	// The page number of the current page for a paging query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies the maximum number of entries to return per page for a paging query. Default value: 20. If this parameter is left empty, 20 entries are returned.
	//
	// example:
	//
	// 20
	PageSize                   *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeWebLockFileChangeStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeWebLockFileChangeStatisticsRequest) GoString() string {
	return s.String()
}

func (s *DescribeWebLockFileChangeStatisticsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeWebLockFileChangeStatisticsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeWebLockFileChangeStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeWebLockFileChangeStatisticsRequest) SetCurrentPage(v int32) *DescribeWebLockFileChangeStatisticsRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeWebLockFileChangeStatisticsRequest) SetPageSize(v int32) *DescribeWebLockFileChangeStatisticsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeWebLockFileChangeStatisticsRequest) SetResourceDirectoryAccountId(v int64) *DescribeWebLockFileChangeStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeWebLockFileChangeStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
