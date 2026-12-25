// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableGatewayLoggingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DisableGatewayLoggingRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *DisableGatewayLoggingRequest
	GetSecurityToken() *string
}

type DisableGatewayLoggingRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000eg44nmxbsfwb***
	GatewayId     *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DisableGatewayLoggingRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableGatewayLoggingRequest) GoString() string {
	return s.String()
}

func (s *DisableGatewayLoggingRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DisableGatewayLoggingRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DisableGatewayLoggingRequest) SetGatewayId(v string) *DisableGatewayLoggingRequest {
	s.GatewayId = &v
	return s
}

func (s *DisableGatewayLoggingRequest) SetSecurityToken(v string) *DisableGatewayLoggingRequest {
	s.SecurityToken = &v
	return s
}

func (s *DisableGatewayLoggingRequest) Validate() error {
	return dara.Validate(s)
}
