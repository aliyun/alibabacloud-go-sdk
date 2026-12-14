// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTransformInstanceChargeTypeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoPay(v bool) *TransformInstanceChargeTypeRequest
	GetAutoPay() *bool
	SetAutoRenew(v string) *TransformInstanceChargeTypeRequest
	GetAutoRenew() *string
	SetBusinessInfo(v string) *TransformInstanceChargeTypeRequest
	GetBusinessInfo() *string
	SetChargeType(v string) *TransformInstanceChargeTypeRequest
	GetChargeType() *string
	SetClientToken(v string) *TransformInstanceChargeTypeRequest
	GetClientToken() *string
	SetCouponNo(v string) *TransformInstanceChargeTypeRequest
	GetCouponNo() *string
	SetDryRun(v bool) *TransformInstanceChargeTypeRequest
	GetDryRun() *bool
	SetInstanceId(v string) *TransformInstanceChargeTypeRequest
	GetInstanceId() *string
	SetOwnerAccount(v string) *TransformInstanceChargeTypeRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *TransformInstanceChargeTypeRequest
	GetOwnerId() *int64
	SetPeriod(v int64) *TransformInstanceChargeTypeRequest
	GetPeriod() *int64
	SetPricingCycle(v string) *TransformInstanceChargeTypeRequest
	GetPricingCycle() *string
	SetResourceOwnerAccount(v string) *TransformInstanceChargeTypeRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *TransformInstanceChargeTypeRequest
	GetResourceOwnerId() *int64
}

