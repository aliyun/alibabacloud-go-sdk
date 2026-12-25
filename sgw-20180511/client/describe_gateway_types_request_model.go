// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayTypesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayLocation(v string) *DescribeGatewayTypesRequest
	GetGatewayLocation() *string
	SetSecurityToken(v string) *DescribeGatewayTypesRequest
	GetSecurityToken() *string
}

type DescribeGatewayTypesRequest struct {
	// The location of the gateway. Valid values:
	//
	// - Cloud: a cloud gateway.
	//
	// - On_Premise: an on-premises gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// Cloud
	GatewayLocation *string `json:"GatewayLocation,omitempty" xml:"GatewayLocation,omitempty"`
	SecurityToken   *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeGatewayTypesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayTypesRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewayTypesRequest) GetGatewayLocation() *string {
	return s.GatewayLocation
}

func (s *DescribeGatewayTypesRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewayTypesRequest) SetGatewayLocation(v string) *DescribeGatewayTypesRequest {
	s.GatewayLocation = &v
	return s
}

func (s *DescribeGatewayTypesRequest) SetSecurityToken(v string) *DescribeGatewayTypesRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewayTypesRequest) Validate() error {
	return dara.Validate(s)
}
