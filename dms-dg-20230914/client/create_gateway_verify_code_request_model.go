// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayVerifyCodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *CreateGatewayVerifyCodeRequest
	GetGatewayId() *string
}

type CreateGatewayVerifyCodeRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// dg-8e0j08630s08****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
}

func (s CreateGatewayVerifyCodeRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayVerifyCodeRequest) GoString() string {
	return s.String()
}

func (s *CreateGatewayVerifyCodeRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *CreateGatewayVerifyCodeRequest) SetGatewayId(v string) *CreateGatewayVerifyCodeRequest {
	s.GatewayId = &v
	return s
}

func (s *CreateGatewayVerifyCodeRequest) Validate() error {
	return dara.Validate(s)
}
