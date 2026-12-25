// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyGatewayRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *ModifyGatewayRequest
	GetDescription() *string
	SetGatewayId(v string) *ModifyGatewayRequest
	GetGatewayId() *string
	SetName(v string) *ModifyGatewayRequest
	GetName() *string
	SetSecurityToken(v string) *ModifyGatewayRequest
	GetSecurityToken() *string
}

type ModifyGatewayRequest struct {
	// The new description of the gateway. The description can be 0 to 255 characters in length.
	//
	// example:
	//
	// For testing
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-0001xv7je3580031y***
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The new name of the gateway. The name must be 1 to 60 characters in length. It can contain uppercase letters, lowercase letters, Chinese characters, digits, periods (.), underscores (_), or hyphens (-). The name must start with an uppercase letter, a lowercase letter, or a Chinese character.
	//
	// This parameter is required.
	//
	// example:
	//
	// alex***
	Name          *string `json:"Name,omitempty" xml:"Name,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s ModifyGatewayRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyGatewayRequest) GoString() string {
	return s.String()
}

func (s *ModifyGatewayRequest) GetDescription() *string {
	return s.Description
}

func (s *ModifyGatewayRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *ModifyGatewayRequest) GetName() *string {
	return s.Name
}

func (s *ModifyGatewayRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *ModifyGatewayRequest) SetDescription(v string) *ModifyGatewayRequest {
	s.Description = &v
	return s
}

func (s *ModifyGatewayRequest) SetGatewayId(v string) *ModifyGatewayRequest {
	s.GatewayId = &v
	return s
}

func (s *ModifyGatewayRequest) SetName(v string) *ModifyGatewayRequest {
	s.Name = &v
	return s
}

func (s *ModifyGatewayRequest) SetSecurityToken(v string) *ModifyGatewayRequest {
	s.SecurityToken = &v
	return s
}

func (s *ModifyGatewayRequest) Validate() error {
	return dara.Validate(s)
}
