// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAccountConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DescribeAccountConfigRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *DescribeAccountConfigRequest
	GetSecurityToken() *string
}

type DescribeAccountConfigRequest struct {
	// **[Deprecated]**.
	//
	// example:
	//
	// gw-000hy2wefifsxau8****
	GatewayId     *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeAccountConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAccountConfigRequest) GoString() string {
	return s.String()
}

func (s *DescribeAccountConfigRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeAccountConfigRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeAccountConfigRequest) SetGatewayId(v string) *DescribeAccountConfigRequest {
	s.GatewayId = &v
	return s
}

func (s *DescribeAccountConfigRequest) SetSecurityToken(v string) *DescribeAccountConfigRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeAccountConfigRequest) Validate() error {
	return dara.Validate(s)
}
