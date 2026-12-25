// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewaySMBUsersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DescribeGatewaySMBUsersRequest
	GetGatewayId() *string
	SetPageNumber(v int32) *DescribeGatewaySMBUsersRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeGatewaySMBUsersRequest
	GetPageSize() *int32
	SetSecurityToken(v string) *DescribeGatewaySMBUsersRequest
	GetSecurityToken() *string
}

type DescribeGatewaySMBUsersRequest struct {
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000eg44nmxbsfwbv***
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The page number to return for a paged query.
	//
	// - Start value: 1.
	//
	// - Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page for a paged query.
	//
	// - Maximum value: 50.
	//
	// - Default value: 10.
	//
	// example:
	//
	// 10
	PageSize      *int32  `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeGatewaySMBUsersRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaySMBUsersRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewaySMBUsersRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeGatewaySMBUsersRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeGatewaySMBUsersRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeGatewaySMBUsersRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewaySMBUsersRequest) SetGatewayId(v string) *DescribeGatewaySMBUsersRequest {
	s.GatewayId = &v
	return s
}

func (s *DescribeGatewaySMBUsersRequest) SetPageNumber(v int32) *DescribeGatewaySMBUsersRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeGatewaySMBUsersRequest) SetPageSize(v int32) *DescribeGatewaySMBUsersRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeGatewaySMBUsersRequest) SetSecurityToken(v string) *DescribeGatewaySMBUsersRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewaySMBUsersRequest) Validate() error {
	return dara.Validate(s)
}
