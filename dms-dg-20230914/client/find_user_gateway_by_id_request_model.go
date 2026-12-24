// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFindUserGatewayByIdRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *FindUserGatewayByIdRequest
	GetGatewayId() *string
}

type FindUserGatewayByIdRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// dg-nmz841r7b681****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
}

func (s FindUserGatewayByIdRequest) String() string {
	return dara.Prettify(s)
}

func (s FindUserGatewayByIdRequest) GoString() string {
	return s.String()
}

func (s *FindUserGatewayByIdRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *FindUserGatewayByIdRequest) SetGatewayId(v string) *FindUserGatewayByIdRequest {
	s.GatewayId = &v
	return s
}

func (s *FindUserGatewayByIdRequest) Validate() error {
	return dara.Validate(s)
}
