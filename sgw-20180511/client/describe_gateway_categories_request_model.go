// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayCategoriesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayLocation(v string) *DescribeGatewayCategoriesRequest
	GetGatewayLocation() *string
	SetSecurityToken(v string) *DescribeGatewayCategoriesRequest
	GetSecurityToken() *string
}

type DescribeGatewayCategoriesRequest struct {
	// 	Notice:
	//
	// - This parameter is required.
	//
	// </notice>
	//
	// The location of the gateway. Valid values:
	//
	// - Cloud: an online gateway.
	//
	// - On_Premise: an on-premises gateway.
	//
	// example:
	//
	// On_Premise
	GatewayLocation *string `json:"GatewayLocation,omitempty" xml:"GatewayLocation,omitempty"`
	SecurityToken   *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeGatewayCategoriesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayCategoriesRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewayCategoriesRequest) GetGatewayLocation() *string {
	return s.GatewayLocation
}

func (s *DescribeGatewayCategoriesRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewayCategoriesRequest) SetGatewayLocation(v string) *DescribeGatewayCategoriesRequest {
	s.GatewayLocation = &v
	return s
}

func (s *DescribeGatewayCategoriesRequest) SetSecurityToken(v string) *DescribeGatewayCategoriesRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewayCategoriesRequest) Validate() error {
	return dara.Validate(s)
}