type TransformInstanceChargeTypeRequest struct {
	// Specifies whether the order is automatically paid. Valid values:
	//
	// - **true**: The order is automatically paid.
	//
	// - **false**: The order is manually paid.
	//
	// Default value: **true**.
	//
	// example:
	//
	// true
	AutoPay *bool `json:"AutoPay,omitempty" xml:"AutoPay,omitempty"`
	// Specifies whether to enable auto-renewal upon expiration. Valid values:
	//
	// - **true**: enables auto-renewal.
	//
	// - **false**: disables auto-renewal.
	//
	// Default value: **false**.
	//
	// example:
	//
	// false
	AutoRenew *string `json:"AutoRenew,omitempty" xml:"AutoRenew,omitempty"`
	// The additional business information.
	//
	// example:
	//
	// {“ActivityId":"000000000"}
	BusinessInfo *string `json:"BusinessInfo,omitempty" xml:"BusinessInfo,omitempty"`
	// The billing method of the instance. Valid values:
	//
	// - **PrePaid**: subscription.
	//
	// - **PostPaid**: pay-as-you-go.
	//
	// This parameter is required.
	//
	// example:
	//
	// PrePaid
	ChargeType *string `json:"ChargeType,omitempty" xml:"ChargeType,omitempty"`
	// The client token that is used to ensure the idempotence of the request and prevent duplicate submissions. You can use the client to generate the value, but you must ensure that it is unique among different requests. The token can contain only ASCII characters and cannot exceed 64 characters in length.
	//
	// example:
	//
	// qwertyui1234567
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to use a coupon. Valid values:
	//
	// - **default*	- or **null*	- (default): uses a coupon.
	//
	// - **youhuiquan_promotion_option_id_for_blank**: does not use a coupon.
	//
	// example:
	//
	// default
	CouponNo *string `json:"CouponNo,omitempty" xml:"CouponNo,omitempty"`
	// Specifies whether to perform a dry run on the request. Valid values:
	//
	// - true: performs a dry run without calling the operation. The system checks the request parameters, request format, service limits, and available resources. If the request fails the dry run, the system returns an error. If the request passes the dry run, the system returns the DryRunOperation error code.
	//
	// - false (default): sends the request. If the request passes the dry run, the system performs the operation.
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// dds-2ze55b3ec56c****
	InstanceId   *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The subscription duration. Valid values:
	//
	// - If PricingCycle is set to Month: **1*	- to **9**.
	//
	// - If PricingCycle is set to Year: **1**, **2**, **3**, and **5**.
	//
	// example:
	//
	// 1
	Period *int64 `json:"Period,omitempty" xml:"Period,omitempty"`
	// The unit of the subscription duration. Valid values:
	//
	// - **Month**: month.
	//
	// - **Year**: year.
	//
	// Default value: Month.
	//
	// example:
	//
	// Month
	PricingCycle         *string `json:"PricingCycle,omitempty" xml:"PricingCycle,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s TransformInstanceChargeTypeRequest) String() string {
	return dara.Prettify(s)
}

func (s TransformInstanceChargeTypeRequest) GoString() string {
	return s.String()
}

func (s *TransformInstanceChargeTypeRequest) GetAutoPay() *bool {
	return s.AutoPay
}

func (s *TransformInstanceChargeTypeRequest) GetAutoRenew() *string {
	return s.AutoRenew
}

func (s *TransformInstanceChargeTypeRequest) GetBusinessInfo() *string {
	return s.BusinessInfo
}

func (s *TransformInstanceChargeTypeRequest) GetChargeType() *string {
	return s.ChargeType
}

func (s *TransformInstanceChargeTypeRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *TransformInstanceChargeTypeRequest) GetCouponNo() *string {
	return s.CouponNo
}

func (s *TransformInstanceChargeTypeRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *TransformInstanceChargeTypeRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *TransformInstanceChargeTypeRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *TransformInstanceChargeTypeRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *TransformInstanceChargeTypeRequest) GetPeriod() *int64 {
	return s.Period
}

func (s *TransformInstanceChargeTypeRequest) GetPricingCycle() *string {
	return s.PricingCycle
}

func (s *TransformInstanceChargeTypeRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *TransformInstanceChargeTypeRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *TransformInstanceChargeTypeRequest) SetAutoPay(v bool) *TransformInstanceChargeTypeRequest {
	s.AutoPay = &v
	return s
}

func (s *TransformInstanceChargeTypeRequest) SetAutoRenew(v string) *TransformInstanceChargeTypeRequest {
	s.AutoRenew = &v
	return s
}

func (s *TransformInstanceChargeTypeRequest) SetBusinessInfo(v string) *TransformInstanceChargeTypeRequest {
	s.BusinessInfo = &v
	return s
}

func (s *TransformInstanceChargeTypeRequest) SetChargeType(v string) *TransformInstanceChargeTypeRequest {
	s.ChargeType = &v
	return s
}

func (s *TransformInstanceChargeTypeRequest) SetClientToken(v string) *TransformInstanceChargeTypeRequest {
	s.ClientToken = &v
	return s
}

func (s *TransformInstanceChargeTypeRequest) SetCouponNo(v string) *TransformInstanceChargeTypeRequest {
	s.CouponNo = &v
	return s
}

func (s *TransformInstanceChargeTypeRequest) SetDryRun(v bool) *TransformInstanceChargeTypeRequest {
	s.DryRun = &v
	return s
}

func (s *TransformInstanceChargeTypeRequest) SetInstanceId(v string) *TransformInstanceChargeTypeRequest {
	s.InstanceId = &v
	return s
}

func (s *TransformInstanceChargeTypeRequest) SetOwnerAccount(v string) *TransformInstanceChargeTypeRequest {
	s.OwnerAccount = &v
	return s
}

func (s *TransformInstanceChargeTypeRequest) SetOwnerId(v int64) *TransformInstanceChargeTypeRequest {
	s.OwnerId = &v
	return s
}

func (s *TransformInstanceChargeTypeRequest) SetPeriod(v int64) *TransformInstanceChargeTypeRequest {
	s.Period = &v
	return s
}

func (s *TransformInstanceChargeTypeRequest) SetPricingCycle(v string) *TransformInstanceChargeTypeRequest {
	s.PricingCycle = &v
	return s
}

func (s *TransformInstanceChargeTypeRequest) SetResourceOwnerAccount(v string) *TransformInstanceChargeTypeRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *TransformInstanceChargeTypeRequest) SetResourceOwnerId(v int64) *TransformInstanceChargeTypeRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *TransformInstanceChargeTypeRequest) Validate() error {
	return dara.Validate(s)
}
