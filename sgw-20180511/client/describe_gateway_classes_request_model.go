// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayClassesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSecurityToken(v string) *DescribeGatewayClassesRequest
	GetSecurityToken() *string
}

type DescribeGatewayClassesRequest struct {
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeGatewayClassesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayClassesRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewayClassesRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewayClassesRequest) SetSecurityToken(v string) *DescribeGatewayClassesRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewayClassesRequest) Validate() error {
	return dara.Validate(s)
}
