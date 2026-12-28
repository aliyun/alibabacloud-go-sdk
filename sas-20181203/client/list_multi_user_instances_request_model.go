// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMultiUserInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListMultiUserInstancesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListMultiUserInstancesRequest
	GetNextToken() *string
	SetResourceDirectoryAccountId(v int64) *ListMultiUserInstancesRequest
	GetResourceDirectoryAccountId() *int64
}

type ListMultiUserInstancesRequest struct {
	// The number of entries per page for paging in a paged query. Maximum value: 100. Valid values: 10 to 100. Default value: 10.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The paging token used for a paged query. Leave this parameter empty for the first request. For subsequent requests, specify the NextToken value returned in the previous response.
	//
	// example:
	//
	// CAESGgoSChAKDGNvbXBsZXRlVGltZRABCgQiAggAGAAiQAoJAB4SwmEAAAAACjMDLgAAADFTNzMyZDMwMzAzMDM0NzY3YTZjNjI3NjZmNmU3MjcxNjk3NDY5MzY3MjY4****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListMultiUserInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListMultiUserInstancesRequest) GoString() string {
	return s.String()
}

func (s *ListMultiUserInstancesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListMultiUserInstancesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListMultiUserInstancesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListMultiUserInstancesRequest) SetMaxResults(v int32) *ListMultiUserInstancesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListMultiUserInstancesRequest) SetNextToken(v string) *ListMultiUserInstancesRequest {
	s.NextToken = &v
	return s
}

func (s *ListMultiUserInstancesRequest) SetResourceDirectoryAccountId(v int64) *ListMultiUserInstancesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListMultiUserInstancesRequest) Validate() error {
	return dara.Validate(s)
}
