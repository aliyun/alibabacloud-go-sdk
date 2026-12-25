// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayLocationsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSecurityToken(v string) *DescribeGatewayLocationsRequest
	GetSecurityToken() *string
}

type DescribeGatewayLocationsRequest struct {
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeGatewayLocationsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayLocationsRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewayLocationsRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewayLocationsRequest) SetSecurityToken(v string) *DescribeGatewayLocationsRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewayLocationsRequest) Validate() error {
	return dara.Validate(s)
}
