// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayLoggingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DeleteGatewayLoggingRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *DeleteGatewayLoggingRequest
	GetSecurityToken() *string
}

type DeleteGatewayLoggingRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-0001xv7je3580031***
	GatewayId     *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DeleteGatewayLoggingRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayLoggingRequest) GoString() string {
	return s.String()
}

func (s *DeleteGatewayLoggingRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DeleteGatewayLoggingRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DeleteGatewayLoggingRequest) SetGatewayId(v string) *DeleteGatewayLoggingRequest {
	s.GatewayId = &v
	return s
}

func (s *DeleteGatewayLoggingRequest) SetSecurityToken(v string) *DeleteGatewayLoggingRequest {
	s.SecurityToken = &v
	return s
}

func (s *DeleteGatewayLoggingRequest) Validate() error {
	return dara.Validate(s)
}
