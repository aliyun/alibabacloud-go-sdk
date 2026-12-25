// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewaySMBUserRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DeleteGatewaySMBUserRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *DeleteGatewaySMBUserRequest
	GetSecurityToken() *string
	SetUsername(v string) *DeleteGatewaySMBUserRequest
	GetUsername() *string
}

type DeleteGatewaySMBUserRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000c6hshwukkbrypj***
	GatewayId     *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The SMB username. The username must be 1 to 32 characters in length and can contain letters, digits, hyphens (-), and underscores (_).
	//
	// This parameter is required.
	//
	// example:
	//
	// username
	Username *string `json:"Username,omitempty" xml:"Username,omitempty"`
}

func (s DeleteGatewaySMBUserRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewaySMBUserRequest) GoString() string {
	return s.String()
}

func (s *DeleteGatewaySMBUserRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DeleteGatewaySMBUserRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DeleteGatewaySMBUserRequest) GetUsername() *string {
	return s.Username
}

func (s *DeleteGatewaySMBUserRequest) SetGatewayId(v string) *DeleteGatewaySMBUserRequest {
	s.GatewayId = &v
	return s
}

func (s *DeleteGatewaySMBUserRequest) SetSecurityToken(v string) *DeleteGatewaySMBUserRequest {
	s.SecurityToken = &v
	return s
}

func (s *DeleteGatewaySMBUserRequest) SetUsername(v string) *DeleteGatewaySMBUserRequest {
	s.Username = &v
	return s
}

func (s *DeleteGatewaySMBUserRequest) Validate() error {
	return dara.Validate(s)
}
