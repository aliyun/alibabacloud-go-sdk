// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRenewAppInstanceGroupShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppInstanceGroupId(v string) *RenewAppInstanceGroupShrinkRequest
	GetAppInstanceGroupId() *string
	SetAutoPay(v bool) *RenewAppInstanceGroupShrinkRequest
	GetAutoPay() *bool
	SetPeriod(v int32) *RenewAppInstanceGroupShrinkRequest
	GetPeriod() *int32
	SetPeriodUnit(v string) *RenewAppInstanceGroupShrinkRequest
	GetPeriodUnit() *string
	SetProductType(v string) *RenewAppInstanceGroupShrinkRequest
	GetProductType() *string
	SetPromotionId(v string) *RenewAppInstanceGroupShrinkRequest
	GetPromotionId() *string
	SetRenewAmount(v int32) *RenewAppInstanceGroupShrinkRequest
	GetRenewAmount() *int32
	SetRenewMode(v string) *RenewAppInstanceGroupShrinkRequest
	GetRenewMode() *string
	SetRenewNodesShrink(v string) *RenewAppInstanceGroupShrinkRequest
	GetRenewNodesShrink() *string
}

type RenewAppInstanceGroupShrinkRequest struct {
	// The ID of the delivery group.
	//
	// This parameter is required.
	//
	// example:
	//
	// aig-9ciijz60n4xsv****
	AppInstanceGroupId *string `json:"AppInstanceGroupId,omitempty" xml:"AppInstanceGroupId,omitempty"`
	// Specifies whether to enable automatic payment. When the RenewMode parameter is set to RENEW_SPECIFIED_NODE_COUNT or RENEW_SPECIFIED_NODE_IDS, this parameter must be set to false.
	//
	// example:
	//
	// false
	AutoPay *bool `json:"AutoPay,omitempty" xml:"AutoPay,omitempty"`
	// The numeric part of the subscription duration. This parameter is used together with the PeriodUnit parameter to specify the complete subscription duration.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Period *int32 `json:"Period,omitempty" xml:"Period,omitempty"`
	// The unit of the subscription duration. This parameter is used together with the Period parameter to specify the complete subscription duration. Valid combinations of Period and PeriodUnit are as follows:
	//
	// - 1 Week
	//
	// - 1 Month
	//
	// - 2 Month
	//
	// - 3 Month
	//
	// - 6 Month
	//
	// - 1 Year
	//
	// - 2 Year
	//
	// - 3 Year
	//
	// > This parameter is case-sensitive. For example, Week is valid, but week is invalid. If the request parameters do not match the preceding valid combinations, such as 2 Week, the API call may succeed, but an error will occur during the order placement stage.
	//
	// This parameter is required.
	//
	// example:
	//
	// Week
	PeriodUnit *string `json:"PeriodUnit,omitempty" xml:"PeriodUnit,omitempty"`
	// The product type.
	//
	// This parameter is required.
	//
	// example:
	//
	// CloudApp
	ProductType *string `json:"ProductType,omitempty" xml:"ProductType,omitempty"`
	// The promotion ID. You can obtain the ID by calling the [GetResourcePrice](https://help.aliyun.com/document_detail/428503.html) operation.
	//
	// example:
	//
	// 17440009****
	PromotionId *string `json:"PromotionId,omitempty" xml:"PromotionId,omitempty"`
	// The number of nodes to renew.
	//
	// example:
	//
	// 2
	RenewAmount *int32 `json:"RenewAmount,omitempty" xml:"RenewAmount,omitempty"`
	// The renewal mode.
	//
	// example:
	//
	// RENEW_ORIGINAL_CONFIG
	RenewMode *string `json:"RenewMode,omitempty" xml:"RenewMode,omitempty"`
	// The IDs of the nodes to renew.
	RenewNodesShrink *string `json:"RenewNodes,omitempty" xml:"RenewNodes,omitempty"`
}

func (s RenewAppInstanceGroupShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s RenewAppInstanceGroupShrinkRequest) GoString() string {
	return s.String()
}

func (s *RenewAppInstanceGroupShrinkRequest) GetAppInstanceGroupId() *string {
	return s.AppInstanceGroupId
}

func (s *RenewAppInstanceGroupShrinkRequest) GetAutoPay() *bool {
	return s.AutoPay
}

func (s *RenewAppInstanceGroupShrinkRequest) GetPeriod() *int32 {
	return s.Period
}

func (s *RenewAppInstanceGroupShrinkRequest) GetPeriodUnit() *string {
	return s.PeriodUnit
}

func (s *RenewAppInstanceGroupShrinkRequest) GetProductType() *string {
	return s.ProductType
}

func (s *RenewAppInstanceGroupShrinkRequest) GetPromotionId() *string {
	return s.PromotionId
}

func (s *RenewAppInstanceGroupShrinkRequest) GetRenewAmount() *int32 {
	return s.RenewAmount
}

func (s *RenewAppInstanceGroupShrinkRequest) GetRenewMode() *string {
	return s.RenewMode
}

func (s *RenewAppInstanceGroupShrinkRequest) GetRenewNodesShrink() *string {
	return s.RenewNodesShrink
}

func (s *RenewAppInstanceGroupShrinkRequest) SetAppInstanceGroupId(v string) *RenewAppInstanceGroupShrinkRequest {
	s.AppInstanceGroupId = &v
	return s
}

func (s *RenewAppInstanceGroupShrinkRequest) SetAutoPay(v bool) *RenewAppInstanceGroupShrinkRequest {
	s.AutoPay = &v
	return s
}

func (s *RenewAppInstanceGroupShrinkRequest) SetPeriod(v int32) *RenewAppInstanceGroupShrinkRequest {
	s.Period = &v
	return s
}

func (s *RenewAppInstanceGroupShrinkRequest) SetPeriodUnit(v string) *RenewAppInstanceGroupShrinkRequest {
	s.PeriodUnit = &v
	return s
}

func (s *RenewAppInstanceGroupShrinkRequest) SetProductType(v string) *RenewAppInstanceGroupShrinkRequest {
	s.ProductType = &v
	return s
}

func (s *RenewAppInstanceGroupShrinkRequest) SetPromotionId(v string) *RenewAppInstanceGroupShrinkRequest {
	s.PromotionId = &v
	return s
}

func (s *RenewAppInstanceGroupShrinkRequest) SetRenewAmount(v int32) *RenewAppInstanceGroupShrinkRequest {
	s.RenewAmount = &v
	return s
}

func (s *RenewAppInstanceGroupShrinkRequest) SetRenewMode(v string) *RenewAppInstanceGroupShrinkRequest {
	s.RenewMode = &v
	return s
}

func (s *RenewAppInstanceGroupShrinkRequest) SetRenewNodesShrink(v string) *RenewAppInstanceGroupShrinkRequest {
	s.RenewNodesShrink = &v
	return s
}

func (s *RenewAppInstanceGroupShrinkRequest) Validate() error {
	return dara.Validate(s)
}
