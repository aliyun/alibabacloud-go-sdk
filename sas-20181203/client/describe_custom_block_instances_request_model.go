// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCustomBlockInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBlockIp(v string) *DescribeCustomBlockInstancesRequest
	GetBlockIp() *string
	SetBound(v string) *DescribeCustomBlockInstancesRequest
	GetBound() *string
	SetCurrentPage(v int32) *DescribeCustomBlockInstancesRequest
	GetCurrentPage() *int32
	SetPageSize(v int32) *DescribeCustomBlockInstancesRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeCustomBlockInstancesRequest
	GetResourceDirectoryAccountId() *int64
	SetResourceOwnerId(v int64) *DescribeCustomBlockInstancesRequest
	GetResourceOwnerId() *int64
	SetStatus(v int32) *DescribeCustomBlockInstancesRequest
	GetStatus() *int32
}

type DescribeCustomBlockInstancesRequest struct {
	// The IP address blocked to prevent brute-force attacks.
	//
	// > Invoke the [DescribeCustomBlockRecords](~~DescribeCustomBlockRecords~~) operation to obtain this parameter.
	//
	// This parameter is required. If it is not provided, the service returns an InvalidParam fault (HTTP 400), and the error message is: The parameter blockIp should not be empty.
	//
	// example:
	//
	// 47.92.33.1xx
	BlockIp *string `json:"BlockIp,omitempty" xml:"BlockIp,omitempty"`
	// The traffic direction disabled in the custom rule.
	//
	// Valid values:
	//
	// - **in**: Inbound traffic.
	//
	// - **out**: Outbound traffic.
	//
	// This parameter is required. If it is not provided, the service returns an InvalidParam fault (HTTP 400), and the error message is: The parameter bound should not be empty.
	//
	// > Invoke the [DescribeCustomBlockRecords](~~DescribeCustomBlockRecords~~) operation to obtain this parameter.
	//
	// example:
	//
	// in
	Bound *string `json:"Bound,omitempty" xml:"Bound,omitempty"`
	// The page number of the returned results. Default value: **1**.
	//
	// example:
	//
	// 8
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The number of check item entries to display on each page during paging in a paged query. Default value: **20**, which indicates that 20 check item entries are displayed on each page.
	//
	// example:
	//
	// 20
	PageSize                   *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	ResourceOwnerId            *int64 `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The enabling status of the rule for the corresponding instance.
	//
	// - **2**: Failed to enable.
	//
	// - **1**: Enabled.
	//
	// - **0**: Disabled.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeCustomBlockInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomBlockInstancesRequest) GoString() string {
	return s.String()
}

func (s *DescribeCustomBlockInstancesRequest) GetBlockIp() *string {
	return s.BlockIp
}

func (s *DescribeCustomBlockInstancesRequest) GetBound() *string {
	return s.Bound
}

func (s *DescribeCustomBlockInstancesRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeCustomBlockInstancesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeCustomBlockInstancesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeCustomBlockInstancesRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeCustomBlockInstancesRequest) GetStatus() *int32 {
	return s.Status
}

func (s *DescribeCustomBlockInstancesRequest) SetBlockIp(v string) *DescribeCustomBlockInstancesRequest {
	s.BlockIp = &v
	return s
}

func (s *DescribeCustomBlockInstancesRequest) SetBound(v string) *DescribeCustomBlockInstancesRequest {
	s.Bound = &v
	return s
}

func (s *DescribeCustomBlockInstancesRequest) SetCurrentPage(v int32) *DescribeCustomBlockInstancesRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeCustomBlockInstancesRequest) SetPageSize(v int32) *DescribeCustomBlockInstancesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeCustomBlockInstancesRequest) SetResourceDirectoryAccountId(v int64) *DescribeCustomBlockInstancesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeCustomBlockInstancesRequest) SetResourceOwnerId(v int64) *DescribeCustomBlockInstancesRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeCustomBlockInstancesRequest) SetStatus(v int32) *DescribeCustomBlockInstancesRequest {
	s.Status = &v
	return s
}

func (s *DescribeCustomBlockInstancesRequest) Validate() error {
	return dara.Validate(s)
}
