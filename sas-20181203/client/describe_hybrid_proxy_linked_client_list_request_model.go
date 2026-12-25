// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeHybridProxyLinkedClientListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterName(v string) *DescribeHybridProxyLinkedClientListRequest
	GetClusterName() *string
	SetCurrentPage(v int32) *DescribeHybridProxyLinkedClientListRequest
	GetCurrentPage() *int32
	SetPageSize(v int32) *DescribeHybridProxyLinkedClientListRequest
	GetPageSize() *int32
	SetProxyUuid(v string) *DescribeHybridProxyLinkedClientListRequest
	GetProxyUuid() *string
	SetRemark(v string) *DescribeHybridProxyLinkedClientListRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *DescribeHybridProxyLinkedClientListRequest
	GetResourceDirectoryAccountId() *int64
	SetUuid(v string) *DescribeHybridProxyLinkedClientListRequest
	GetUuid() *string
}

type DescribeHybridProxyLinkedClientListRequest struct {
	// The name of the proxy cluster. You can view the name in the Security Center console.
	//
	// > **ProxyUuid*	- and **ClusterName*	- cannot be empty at the same time. If neither is provided, the API returns an HTTP 400 error with the error code -101.
	//
	// example:
	//
	// office-proxy
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The page number of the current page returned during paging for a paged query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The maximum number of entries to return on each page during paging for a paged query.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The UUID of the proxy node.
	//
	// > You can call the [DescribeHybridProxyList](~~DescribeHybridProxyList~~) operation to obtain this parameter from the ProxyList[].ProxyUuid field in the response.
	//
	// > **ProxyUuid*	- and **ClusterName*	- cannot be empty at the same time. If neither is provided, the API returns an HTTP 400 error with the error code -101.
	//
	// example:
	//
	// inet-proxy-3bb11fad-37d6-4aee-9c37-b0ad1612XXXX
	ProxyUuid *string `json:"ProxyUuid,omitempty" xml:"ProxyUuid,omitempty"`
	// The remarks.
	//
	// example:
	//
	// test
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The unique key of the Security Center client. You can query the asset to obtain the UUID of the Security Center client installed on the server.
	//
	// example:
	//
	// 80d2f7d6-31a9-4d7f-8ff4-7ecc42f89ca****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s DescribeHybridProxyLinkedClientListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeHybridProxyLinkedClientListRequest) GoString() string {
	return s.String()
}

func (s *DescribeHybridProxyLinkedClientListRequest) GetClusterName() *string {
	return s.ClusterName
}

func (s *DescribeHybridProxyLinkedClientListRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeHybridProxyLinkedClientListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeHybridProxyLinkedClientListRequest) GetProxyUuid() *string {
	return s.ProxyUuid
}

func (s *DescribeHybridProxyLinkedClientListRequest) GetRemark() *string {
	return s.Remark
}

func (s *DescribeHybridProxyLinkedClientListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeHybridProxyLinkedClientListRequest) GetUuid() *string {
	return s.Uuid
}

func (s *DescribeHybridProxyLinkedClientListRequest) SetClusterName(v string) *DescribeHybridProxyLinkedClientListRequest {
	s.ClusterName = &v
	return s
}

func (s *DescribeHybridProxyLinkedClientListRequest) SetCurrentPage(v int32) *DescribeHybridProxyLinkedClientListRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeHybridProxyLinkedClientListRequest) SetPageSize(v int32) *DescribeHybridProxyLinkedClientListRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeHybridProxyLinkedClientListRequest) SetProxyUuid(v string) *DescribeHybridProxyLinkedClientListRequest {
	s.ProxyUuid = &v
	return s
}

func (s *DescribeHybridProxyLinkedClientListRequest) SetRemark(v string) *DescribeHybridProxyLinkedClientListRequest {
	s.Remark = &v
	return s
}

func (s *DescribeHybridProxyLinkedClientListRequest) SetResourceDirectoryAccountId(v int64) *DescribeHybridProxyLinkedClientListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeHybridProxyLinkedClientListRequest) SetUuid(v string) *DescribeHybridProxyLinkedClientListRequest {
	s.Uuid = &v
	return s
}

func (s *DescribeHybridProxyLinkedClientListRequest) Validate() error {
	return dara.Validate(s)
}
