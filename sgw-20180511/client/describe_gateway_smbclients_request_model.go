// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewaySMBClientsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DescribeGatewaySMBClientsRequest
	GetGatewayId() *string
	SetPageNumber(v int32) *DescribeGatewaySMBClientsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeGatewaySMBClientsRequest
	GetPageSize() *int32
	SetSecurityToken(v string) *DescribeGatewaySMBClientsRequest
	GetSecurityToken() *string
}

type DescribeGatewaySMBClientsRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000eg44nmxbsfwbvq***
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize      *int32  `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeGatewaySMBClientsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewaySMBClientsRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewaySMBClientsRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeGatewaySMBClientsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeGatewaySMBClientsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeGatewaySMBClientsRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewaySMBClientsRequest) SetGatewayId(v string) *DescribeGatewaySMBClientsRequest {
	s.GatewayId = &v
	return s
}

func (s *DescribeGatewaySMBClientsRequest) SetPageNumber(v int32) *DescribeGatewaySMBClientsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeGatewaySMBClientsRequest) SetPageSize(v int32) *DescribeGatewaySMBClientsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeGatewaySMBClientsRequest) SetSecurityToken(v string) *DescribeGatewaySMBClientsRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewaySMBClientsRequest) Validate() error {
	return dara.Validate(s)
}
