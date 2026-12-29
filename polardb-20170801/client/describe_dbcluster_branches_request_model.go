// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDBClusterBranchesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *DescribeDBClusterBranchesRequest
	GetDBClusterId() *string
	SetPageNumber(v int32) *DescribeDBClusterBranchesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeDBClusterBranchesRequest
	GetPageSize() *int32
	SetStatusOnly(v bool) *DescribeDBClusterBranchesRequest
	GetStatusOnly() *bool
}

type DescribeDBClusterBranchesRequest struct {
	// The ID of the PolarDB for MySQL cluster.
	//
	// This parameter is required.
	//
	// example:
	//
	// pc-bp1example
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// This parameter takes effect only when StatusOnly is set to false. Default value: 1. Minimum value: 1. If StatusOnly is set to true, this parameter is ignored and validated by the backend based on the query mode.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// This parameter takes effect only when StatusOnly is set to false. Default value: 30. Valid values: 1 to 100. If StatusOnly is set to true, this parameter is ignored and validated by the backend based on the query mode.
	//
	// example:
	//
	// 30
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Specifies whether to query only the persistent control status. Default value: true. If you set this parameter to true, the kernel branch list is not queried. If you explicitly set this parameter to false, the branch list and pagination information are returned.
	//
	// example:
	//
	// true
	StatusOnly *bool `json:"StatusOnly,omitempty" xml:"StatusOnly,omitempty"`
}

func (s DescribeDBClusterBranchesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDBClusterBranchesRequest) GoString() string {
	return s.String()
}

func (s *DescribeDBClusterBranchesRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DescribeDBClusterBranchesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeDBClusterBranchesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeDBClusterBranchesRequest) GetStatusOnly() *bool {
	return s.StatusOnly
}

func (s *DescribeDBClusterBranchesRequest) SetDBClusterId(v string) *DescribeDBClusterBranchesRequest {
	s.DBClusterId = &v
	return s
}

func (s *DescribeDBClusterBranchesRequest) SetPageNumber(v int32) *DescribeDBClusterBranchesRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeDBClusterBranchesRequest) SetPageSize(v int32) *DescribeDBClusterBranchesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeDBClusterBranchesRequest) SetStatusOnly(v bool) *DescribeDBClusterBranchesRequest {
	s.StatusOnly = &v
	return s
}

func (s *DescribeDBClusterBranchesRequest) Validate() error {
	return dara.Validate(s)
}
