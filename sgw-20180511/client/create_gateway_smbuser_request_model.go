// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewaySMBUserRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *CreateGatewaySMBUserRequest
	GetGatewayId() *string
	SetPassword(v string) *CreateGatewaySMBUserRequest
	GetPassword() *string
	SetSecurityToken(v string) *CreateGatewaySMBUserRequest
	GetSecurityToken() *string
	SetUsername(v string) *CreateGatewaySMBUserRequest
	GetUsername() *string
}

type CreateGatewaySMBUserRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000eg44nmxbsfwbvq2**
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The SMB password. The password cannot be empty, and can contain letters, digits, and the following special characters: !, @, #, $, %, ^, &, and *.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123***
	Password      *string `json:"Password,omitempty" xml:"Password,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The SMB username. The username must be 1 to 32 characters in length, and can contain letters, digits, hyphens (-), and underscores (_).
	//
	// This parameter is required.
	//
	// example:
	//
	// alex
	Username *string `json:"Username,omitempty" xml:"Username,omitempty"`
}

func (s CreateGatewaySMBUserRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewaySMBUserRequest) GoString() string {
	return s.String()
}

func (s *CreateGatewaySMBUserRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *CreateGatewaySMBUserRequest) GetPassword() *string {
	return s.Password
}

func (s *CreateGatewaySMBUserRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *CreateGatewaySMBUserRequest) GetUsername() *string {
	return s.Username
}

func (s *CreateGatewaySMBUserRequest) SetGatewayId(v string) *CreateGatewaySMBUserRequest {
	s.GatewayId = &v
	return s
}

func (s *CreateGatewaySMBUserRequest) SetPassword(v string) *CreateGatewaySMBUserRequest {
	s.Password = &v
	return s
}

func (s *CreateGatewaySMBUserRequest) SetSecurityToken(v string) *CreateGatewaySMBUserRequest {
	s.SecurityToken = &v
	return s
}

func (s *CreateGatewaySMBUserRequest) SetUsername(v string) *CreateGatewaySMBUserRequest {
	s.Username = &v
	return s
}

func (s *CreateGatewaySMBUserRequest) Validate() error {
	return dara.Validate(s)
}
