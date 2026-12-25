// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DeleteGatewayRequest
	GetGatewayId() *string
	SetReasonDetail(v string) *DeleteGatewayRequest
	GetReasonDetail() *string
	SetReasonType(v string) *DeleteGatewayRequest
	GetReasonType() *string
	SetSecurityToken(v string) *DeleteGatewayRequest
	GetSecurityToken() *string
}

type DeleteGatewayRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-0001xv7je3580031****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The detailed reason for deleting the gateway.
	//
	// example:
	//
	// Gateway testing completed, no longer needed
	ReasonDetail *string `json:"ReasonDetail,omitempty" xml:"ReasonDetail,omitempty"`
	// The reason for deleting the gateway. Valid values:
	//
	// - REASON1: The gateway costs are too high.
	//
	// - REASON2: The gateway was used for testing and is no longer needed.
	//
	// - REASON3: The features or performance of the gateway do not meet business requirements.
	//
	// - REASON4: You want to request new features for the gateway.
	//
	// example:
	//
	// REASON2
	ReasonType    *string `json:"ReasonType,omitempty" xml:"ReasonType,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DeleteGatewayRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayRequest) GoString() string {
	return s.String()
}

func (s *DeleteGatewayRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DeleteGatewayRequest) GetReasonDetail() *string {
	return s.ReasonDetail
}

func (s *DeleteGatewayRequest) GetReasonType() *string {
	return s.ReasonType
}

func (s *DeleteGatewayRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DeleteGatewayRequest) SetGatewayId(v string) *DeleteGatewayRequest {
	s.GatewayId = &v
	return s
}

func (s *DeleteGatewayRequest) SetReasonDetail(v string) *DeleteGatewayRequest {
	s.ReasonDetail = &v
	return s
}

func (s *DeleteGatewayRequest) SetReasonType(v string) *DeleteGatewayRequest {
	s.ReasonType = &v
	return s
}

func (s *DeleteGatewayRequest) SetSecurityToken(v string) *DeleteGatewayRequest {
	s.SecurityToken = &v
	return s
}

func (s *DeleteGatewayRequest) Validate() error {
	return dara.Validate(s)
}
