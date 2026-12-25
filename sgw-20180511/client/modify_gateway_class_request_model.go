// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyGatewayClassRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayClass(v string) *ModifyGatewayClassRequest
	GetGatewayClass() *string
	SetGatewayId(v string) *ModifyGatewayClassRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *ModifyGatewayClassRequest
	GetSecurityToken() *string
}

type ModifyGatewayClassRequest struct {
	// The target specification for the gateway upgrade. You can call the DescribeGatewayModificationClasses operation to query the specifications to which the gateway can be upgraded. Valid values:
	//
	// - Basic: Basic.
	//
	// - Standard: Standard.
	//
	// - Enhanced: Enhanced.
	//
	// - Advanced: Advanced.
	//
	// This parameter is required.
	//
	// example:
	//
	// Enhanced
	GatewayClass *string `json:"GatewayClass,omitempty" xml:"GatewayClass,omitempty"`
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-0001xv7580031yzun***
	GatewayId     *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s ModifyGatewayClassRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyGatewayClassRequest) GoString() string {
	return s.String()
}

func (s *ModifyGatewayClassRequest) GetGatewayClass() *string {
	return s.GatewayClass
}

func (s *ModifyGatewayClassRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *ModifyGatewayClassRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *ModifyGatewayClassRequest) SetGatewayClass(v string) *ModifyGatewayClassRequest {
	s.GatewayClass = &v
	return s
}

func (s *ModifyGatewayClassRequest) SetGatewayId(v string) *ModifyGatewayClassRequest {
	s.GatewayId = &v
	return s
}

func (s *ModifyGatewayClassRequest) SetSecurityToken(v string) *ModifyGatewayClassRequest {
	s.SecurityToken = &v
	return s
}

func (s *ModifyGatewayClassRequest) Validate() error {
	return dara.Validate(s)
}
