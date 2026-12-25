// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewaysRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *DescribeGatewaysRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeGatewaysRequest
	GetPageSize() *int32
	SetResourceRegionId(v string) *DescribeGatewaysRequest
	GetResourceRegionId() *string
	SetSecurityToken(v string) *DescribeGatewaysRequest
	GetSecurityToken() *string
	SetStorageBundleId(v string) *DescribeGatewaysRequest
	GetStorageBundleId() *string
}

type DescribeGatewaysRequest struct {
	// The page number of the gateway list.
	//
	// - Starting value: 1.
	//
	// - Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page in a paging query.
	//
	// - Maximum value: 50.
	//
	// - Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region ID of the resource.
	//
	// example:
	//
	// cn-hangzhou
	ResourceRegionId *string `json:"ResourceRegionId,omitempty" xml:"ResourceRegionId,omitempty"`
	SecurityToken    *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The ID of the gateway cluster.
	//
	// >
	//
	// > - If you do not specify ResourceRegionId, you must specify this parameter.
	//
	// example:
	//
	// sb-0001b2otnkdxrigeq***
	StorageBundleId *string `json:"StorageBundleId,omitempty" xml:"StorageBundleId,omitempty"`
}

func (s DescribeGatewaysRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaysRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewaysRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeGatewaysRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeGatewaysRequest) GetResourceRegionId() *string {
	return s.ResourceRegionId
}

func (s *DescribeGatewaysRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewaysRequest) GetStorageBundleId() *string {
	return s.StorageBundleId
}

func (s *DescribeGatewaysRequest) SetPageNumber(v int32) *DescribeGatewaysRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeGatewaysRequest) SetPageSize(v int32) *DescribeGatewaysRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeGatewaysRequest) SetResourceRegionId(v string) *DescribeGatewaysRequest {
	s.ResourceRegionId = &v
	return s
}

func (s *DescribeGatewaysRequest) SetSecurityToken(v string) *DescribeGatewaysRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewaysRequest) SetStorageBundleId(v string) *DescribeGatewaysRequest {
	s.StorageBundleId = &v
	return s
}

func (s *DescribeGatewaysRequest) Validate() error {
	return dara.Validate(s)
}
