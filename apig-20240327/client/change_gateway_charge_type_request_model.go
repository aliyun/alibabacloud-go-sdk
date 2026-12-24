// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChangeGatewayChargeTypeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChargeType(v string) *ChangeGatewayChargeTypeRequest
	GetChargeType() *string
}

type ChangeGatewayChargeTypeRequest struct {
	// The target billing method. Only PREPAY is supported. The subscription period is fixed at one month and auto-renewal is disabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// PREPAY
	ChargeType *string `json:"chargeType,omitempty" xml:"chargeType,omitempty"`
}

func (s ChangeGatewayChargeTypeRequest) String() string {
	return dara.Prettify(s)
}

func (s ChangeGatewayChargeTypeRequest) GoString() string {
	return s.String()
}

func (s *ChangeGatewayChargeTypeRequest) GetChargeType() *string {
	return s.ChargeType
}

func (s *ChangeGatewayChargeTypeRequest) SetChargeType(v string) *ChangeGatewayChargeTypeRequest {
	s.ChargeType = &v
	return s
}

func (s *ChangeGatewayChargeTypeRequest) Validate() error {
	return dara.Validate(s)
}
