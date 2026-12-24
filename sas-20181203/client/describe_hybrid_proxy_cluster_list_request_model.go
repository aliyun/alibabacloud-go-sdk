// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeHybridProxyClusterListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterName(v string) *DescribeHybridProxyClusterListRequest
	GetClusterName() *string
	SetCurrentPage(v int32) *DescribeHybridProxyClusterListRequest
	GetCurrentPage() *int32
	SetPageSize(v int32) *DescribeHybridProxyClusterListRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeHybridProxyClusterListRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeHybridProxyClusterListRequest struct {
	// The name of the proxy cluster.
	//
	// example:
	//
	// test
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The page number of the current page during paging in a paged query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The maximum number of entries per page during paging in a paged query.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts of the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeHybridProxyClusterListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeHybridProxyClusterListRequest) GoString() string {
	return s.String()
}

func (s *DescribeHybridProxyClusterListRequest) GetClusterName() *string {
	return s.ClusterName
}

func (s *DescribeHybridProxyClusterListRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeHybridProxyClusterListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeHybridProxyClusterListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeHybridProxyClusterListRequest) SetClusterName(v string) *DescribeHybridProxyClusterListRequest {
	s.ClusterName = &v
	return s
}

func (s *DescribeHybridProxyClusterListRequest) SetCurrentPage(v int32) *DescribeHybridProxyClusterListRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeHybridProxyClusterListRequest) SetPageSize(v int32) *DescribeHybridProxyClusterListRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeHybridProxyClusterListRequest) SetResourceDirectoryAccountId(v int64) *DescribeHybridProxyClusterListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeHybridProxyClusterListRequest) Validate() error {
	return dara.Validate(s)
}
