// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayNFSClientsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DescribeGatewayNFSClientsRequest
	GetGatewayId() *string
	SetPageNumber(v int32) *DescribeGatewayNFSClientsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeGatewayNFSClientsRequest
	GetPageSize() *int32
	SetSecurityToken(v string) *DescribeGatewayNFSClientsRequest
	GetSecurityToken() *string
}

type DescribeGatewayNFSClientsRequest struct {
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000gchoknplv4f27****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page.
	//
	// example:
	//
	// 10
	PageSize      *int32  `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeGatewayNFSClientsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayNFSClientsRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewayNFSClientsRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeGatewayNFSClientsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeGatewayNFSClientsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeGatewayNFSClientsRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewayNFSClientsRequest) SetGatewayId(v string) *DescribeGatewayNFSClientsRequest {
	s.GatewayId = &v
	return s
}

func (s *DescribeGatewayNFSClientsRequest) SetPageNumber(v int32) *DescribeGatewayNFSClientsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeGatewayNFSClientsRequest) SetPageSize(v int32) *DescribeGatewayNFSClientsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeGatewayNFSClientsRequest) SetSecurityToken(v string) *DescribeGatewayNFSClientsRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewayNFSClientsRequest) Validate() error {
	return dara.Validate(s)
}
