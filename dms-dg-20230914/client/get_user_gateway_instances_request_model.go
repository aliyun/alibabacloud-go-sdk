// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserGatewayInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *GetUserGatewayInstancesRequest
	GetGatewayId() *string
}

type GetUserGatewayInstancesRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// dg-nmz841r7b681****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
}

func (s GetUserGatewayInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s GetUserGatewayInstancesRequest) GoString() string {
	return s.String()
}

func (s *GetUserGatewayInstancesRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *GetUserGatewayInstancesRequest) SetGatewayId(v string) *GetUserGatewayInstancesRequest {
	s.GatewayId = &v
	return s
}

func (s *GetUserGatewayInstancesRequest) Validate() error {
	return dara.Validate(s)
}
