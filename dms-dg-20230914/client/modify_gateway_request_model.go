// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyGatewayRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayDesc(v string) *ModifyGatewayRequest
	GetGatewayDesc() *string
	SetGatewayId(v string) *ModifyGatewayRequest
	GetGatewayId() *string
	SetGatewayName(v string) *ModifyGatewayRequest
	GetGatewayName() *string
}

type ModifyGatewayRequest struct {
	// The gateway description.
	//
	// example:
	//
	// DG_Test
	GatewayDesc *string `json:"GatewayDesc,omitempty" xml:"GatewayDesc,omitempty"`
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// dg-nmz841r7b681****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The gateway name.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	GatewayName *string `json:"GatewayName,omitempty" xml:"GatewayName,omitempty"`
}

func (s ModifyGatewayRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyGatewayRequest) GoString() string {
	return s.String()
}

func (s *ModifyGatewayRequest) GetGatewayDesc() *string {
	return s.GatewayDesc
}

func (s *ModifyGatewayRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *ModifyGatewayRequest) GetGatewayName() *string {
	return s.GatewayName
}

func (s *ModifyGatewayRequest) SetGatewayDesc(v string) *ModifyGatewayRequest {
	s.GatewayDesc = &v
	return s
}

func (s *ModifyGatewayRequest) SetGatewayId(v string) *ModifyGatewayRequest {
	s.GatewayId = &v
	return s
}

func (s *ModifyGatewayRequest) SetGatewayName(v string) *ModifyGatewayRequest {
	s.GatewayName = &v
	return s
}

func (s *ModifyGatewayRequest) Validate() error {
	return dara.Validate(s)
}
