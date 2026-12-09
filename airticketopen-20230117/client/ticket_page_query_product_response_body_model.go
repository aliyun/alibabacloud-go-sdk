// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTicketPageQueryProductResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *TicketPageQueryProductResponseBodyData) *TicketPageQueryProductResponseBody
	GetData() *TicketPageQueryProductResponseBodyData
	SetErrorCode(v string) *TicketPageQueryProductResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *TicketPageQueryProductResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *TicketPageQueryProductResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TicketPageQueryProductResponseBody
	GetSuccess() *bool
}

type TicketPageQueryProductResponseBody struct {
	// The response data.
	Data *TicketPageQueryProductResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error code.
	//
	// example:
	//
	// ScenicIdInvalid
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// ScenicId is invalid
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 51593418-8C73-5E47-8BA8-3F1D4A00CC0B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request succeeded.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s TicketPageQueryProductResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBody) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBody) GetData() *TicketPageQueryProductResponseBodyData {
	return s.Data
}

func (s *TicketPageQueryProductResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *TicketPageQueryProductResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *TicketPageQueryProductResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TicketPageQueryProductResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TicketPageQueryProductResponseBody) SetData(v *TicketPageQueryProductResponseBodyData) *TicketPageQueryProductResponseBody {
	s.Data = v
	return s
}

func (s *TicketPageQueryProductResponseBody) SetErrorCode(v string) *TicketPageQueryProductResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *TicketPageQueryProductResponseBody) SetErrorMsg(v string) *TicketPageQueryProductResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *TicketPageQueryProductResponseBody) SetRequestId(v string) *TicketPageQueryProductResponseBody {
	s.RequestId = &v
	return s
}

func (s *TicketPageQueryProductResponseBody) SetSuccess(v bool) *TicketPageQueryProductResponseBody {
	s.Success = &v
	return s
}

func (s *TicketPageQueryProductResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TicketPageQueryProductResponseBodyData struct {
	// The list of products.
	Products []*TicketPageQueryProductResponseBodyDataProducts `json:"Products,omitempty" xml:"Products,omitempty" type:"Repeated"`
	// The total number of records.
	//
	// example:
	//
	// 100
	TotalSize *int64 `json:"TotalSize,omitempty" xml:"TotalSize,omitempty"`
}

func (s TicketPageQueryProductResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyData) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyData) GetProducts() []*TicketPageQueryProductResponseBodyDataProducts {
	return s.Products
}

func (s *TicketPageQueryProductResponseBodyData) GetTotalSize() *int64 {
	return s.TotalSize
}

func (s *TicketPageQueryProductResponseBodyData) SetProducts(v []*TicketPageQueryProductResponseBodyDataProducts) *TicketPageQueryProductResponseBodyData {
	s.Products = v
	return s
}

func (s *TicketPageQueryProductResponseBodyData) SetTotalSize(v int64) *TicketPageQueryProductResponseBodyData {
	s.TotalSize = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyData) Validate() error {
	if s.Products != nil {
		for _, item := range s.Products {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type TicketPageQueryProductResponseBodyDataProducts struct {
	// The booking type. Valid values: 1: validity period type. 2: reservation type.
	//
	// example:
	//
	// 2
	BookingType *int32 `json:"BookingType,omitempty" xml:"BookingType,omitempty"`
	// The product purchase rules.
	BuyRule *TicketPageQueryProductResponseBodyDataProductsBuyRule `json:"BuyRule,omitempty" xml:"BuyRule,omitempty" type:"Struct"`
	// The supplementary remarks on what is included in the cost.
	//
	// example:
	//
	// Includes one scenic area entrance ticket
	CostIncludeRemark *string `json:"CostIncludeRemark,omitempty" xml:"CostIncludeRemark,omitempty"`
	// The ticket delivery guarantee period, in minutes.
	//
	// example:
	//
	// 120
	DeliverGuaranteeMinutes *int32 `json:"DeliverGuaranteeMinutes,omitempty" xml:"DeliverGuaranteeMinutes,omitempty"`
	// example:
	//
	// 西湖游船成人票，含茶点
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The product images.
	//
	// example:
	//
	// ["https://example.com/detail1.jpg"]
	Images []*string `json:"Images,omitempty" xml:"Images,omitempty" type:"Repeated"`
	// The invoice issuer type. Valid values: 1: Alibaba Travel. 2: merchant.
	//
	// example:
	//
	// 2
	InvoiceIssuerType *int32 `json:"InvoiceIssuerType,omitempty" xml:"InvoiceIssuerType,omitempty"`
	// The payment time limit, in minutes.
	//
	// example:
	//
	// 20
	PaymentLimitMinutes *int32 `json:"PaymentLimitMinutes,omitempty" xml:"PaymentLimitMinutes,omitempty"`
	// The product ID.
	//
	// example:
	//
	// 123456
	ProductId *string `json:"ProductId,omitempty" xml:"ProductId,omitempty"`
	// The product name.
	//
	// example:
	//
	// West Lake Boat Ride Adult Ticket
	ProductName *string `json:"ProductName,omitempty" xml:"ProductName,omitempty"`
	// The product refund rule.
	RefundRule *TicketPageQueryProductResponseBodyDataProductsRefundRule `json:"RefundRule,omitempty" xml:"RefundRule,omitempty" type:"Struct"`
	// The region.
	Region *TicketPageQueryProductResponseBodyDataProductsRegion `json:"Region,omitempty" xml:"Region,omitempty" type:"Struct"`
	// The ID of the scenic spot.
	//
	// example:
	//
	// 123456
	ScenicId *int64 `json:"ScenicId,omitempty" xml:"ScenicId,omitempty"`
	// The store information.
	SellerAgent *TicketPageQueryProductResponseBodyDataProductsSellerAgent `json:"SellerAgent,omitempty" xml:"SellerAgent,omitempty" type:"Struct"`
	// The session information.
	Session *TicketPageQueryProductResponseBodyDataProductsSession `json:"Session,omitempty" xml:"Session,omitempty" type:"Struct"`
	// The settlement price calculation method. Valid values: 1: suggested retail price. 2: distribution price.
	//
	// example:
	//
	// 1
	SettlePriceCalculateType *int32 `json:"SettlePriceCalculateType,omitempty" xml:"SettlePriceCalculateType,omitempty"`
	// The chargeable item.
	Spu *TicketPageQueryProductResponseBodyDataProductsSpu `json:"Spu,omitempty" xml:"Spu,omitempty" type:"Struct"`
	// The ticket type.
	TicketKind *TicketPageQueryProductResponseBodyDataProductsTicketKind `json:"TicketKind,omitempty" xml:"TicketKind,omitempty" type:"Struct"`
	// The product use rules.
	UseRule *TicketPageQueryProductResponseBodyDataProductsUseRule `json:"UseRule,omitempty" xml:"UseRule,omitempty" type:"Struct"`
}

func (s TicketPageQueryProductResponseBodyDataProducts) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProducts) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetBookingType() *int32 {
	return s.BookingType
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetBuyRule() *TicketPageQueryProductResponseBodyDataProductsBuyRule {
	return s.BuyRule
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetCostIncludeRemark() *string {
	return s.CostIncludeRemark
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetDeliverGuaranteeMinutes() *int32 {
	return s.DeliverGuaranteeMinutes
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetDescription() *string {
	return s.Description
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetImages() []*string {
	return s.Images
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetInvoiceIssuerType() *int32 {
	return s.InvoiceIssuerType
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetPaymentLimitMinutes() *int32 {
	return s.PaymentLimitMinutes
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetProductId() *string {
	return s.ProductId
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetProductName() *string {
	return s.ProductName
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetRefundRule() *TicketPageQueryProductResponseBodyDataProductsRefundRule {
	return s.RefundRule
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetRegion() *TicketPageQueryProductResponseBodyDataProductsRegion {
	return s.Region
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetScenicId() *int64 {
	return s.ScenicId
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetSellerAgent() *TicketPageQueryProductResponseBodyDataProductsSellerAgent {
	return s.SellerAgent
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetSession() *TicketPageQueryProductResponseBodyDataProductsSession {
	return s.Session
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetSettlePriceCalculateType() *int32 {
	return s.SettlePriceCalculateType
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetSpu() *TicketPageQueryProductResponseBodyDataProductsSpu {
	return s.Spu
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetTicketKind() *TicketPageQueryProductResponseBodyDataProductsTicketKind {
	return s.TicketKind
}

func (s *TicketPageQueryProductResponseBodyDataProducts) GetUseRule() *TicketPageQueryProductResponseBodyDataProductsUseRule {
	return s.UseRule
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetBookingType(v int32) *TicketPageQueryProductResponseBodyDataProducts {
	s.BookingType = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetBuyRule(v *TicketPageQueryProductResponseBodyDataProductsBuyRule) *TicketPageQueryProductResponseBodyDataProducts {
	s.BuyRule = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetCostIncludeRemark(v string) *TicketPageQueryProductResponseBodyDataProducts {
	s.CostIncludeRemark = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetDeliverGuaranteeMinutes(v int32) *TicketPageQueryProductResponseBodyDataProducts {
	s.DeliverGuaranteeMinutes = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetDescription(v string) *TicketPageQueryProductResponseBodyDataProducts {
	s.Description = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetImages(v []*string) *TicketPageQueryProductResponseBodyDataProducts {
	s.Images = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetInvoiceIssuerType(v int32) *TicketPageQueryProductResponseBodyDataProducts {
	s.InvoiceIssuerType = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetPaymentLimitMinutes(v int32) *TicketPageQueryProductResponseBodyDataProducts {
	s.PaymentLimitMinutes = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetProductId(v string) *TicketPageQueryProductResponseBodyDataProducts {
	s.ProductId = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetProductName(v string) *TicketPageQueryProductResponseBodyDataProducts {
	s.ProductName = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetRefundRule(v *TicketPageQueryProductResponseBodyDataProductsRefundRule) *TicketPageQueryProductResponseBodyDataProducts {
	s.RefundRule = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetRegion(v *TicketPageQueryProductResponseBodyDataProductsRegion) *TicketPageQueryProductResponseBodyDataProducts {
	s.Region = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetScenicId(v int64) *TicketPageQueryProductResponseBodyDataProducts {
	s.ScenicId = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetSellerAgent(v *TicketPageQueryProductResponseBodyDataProductsSellerAgent) *TicketPageQueryProductResponseBodyDataProducts {
	s.SellerAgent = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetSession(v *TicketPageQueryProductResponseBodyDataProductsSession) *TicketPageQueryProductResponseBodyDataProducts {
	s.Session = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetSettlePriceCalculateType(v int32) *TicketPageQueryProductResponseBodyDataProducts {
	s.SettlePriceCalculateType = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetSpu(v *TicketPageQueryProductResponseBodyDataProductsSpu) *TicketPageQueryProductResponseBodyDataProducts {
	s.Spu = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetTicketKind(v *TicketPageQueryProductResponseBodyDataProductsTicketKind) *TicketPageQueryProductResponseBodyDataProducts {
	s.TicketKind = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) SetUseRule(v *TicketPageQueryProductResponseBodyDataProductsUseRule) *TicketPageQueryProductResponseBodyDataProducts {
	s.UseRule = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProducts) Validate() error {
	if s.BuyRule != nil {
		if err := s.BuyRule.Validate(); err != nil {
			return err
		}
	}
	if s.RefundRule != nil {
		if err := s.RefundRule.Validate(); err != nil {
			return err
		}
	}
	if s.Region != nil {
		if err := s.Region.Validate(); err != nil {
			return err
		}
	}
	if s.SellerAgent != nil {
		if err := s.SellerAgent.Validate(); err != nil {
			return err
		}
	}
	if s.Session != nil {
		if err := s.Session.Validate(); err != nil {
			return err
		}
	}
	if s.Spu != nil {
		if err := s.Spu.Validate(); err != nil {
			return err
		}
	}
	if s.TicketKind != nil {
		if err := s.TicketKind.Validate(); err != nil {
			return err
		}
	}
	if s.UseRule != nil {
		if err := s.UseRule.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TicketPageQueryProductResponseBodyDataProductsBuyRule struct {
	// The advance purchase time point rule.
	AheadBuyTimePointRule *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule `json:"AheadBuyTimePointRule,omitempty" xml:"AheadBuyTimePointRule,omitempty" type:"Struct"`
	// The contact rule.
	ContactRule *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRule `json:"ContactRule,omitempty" xml:"ContactRule,omitempty" type:"Struct"`
	// The cross-order purchase quantity limit rules.
	CrossOrderBuyQuantityLimitRules []*TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules `json:"CrossOrderBuyQuantityLimitRules,omitempty" xml:"CrossOrderBuyQuantityLimitRules,omitempty" type:"Repeated"`
	// The per-order purchase quantity limit rule.
	PerOrderBuyQuantityLimitRule *TicketPageQueryProductResponseBodyDataProductsBuyRulePerOrderBuyQuantityLimitRule `json:"PerOrderBuyQuantityLimitRule,omitempty" xml:"PerOrderBuyQuantityLimitRule,omitempty" type:"Struct"`
	// The traveler rule.
	TravelerRule *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule `json:"TravelerRule,omitempty" xml:"TravelerRule,omitempty" type:"Struct"`
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRule) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRule) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRule) GetAheadBuyTimePointRule() *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule {
	return s.AheadBuyTimePointRule
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRule) GetContactRule() *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRule {
	return s.ContactRule
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRule) GetCrossOrderBuyQuantityLimitRules() []*TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules {
	return s.CrossOrderBuyQuantityLimitRules
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRule) GetPerOrderBuyQuantityLimitRule() *TicketPageQueryProductResponseBodyDataProductsBuyRulePerOrderBuyQuantityLimitRule {
	return s.PerOrderBuyQuantityLimitRule
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRule) GetTravelerRule() *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule {
	return s.TravelerRule
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRule) SetAheadBuyTimePointRule(v *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule) *TicketPageQueryProductResponseBodyDataProductsBuyRule {
	s.AheadBuyTimePointRule = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRule) SetContactRule(v *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRule) *TicketPageQueryProductResponseBodyDataProductsBuyRule {
	s.ContactRule = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRule) SetCrossOrderBuyQuantityLimitRules(v []*TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules) *TicketPageQueryProductResponseBodyDataProductsBuyRule {
	s.CrossOrderBuyQuantityLimitRules = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRule) SetPerOrderBuyQuantityLimitRule(v *TicketPageQueryProductResponseBodyDataProductsBuyRulePerOrderBuyQuantityLimitRule) *TicketPageQueryProductResponseBodyDataProductsBuyRule {
	s.PerOrderBuyQuantityLimitRule = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRule) SetTravelerRule(v *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule) *TicketPageQueryProductResponseBodyDataProductsBuyRule {
	s.TravelerRule = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRule) Validate() error {
	if s.AheadBuyTimePointRule != nil {
		if err := s.AheadBuyTimePointRule.Validate(); err != nil {
			return err
		}
	}
	if s.ContactRule != nil {
		if err := s.ContactRule.Validate(); err != nil {
			return err
		}
	}
	if s.CrossOrderBuyQuantityLimitRules != nil {
		for _, item := range s.CrossOrderBuyQuantityLimitRules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PerOrderBuyQuantityLimitRule != nil {
		if err := s.PerOrderBuyQuantityLimitRule.Validate(); err != nil {
			return err
		}
	}
	if s.TravelerRule != nil {
		if err := s.TravelerRule.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule struct {
	// The anchor type. Valid values:
	//
	// - 1: fixed time
	//
	// - 2: selected travel date
	//
	// - 3: ticket issuance time
	//
	// - 4: expiration date
	//
	// example:
	//
	// 1
	Anchor *int32 `json:"Anchor,omitempty" xml:"Anchor,omitempty"`
	// The fixed time. Required when anchor=1. Format: yyyy-MM-dd.
	//
	// example:
	//
	// 2026-01-01
	FixedTime *string `json:"FixedTime,omitempty" xml:"FixedTime,omitempty"`
	// The time of day corresponding to the offset day, in HH:MM format.
	//
	// example:
	//
	// 18:00
	OffsetDayOfTime *string `json:"OffsetDayOfTime,omitempty" xml:"OffsetDayOfTime,omitempty"`
	// The offset unit. An empty value indicates no offset. Valid values:
	//
	// - 1: days
	//
	// - 2: hours
	//
	// - 3: minutes
	//
	// example:
	//
	// 1
	OffsetUnit *int32 `json:"OffsetUnit,omitempty" xml:"OffsetUnit,omitempty"`
	// The offset value.
	//
	// example:
	//
	// 1
	OffsetValue *int32 `json:"OffsetValue,omitempty" xml:"OffsetValue,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule) GetAnchor() *int32 {
	return s.Anchor
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule) GetFixedTime() *string {
	return s.FixedTime
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule) GetOffsetDayOfTime() *string {
	return s.OffsetDayOfTime
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule) GetOffsetUnit() *int32 {
	return s.OffsetUnit
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule) GetOffsetValue() *int32 {
	return s.OffsetValue
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule) SetAnchor(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule {
	s.Anchor = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule) SetFixedTime(v string) *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule {
	s.FixedTime = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule) SetOffsetDayOfTime(v string) *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule {
	s.OffsetDayOfTime = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule) SetOffsetUnit(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule {
	s.OffsetUnit = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule) SetOffsetValue(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule {
	s.OffsetValue = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleAheadBuyTimePointRule) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRule struct {
	// The contact field rule.
	ContactFieldRule *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule `json:"ContactFieldRule,omitempty" xml:"ContactFieldRule,omitempty" type:"Struct"`
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRule) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRule) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRule) GetContactFieldRule() *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule {
	return s.ContactFieldRule
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRule) SetContactFieldRule(v *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRule {
	s.ContactFieldRule = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRule) Validate() error {
	if s.ContactFieldRule != nil {
		if err := s.ContactFieldRule.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule struct {
	// Specifies whether a certificate is required.
	//
	// example:
	//
	// true
	Certificate *bool `json:"Certificate,omitempty" xml:"Certificate,omitempty"`
	// The supported certificate types. Valid values:
	//
	// - 1: national ID card
	//
	// - 2: passport
	//
	// - 3: student ID card
	//
	// - 4: military ID card
	//
	// - 5: home return permit
	//
	// - 6: Taiwan compatriot permit
	//
	// - 7: Hong Kong and Macao travel permit
	//
	// - 8: international seafarer\"s certificate
	//
	// - 9: permanent residence permit for foreigners
	//
	// - 10: police officer ID card
	//
	// - 11: soldier ID card
	//
	// - 12: Taiwan travel permit
	//
	// - 13: Taiwan entry permit
	//
	// - 14: household register
	//
	// - 15: birth certificate
	//
	// - 16: driver\"s license
	//
	// - 17: Hong Kong and Macao resident permit
	//
	// - 18: Taiwan resident permit
	//
	// - 1000: other
	//
	// example:
	//
	// [1, 2]
	CertificateTypes []*int32 `json:"CertificateTypes,omitempty" xml:"CertificateTypes,omitempty" type:"Repeated"`
	// Specifies whether the international dialing code is required.
	//
	// example:
	//
	// true
	DialingCode *bool `json:"DialingCode,omitempty" xml:"DialingCode,omitempty"`
	// Specifies whether the email address is required.
	//
	// example:
	//
	// false
	Email *bool `json:"Email,omitempty" xml:"Email,omitempty"`
	// Specifies whether the last name (English) is required.
	//
	// example:
	//
	// false
	FirstName *bool `json:"FirstName,omitempty" xml:"FirstName,omitempty"`
	// Specifies whether the first name (English) is required.
	//
	// example:
	//
	// false
	LastName *bool `json:"LastName,omitempty" xml:"LastName,omitempty"`
	// Specifies whether the mobile number is required.
	//
	// example:
	//
	// true
	Mobile *bool `json:"Mobile,omitempty" xml:"Mobile,omitempty"`
	// Specifies whether the name is required.
	//
	// example:
	//
	// true
	Name *bool `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) GetCertificate() *bool {
	return s.Certificate
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) GetCertificateTypes() []*int32 {
	return s.CertificateTypes
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) GetDialingCode() *bool {
	return s.DialingCode
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) GetEmail() *bool {
	return s.Email
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) GetFirstName() *bool {
	return s.FirstName
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) GetLastName() *bool {
	return s.LastName
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) GetMobile() *bool {
	return s.Mobile
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) GetName() *bool {
	return s.Name
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) SetCertificate(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule {
	s.Certificate = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) SetCertificateTypes(v []*int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule {
	s.CertificateTypes = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) SetDialingCode(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule {
	s.DialingCode = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) SetEmail(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule {
	s.Email = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) SetFirstName(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule {
	s.FirstName = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) SetLastName(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule {
	s.LastName = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) SetMobile(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule {
	s.Mobile = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) SetName(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule {
	s.Name = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleContactRuleContactFieldRule) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules struct {
	// The limit day type. Valid values: 1: order date. 2: travel date.
	//
	// example:
	//
	// 1
	LimitDayType *int32 `json:"LimitDayType,omitempty" xml:"LimitDayType,omitempty"`
	// The number of days for the purchase limit. This field is required when the limit period is set to custom number of days.
	//
	// example:
	//
	// 7
	LimitDays *int32 `json:"LimitDays,omitempty" xml:"LimitDays,omitempty"`
	// The purchase limit period. Valid values: 1: current day. 2: current week. 3: current month. 4: current quarter. 5: current year. 6: custom number of days.
	//
	// example:
	//
	// 1
	LimitPeriod *int32 `json:"LimitPeriod,omitempty" xml:"LimitPeriod,omitempty"`
	// The limit quantity type. Valid values: 1: number of orders. 2: number of units.
	//
	// example:
	//
	// 1
	LimitQuantityType *int32 `json:"LimitQuantityType,omitempty" xml:"LimitQuantityType,omitempty"`
	// The limit type. Valid values: 1: ID card. 2: phone number.
	//
	// example:
	//
	// 1
	LimitType *int32 `json:"LimitType,omitempty" xml:"LimitType,omitempty"`
	// The maximum purchase quantity.
	//
	// example:
	//
	// 5
	MaxBuyQuantity *int32 `json:"MaxBuyQuantity,omitempty" xml:"MaxBuyQuantity,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules) GetLimitDayType() *int32 {
	return s.LimitDayType
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules) GetLimitDays() *int32 {
	return s.LimitDays
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules) GetLimitPeriod() *int32 {
	return s.LimitPeriod
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules) GetLimitQuantityType() *int32 {
	return s.LimitQuantityType
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules) GetLimitType() *int32 {
	return s.LimitType
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules) GetMaxBuyQuantity() *int32 {
	return s.MaxBuyQuantity
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules) SetLimitDayType(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules {
	s.LimitDayType = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules) SetLimitDays(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules {
	s.LimitDays = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules) SetLimitPeriod(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules {
	s.LimitPeriod = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules) SetLimitQuantityType(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules {
	s.LimitQuantityType = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules) SetLimitType(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules {
	s.LimitType = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules) SetMaxBuyQuantity(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules {
	s.MaxBuyQuantity = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleCrossOrderBuyQuantityLimitRules) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsBuyRulePerOrderBuyQuantityLimitRule struct {
	// The maximum purchase quantity.
	//
	// example:
	//
	// 10
	MaxBuyQuantity *int32 `json:"MaxBuyQuantity,omitempty" xml:"MaxBuyQuantity,omitempty"`
	// The minimum purchase quantity.
	//
	// example:
	//
	// 1
	MinBuyQuantity *int32 `json:"MinBuyQuantity,omitempty" xml:"MinBuyQuantity,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRulePerOrderBuyQuantityLimitRule) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRulePerOrderBuyQuantityLimitRule) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRulePerOrderBuyQuantityLimitRule) GetMaxBuyQuantity() *int32 {
	return s.MaxBuyQuantity
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRulePerOrderBuyQuantityLimitRule) GetMinBuyQuantity() *int32 {
	return s.MinBuyQuantity
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRulePerOrderBuyQuantityLimitRule) SetMaxBuyQuantity(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRulePerOrderBuyQuantityLimitRule {
	s.MaxBuyQuantity = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRulePerOrderBuyQuantityLimitRule) SetMinBuyQuantity(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRulePerOrderBuyQuantityLimitRule {
	s.MinBuyQuantity = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRulePerOrderBuyQuantityLimitRule) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule struct {
	// The crowd limit rules.
	CrowdLimitRules []*TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules `json:"CrowdLimitRules,omitempty" xml:"CrowdLimitRules,omitempty" type:"Repeated"`
	// The crowd quantity limits.
	CrowdQuantityLimits []*TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdQuantityLimits `json:"CrowdQuantityLimits,omitempty" xml:"CrowdQuantityLimits,omitempty" type:"Repeated"`
	// Specifies whether traveler information is required.
	//
	// example:
	//
	// true
	NeedFillTraveler *bool `json:"NeedFillTraveler,omitempty" xml:"NeedFillTraveler,omitempty"`
	// The traveler field rule.
	TravelerFieldRule *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule `json:"TravelerFieldRule,omitempty" xml:"TravelerFieldRule,omitempty" type:"Struct"`
	// The dimension for filling in traveler information. Valid values:
	//
	// - 1: order level
	//
	// - 2: unit level
	//
	// example:
	//
	// 2
	TravelerFillDimension *int32 `json:"TravelerFillDimension,omitempty" xml:"TravelerFillDimension,omitempty"`
	// The number of travelers.
	//
	// example:
	//
	// 3
	TravelerQuantity *int32 `json:"TravelerQuantity,omitempty" xml:"TravelerQuantity,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule) GetCrowdLimitRules() []*TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules {
	return s.CrowdLimitRules
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule) GetCrowdQuantityLimits() []*TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdQuantityLimits {
	return s.CrowdQuantityLimits
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule) GetNeedFillTraveler() *bool {
	return s.NeedFillTraveler
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule) GetTravelerFieldRule() *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule {
	return s.TravelerFieldRule
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule) GetTravelerFillDimension() *int32 {
	return s.TravelerFillDimension
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule) GetTravelerQuantity() *int32 {
	return s.TravelerQuantity
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule) SetCrowdLimitRules(v []*TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule {
	s.CrowdLimitRules = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule) SetCrowdQuantityLimits(v []*TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdQuantityLimits) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule {
	s.CrowdQuantityLimits = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule) SetNeedFillTraveler(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule {
	s.NeedFillTraveler = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule) SetTravelerFieldRule(v *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule {
	s.TravelerFieldRule = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule) SetTravelerFillDimension(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule {
	s.TravelerFillDimension = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule) SetTravelerQuantity(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule {
	s.TravelerQuantity = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRule) Validate() error {
	if s.CrowdLimitRules != nil {
		for _, item := range s.CrowdLimitRules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.CrowdQuantityLimits != nil {
		for _, item := range s.CrowdQuantityLimits {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TravelerFieldRule != nil {
		if err := s.TravelerFieldRule.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules struct {
	// The age reference time type. Valid values:
	//
	// - 1: order date
	//
	// - 2: travel date
	//
	// example:
	//
	// 2
	AgeBaseTimeType *int32 `json:"AgeBaseTimeType,omitempty" xml:"AgeBaseTimeType,omitempty"`
	// The age calculation method. Valid values:
	//
	// - 1: by birthday
	//
	// - 2: by year
	//
	// example:
	//
	// 1
	AgeCalculateType *int32 `json:"AgeCalculateType,omitempty" xml:"AgeCalculateType,omitempty"`
	// The maximum age of the restriction range. A null value indicates no limit.
	//
	// example:
	//
	// 65
	AgeMax *int32 `json:"AgeMax,omitempty" xml:"AgeMax,omitempty"`
	// The minimum age of the restriction range. A null value indicates no limit.
	//
	// example:
	//
	// 18
	AgeMin *int32 `json:"AgeMin,omitempty" xml:"AgeMin,omitempty"`
	// The crowd name.
	//
	// example:
	//
	// Adult Ticket
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules) GetAgeBaseTimeType() *int32 {
	return s.AgeBaseTimeType
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules) GetAgeCalculateType() *int32 {
	return s.AgeCalculateType
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules) GetAgeMax() *int32 {
	return s.AgeMax
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules) GetAgeMin() *int32 {
	return s.AgeMin
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules) GetName() *string {
	return s.Name
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules) SetAgeBaseTimeType(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules {
	s.AgeBaseTimeType = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules) SetAgeCalculateType(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules {
	s.AgeCalculateType = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules) SetAgeMax(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules {
	s.AgeMax = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules) SetAgeMin(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules {
	s.AgeMin = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules) SetName(v string) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules {
	s.Name = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdLimitRules) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdQuantityLimits struct {
	// The crowd name.
	//
	// example:
	//
	// Adult Ticket
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The crowd quantity limits.
	//
	// example:
	//
	// 2
	Quantity *int32 `json:"Quantity,omitempty" xml:"Quantity,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdQuantityLimits) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdQuantityLimits) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdQuantityLimits) GetName() *string {
	return s.Name
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdQuantityLimits) GetQuantity() *int32 {
	return s.Quantity
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdQuantityLimits) SetName(v string) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdQuantityLimits {
	s.Name = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdQuantityLimits) SetQuantity(v int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdQuantityLimits {
	s.Quantity = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleCrowdQuantityLimits) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule struct {
	// Specifies whether the traveler\"s date of birth is required.
	//
	// example:
	//
	// false
	Birthday *bool `json:"Birthday,omitempty" xml:"Birthday,omitempty"`
	// Specifies whether a certificate is required.
	//
	// example:
	//
	// true
	Certificate *bool `json:"Certificate,omitempty" xml:"Certificate,omitempty"`
	// The supported certificate types. Valid values:
	//
	// - 1: national ID card
	//
	// - 2: passport
	//
	// - 3: student ID card
	//
	// - 4: military ID card
	//
	// - 5: home return permit
	//
	// - 6: Taiwan compatriot permit
	//
	// - 7: Hong Kong and Macao travel permit
	//
	// - 8: international seafarer\"s certificate
	//
	// - 9: permanent residence permit for foreigners
	//
	// - 10: police officer ID card
	//
	// - 11: soldier ID card
	//
	// - 12: Taiwan travel permit
	//
	// - 13: Taiwan entry permit
	//
	// - 14: household register
	//
	// - 15: birth certificate
	//
	// - 16: driver\"s license
	//
	// - 17: Hong Kong and Macao resident permit
	//
	// - 18: Taiwan resident permit
	//
	// - 1000: other
	//
	// example:
	//
	// [1, 2]
	CertificateTypes []*int32 `json:"CertificateTypes,omitempty" xml:"CertificateTypes,omitempty" type:"Repeated"`
	// Specifies whether the international dialing code is required.
	//
	// example:
	//
	// true
	DialingCode *bool `json:"DialingCode,omitempty" xml:"DialingCode,omitempty"`
	// Specifies whether the traveler\"s email address is required.
	//
	// example:
	//
	// false
	Email *bool `json:"Email,omitempty" xml:"Email,omitempty"`
	// Specifies whether the traveler\"s last name (English) is required.
	//
	// example:
	//
	// false
	FirstName *bool `json:"FirstName,omitempty" xml:"FirstName,omitempty"`
	// Specifies whether gender is required.
	//
	// example:
	//
	// false
	Gender *bool `json:"Gender,omitempty" xml:"Gender,omitempty"`
	// Specifies whether the traveler\"s first name (English) is required.
	//
	// example:
	//
	// false
	LastName *bool `json:"LastName,omitempty" xml:"LastName,omitempty"`
	// Specifies whether the traveler\"s mobile number is required.
	//
	// example:
	//
	// true
	Mobile *bool `json:"Mobile,omitempty" xml:"Mobile,omitempty"`
	// Specifies whether the traveler\"s name is required.
	//
	// example:
	//
	// true
	Name *bool `json:"Name,omitempty" xml:"Name,omitempty"`
	// Specifies whether nationality is required.
	//
	// example:
	//
	// false
	Nationality *bool `json:"Nationality,omitempty" xml:"Nationality,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) GetBirthday() *bool {
	return s.Birthday
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) GetCertificate() *bool {
	return s.Certificate
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) GetCertificateTypes() []*int32 {
	return s.CertificateTypes
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) GetDialingCode() *bool {
	return s.DialingCode
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) GetEmail() *bool {
	return s.Email
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) GetFirstName() *bool {
	return s.FirstName
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) GetGender() *bool {
	return s.Gender
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) GetLastName() *bool {
	return s.LastName
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) GetMobile() *bool {
	return s.Mobile
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) GetName() *bool {
	return s.Name
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) GetNationality() *bool {
	return s.Nationality
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) SetBirthday(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule {
	s.Birthday = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) SetCertificate(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule {
	s.Certificate = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) SetCertificateTypes(v []*int32) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule {
	s.CertificateTypes = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) SetDialingCode(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule {
	s.DialingCode = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) SetEmail(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule {
	s.Email = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) SetFirstName(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule {
	s.FirstName = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) SetGender(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule {
	s.Gender = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) SetLastName(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule {
	s.LastName = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) SetMobile(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule {
	s.Mobile = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) SetName(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule {
	s.Name = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) SetNationality(v bool) *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule {
	s.Nationality = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsBuyRuleTravelerRuleTravelerFieldRule) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsRefundRule struct {
	// The tiered refund rules.
	RefundStageRules []*TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules `json:"RefundStageRules,omitempty" xml:"RefundStageRules,omitempty" type:"Repeated"`
	// The refund type. Valid values: 1 (anytime refund), 2 (conditional refund), 3 (non-refundable).
	//
	// example:
	//
	// 2
	RefundType *int32 `json:"RefundType,omitempty" xml:"RefundType,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsRefundRule) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsRefundRule) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRule) GetRefundStageRules() []*TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules {
	return s.RefundStageRules
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRule) GetRefundType() *int32 {
	return s.RefundType
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRule) SetRefundStageRules(v []*TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules) *TicketPageQueryProductResponseBodyDataProductsRefundRule {
	s.RefundStageRules = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRule) SetRefundType(v int32) *TicketPageQueryProductResponseBodyDataProductsRefundRule {
	s.RefundType = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRule) Validate() error {
	if s.RefundStageRules != nil {
		for _, item := range s.RefundStageRules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules struct {
	// The service fee value. The meaning is determined by feeType:
	//
	// example:
	//
	// 0.2056
	Fee *float64 `json:"Fee,omitempty" xml:"Fee,omitempty"`
	// The billing basis. Valid values: 1 (per ticket), 2 (per order).
	//
	// example:
	//
	// 1
	FeeBase *int32 `json:"FeeBase,omitempty" xml:"FeeBase,omitempty"`
	// The refund service fee type. Valid values: 1 (percentage), 2 (fixed amount).
	//
	// example:
	//
	// 1
	FeeType *int32 `json:"FeeType,omitempty" xml:"FeeType,omitempty"`
	// The tier start time. A null value means no restriction.
	From *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom `json:"From,omitempty" xml:"From,omitempty" type:"Struct"`
	// The tier end time. A null value means no restriction.
	To *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo `json:"To,omitempty" xml:"To,omitempty" type:"Struct"`
}

func (s TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules) GetFee() *float64 {
	return s.Fee
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules) GetFeeBase() *int32 {
	return s.FeeBase
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules) GetFeeType() *int32 {
	return s.FeeType
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules) GetFrom() *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom {
	return s.From
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules) GetTo() *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo {
	return s.To
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules) SetFee(v float64) *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules {
	s.Fee = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules) SetFeeBase(v int32) *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules {
	s.FeeBase = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules) SetFeeType(v int32) *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules {
	s.FeeType = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules) SetFrom(v *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom) *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules {
	s.From = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules) SetTo(v *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo) *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules {
	s.To = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRules) Validate() error {
	if s.From != nil {
		if err := s.From.Validate(); err != nil {
			return err
		}
	}
	if s.To != nil {
		if err := s.To.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom struct {
	// The anchor type. Valid values:
	//
	// - 1: fixed time
	//
	// - 2: selected travel date
	//
	// - 3: ticket issuance time
	//
	// - 4: expiration date
	//
	// example:
	//
	// 1
	Anchor *int32 `json:"Anchor,omitempty" xml:"Anchor,omitempty"`
	// The fixed time. Required when anchor=1. Format: yyyy-MM-dd.
	//
	// example:
	//
	// 2026-01-01
	FixedTime *string `json:"FixedTime,omitempty" xml:"FixedTime,omitempty"`
	// The time of day corresponding to the offset day, in HH:MM format.
	//
	// example:
	//
	// 18:00
	OffsetDayOfTime *string `json:"OffsetDayOfTime,omitempty" xml:"OffsetDayOfTime,omitempty"`
	// The offset unit. An empty value indicates no offset. Valid values:
	//
	// - 1: days
	//
	// - 2: hours
	//
	// - 3: minutes
	//
	// example:
	//
	// 1
	OffsetUnit *int32 `json:"OffsetUnit,omitempty" xml:"OffsetUnit,omitempty"`
	// The offset value.
	//
	// example:
	//
	// 1
	OffsetValue *int32 `json:"OffsetValue,omitempty" xml:"OffsetValue,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom) GetAnchor() *int32 {
	return s.Anchor
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom) GetFixedTime() *string {
	return s.FixedTime
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom) GetOffsetDayOfTime() *string {
	return s.OffsetDayOfTime
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom) GetOffsetUnit() *int32 {
	return s.OffsetUnit
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom) GetOffsetValue() *int32 {
	return s.OffsetValue
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom) SetAnchor(v int32) *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom {
	s.Anchor = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom) SetFixedTime(v string) *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom {
	s.FixedTime = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom) SetOffsetDayOfTime(v string) *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom {
	s.OffsetDayOfTime = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom) SetOffsetUnit(v int32) *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom {
	s.OffsetUnit = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom) SetOffsetValue(v int32) *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom {
	s.OffsetValue = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesFrom) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo struct {
	// The anchor type. Valid values:
	//
	// - 1: fixed time
	//
	// - 2: selected travel date
	//
	// - 3: ticket issuance time
	//
	// - 4: expiration date
	//
	// example:
	//
	// 1
	Anchor *int32 `json:"Anchor,omitempty" xml:"Anchor,omitempty"`
	// The fixed time. Required when anchor=1. Format: yyyy-MM-dd.
	//
	// example:
	//
	// 2026-01-01
	FixedTime *string `json:"FixedTime,omitempty" xml:"FixedTime,omitempty"`
	// The time of day corresponding to the offset day, in HH:MM format.
	//
	// example:
	//
	// 18:00
	OffsetDayOfTime *string `json:"OffsetDayOfTime,omitempty" xml:"OffsetDayOfTime,omitempty"`
	// The offset unit. An empty value indicates no offset. Valid values:
	//
	// - 1: days
	//
	// - 2: hours
	//
	// - 3: minutes
	//
	// example:
	//
	// 1
	OffsetUnit *int32 `json:"OffsetUnit,omitempty" xml:"OffsetUnit,omitempty"`
	// The offset value.
	//
	// example:
	//
	// 1
	OffsetValue *int32 `json:"OffsetValue,omitempty" xml:"OffsetValue,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo) GetAnchor() *int32 {
	return s.Anchor
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo) GetFixedTime() *string {
	return s.FixedTime
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo) GetOffsetDayOfTime() *string {
	return s.OffsetDayOfTime
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo) GetOffsetUnit() *int32 {
	return s.OffsetUnit
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo) GetOffsetValue() *int32 {
	return s.OffsetValue
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo) SetAnchor(v int32) *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo {
	s.Anchor = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo) SetFixedTime(v string) *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo {
	s.FixedTime = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo) SetOffsetDayOfTime(v string) *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo {
	s.OffsetDayOfTime = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo) SetOffsetUnit(v int32) *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo {
	s.OffsetUnit = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo) SetOffsetValue(v int32) *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo {
	s.OffsetValue = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRefundRuleRefundStageRulesTo) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsRegion struct {
	// The region name.
	//
	// example:
	//
	// General Area
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsRegion) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsRegion) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsRegion) GetName() *string {
	return s.Name
}

func (s *TicketPageQueryProductResponseBodyDataProductsRegion) SetName(v string) *TicketPageQueryProductResponseBodyDataProductsRegion {
	s.Name = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsRegion) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsSellerAgent struct {
	// The store name.
	//
	// example:
	//
	// Fliggy Scenic Spots & Theme Parks Flagship Store
	AgentName *string `json:"AgentName,omitempty" xml:"AgentName,omitempty"`
	// The store type. Valid values: 1 (self-operated), 2 (official flagship), 3 (third-party). A null value means the type is not specified.
	//
	// example:
	//
	// 1
	AgentType *int32 `json:"AgentType,omitempty" xml:"AgentType,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsSellerAgent) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsSellerAgent) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsSellerAgent) GetAgentName() *string {
	return s.AgentName
}

func (s *TicketPageQueryProductResponseBodyDataProductsSellerAgent) GetAgentType() *int32 {
	return s.AgentType
}

func (s *TicketPageQueryProductResponseBodyDataProductsSellerAgent) SetAgentName(v string) *TicketPageQueryProductResponseBodyDataProductsSellerAgent {
	s.AgentName = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsSellerAgent) SetAgentType(v int32) *TicketPageQueryProductResponseBodyDataProductsSellerAgent {
	s.AgentType = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsSellerAgent) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsSession struct {
	// The session end time.
	//
	// example:
	//
	// 12:00
	SessionEndTime *string `json:"SessionEndTime,omitempty" xml:"SessionEndTime,omitempty"`
	// The session name.
	//
	// example:
	//
	// 08:00-12:00
	SessionName *string `json:"SessionName,omitempty" xml:"SessionName,omitempty"`
	// The session start time.
	//
	// example:
	//
	// 08:00
	SessionStartTime *string `json:"SessionStartTime,omitempty" xml:"SessionStartTime,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsSession) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsSession) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsSession) GetSessionEndTime() *string {
	return s.SessionEndTime
}

func (s *TicketPageQueryProductResponseBodyDataProductsSession) GetSessionName() *string {
	return s.SessionName
}

func (s *TicketPageQueryProductResponseBodyDataProductsSession) GetSessionStartTime() *string {
	return s.SessionStartTime
}

func (s *TicketPageQueryProductResponseBodyDataProductsSession) SetSessionEndTime(v string) *TicketPageQueryProductResponseBodyDataProductsSession {
	s.SessionEndTime = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsSession) SetSessionName(v string) *TicketPageQueryProductResponseBodyDataProductsSession {
	s.SessionName = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsSession) SetSessionStartTime(v string) *TicketPageQueryProductResponseBodyDataProductsSession {
	s.SessionStartTime = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsSession) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsSpu struct {
	// The primary type name.
	//
	// example:
	//
	// Admission Ticket
	PrimaryTypeName *string `json:"PrimaryTypeName,omitempty" xml:"PrimaryTypeName,omitempty"`
	// The reservation details.
	//
	// example:
	//
	// Ticket-level calendar details
	ReserveDetail *string `json:"ReserveDetail,omitempty" xml:"ReserveDetail,omitempty"`
	// The reservation title.
	//
	// example:
	//
	// Ticket-level calendar description
	ReserveTitle *string `json:"ReserveTitle,omitempty" xml:"ReserveTitle,omitempty"`
	// The secondary type name.
	//
	// example:
	//
	// First Gate Ticket
	SecondaryTypeName *string `json:"SecondaryTypeName,omitempty" xml:"SecondaryTypeName,omitempty"`
	// The chargeable item ID.
	//
	// example:
	//
	// 3507
	SpuId *int64 `json:"SpuId,omitempty" xml:"SpuId,omitempty"`
	// The chargeable item name.
	//
	// example:
	//
	// 1-Day Pass
	SpuName *string `json:"SpuName,omitempty" xml:"SpuName,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsSpu) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsSpu) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsSpu) GetPrimaryTypeName() *string {
	return s.PrimaryTypeName
}

func (s *TicketPageQueryProductResponseBodyDataProductsSpu) GetReserveDetail() *string {
	return s.ReserveDetail
}

func (s *TicketPageQueryProductResponseBodyDataProductsSpu) GetReserveTitle() *string {
	return s.ReserveTitle
}

func (s *TicketPageQueryProductResponseBodyDataProductsSpu) GetSecondaryTypeName() *string {
	return s.SecondaryTypeName
}

func (s *TicketPageQueryProductResponseBodyDataProductsSpu) GetSpuId() *int64 {
	return s.SpuId
}

func (s *TicketPageQueryProductResponseBodyDataProductsSpu) GetSpuName() *string {
	return s.SpuName
}

func (s *TicketPageQueryProductResponseBodyDataProductsSpu) SetPrimaryTypeName(v string) *TicketPageQueryProductResponseBodyDataProductsSpu {
	s.PrimaryTypeName = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsSpu) SetReserveDetail(v string) *TicketPageQueryProductResponseBodyDataProductsSpu {
	s.ReserveDetail = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsSpu) SetReserveTitle(v string) *TicketPageQueryProductResponseBodyDataProductsSpu {
	s.ReserveTitle = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsSpu) SetSecondaryTypeName(v string) *TicketPageQueryProductResponseBodyDataProductsSpu {
	s.SecondaryTypeName = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsSpu) SetSpuId(v int64) *TicketPageQueryProductResponseBodyDataProductsSpu {
	s.SpuId = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsSpu) SetSpuName(v string) *TicketPageQueryProductResponseBodyDataProductsSpu {
	s.SpuName = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsSpu) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsTicketKind struct {
	// The description.
	//
	// example:
	//
	// Applicable to visitors aged 18 (inclusive) to 59 (inclusive)
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ticket type ID.
	//
	// example:
	//
	// 60484007
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ticket type name.
	//
	// example:
	//
	// Adult Ticket
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsTicketKind) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsTicketKind) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsTicketKind) GetDescription() *string {
	return s.Description
}

func (s *TicketPageQueryProductResponseBodyDataProductsTicketKind) GetId() *int64 {
	return s.Id
}

func (s *TicketPageQueryProductResponseBodyDataProductsTicketKind) GetName() *string {
	return s.Name
}

func (s *TicketPageQueryProductResponseBodyDataProductsTicketKind) SetDescription(v string) *TicketPageQueryProductResponseBodyDataProductsTicketKind {
	s.Description = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsTicketKind) SetId(v int64) *TicketPageQueryProductResponseBodyDataProductsTicketKind {
	s.Id = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsTicketKind) SetName(v string) *TicketPageQueryProductResponseBodyDataProductsTicketKind {
	s.Name = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsTicketKind) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsUseRule struct {
	// The effective period rule.
	EffectTimePointRule *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule `json:"EffectTimePointRule,omitempty" xml:"EffectTimePointRule,omitempty" type:"Struct"`
	// The entry address.
	//
	// example:
	//
	// Main entrance of the scenic area
	EntryAddress *string `json:"EntryAddress,omitempty" xml:"EntryAddress,omitempty"`
	// The park entry instructions.
	//
	// example:
	//
	// Please visit the manual service counter next to the ticket office at Hong Kong Disneyland Resort at least 2 hours before entry to collect and reserve your tickets. Service hours: 10:00 AM to 8:30 PM
	EntryRemark *string `json:"EntryRemark,omitempty" xml:"EntryRemark,omitempty"`
	// The entry time periods.
	EntryTimePeriods []*TicketPageQueryProductResponseBodyDataProductsUseRuleEntryTimePeriods `json:"EntryTimePeriods,omitempty" xml:"EntryTimePeriods,omitempty" type:"Repeated"`
	// The entry type. Valid values: 1: ticket collection entry. 2: voucher entry.
	//
	// example:
	//
	// 1
	EntryType *int32 `json:"EntryType,omitempty" xml:"EntryType,omitempty"`
	// The voucher entry rules.
	EntryWithVoucherRule *TicketPageQueryProductResponseBodyDataProductsUseRuleEntryWithVoucherRule `json:"EntryWithVoucherRule,omitempty" xml:"EntryWithVoucherRule,omitempty" type:"Struct"`
	// Specifies whether group assembly is required for park entry.
	//
	// example:
	//
	// true
	NeedAssemble *bool `json:"NeedAssemble,omitempty" xml:"NeedAssemble,omitempty"`
	// Specifies whether advance reservation is required for park entry.
	//
	// example:
	//
	// true
	NeedPrebook *bool `json:"NeedPrebook,omitempty" xml:"NeedPrebook,omitempty"`
	// Other precautions.
	//
	// example:
	//
	// Bring a valid ID document
	OtherNote *string `json:"OtherNote,omitempty" xml:"OtherNote,omitempty"`
	// The ticket collection rules.
	PickupsRule *TicketPageQueryProductResponseBodyDataProductsUseRulePickupsRule `json:"PickupsRule,omitempty" xml:"PickupsRule,omitempty" type:"Struct"`
	// The validity period rules.
	ValidityPeriodRule *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule `json:"ValidityPeriodRule,omitempty" xml:"ValidityPeriodRule,omitempty" type:"Struct"`
}

func (s TicketPageQueryProductResponseBodyDataProductsUseRule) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsUseRule) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) GetEffectTimePointRule() *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule {
	return s.EffectTimePointRule
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) GetEntryAddress() *string {
	return s.EntryAddress
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) GetEntryRemark() *string {
	return s.EntryRemark
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) GetEntryTimePeriods() []*TicketPageQueryProductResponseBodyDataProductsUseRuleEntryTimePeriods {
	return s.EntryTimePeriods
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) GetEntryType() *int32 {
	return s.EntryType
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) GetEntryWithVoucherRule() *TicketPageQueryProductResponseBodyDataProductsUseRuleEntryWithVoucherRule {
	return s.EntryWithVoucherRule
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) GetNeedAssemble() *bool {
	return s.NeedAssemble
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) GetNeedPrebook() *bool {
	return s.NeedPrebook
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) GetOtherNote() *string {
	return s.OtherNote
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) GetPickupsRule() *TicketPageQueryProductResponseBodyDataProductsUseRulePickupsRule {
	return s.PickupsRule
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) GetValidityPeriodRule() *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule {
	return s.ValidityPeriodRule
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) SetEffectTimePointRule(v *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule) *TicketPageQueryProductResponseBodyDataProductsUseRule {
	s.EffectTimePointRule = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) SetEntryAddress(v string) *TicketPageQueryProductResponseBodyDataProductsUseRule {
	s.EntryAddress = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) SetEntryRemark(v string) *TicketPageQueryProductResponseBodyDataProductsUseRule {
	s.EntryRemark = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) SetEntryTimePeriods(v []*TicketPageQueryProductResponseBodyDataProductsUseRuleEntryTimePeriods) *TicketPageQueryProductResponseBodyDataProductsUseRule {
	s.EntryTimePeriods = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) SetEntryType(v int32) *TicketPageQueryProductResponseBodyDataProductsUseRule {
	s.EntryType = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) SetEntryWithVoucherRule(v *TicketPageQueryProductResponseBodyDataProductsUseRuleEntryWithVoucherRule) *TicketPageQueryProductResponseBodyDataProductsUseRule {
	s.EntryWithVoucherRule = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) SetNeedAssemble(v bool) *TicketPageQueryProductResponseBodyDataProductsUseRule {
	s.NeedAssemble = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) SetNeedPrebook(v bool) *TicketPageQueryProductResponseBodyDataProductsUseRule {
	s.NeedPrebook = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) SetOtherNote(v string) *TicketPageQueryProductResponseBodyDataProductsUseRule {
	s.OtherNote = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) SetPickupsRule(v *TicketPageQueryProductResponseBodyDataProductsUseRulePickupsRule) *TicketPageQueryProductResponseBodyDataProductsUseRule {
	s.PickupsRule = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) SetValidityPeriodRule(v *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule) *TicketPageQueryProductResponseBodyDataProductsUseRule {
	s.ValidityPeriodRule = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRule) Validate() error {
	if s.EffectTimePointRule != nil {
		if err := s.EffectTimePointRule.Validate(); err != nil {
			return err
		}
	}
	if s.EntryTimePeriods != nil {
		for _, item := range s.EntryTimePeriods {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.EntryWithVoucherRule != nil {
		if err := s.EntryWithVoucherRule.Validate(); err != nil {
			return err
		}
	}
	if s.PickupsRule != nil {
		if err := s.PickupsRule.Validate(); err != nil {
			return err
		}
	}
	if s.ValidityPeriodRule != nil {
		if err := s.ValidityPeriodRule.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule struct {
	// The anchor type. Valid values:
	//
	// - 1: fixed time
	//
	// - 2: selected travel date
	//
	// - 3: ticket issuance time
	//
	// - 4: expiration date
	//
	// example:
	//
	// 1
	Anchor *int32 `json:"Anchor,omitempty" xml:"Anchor,omitempty"`
	// The fixed time. Required when anchor=1. Format: yyyy-MM-dd.
	//
	// example:
	//
	// 2026-01-01
	FixedTime *string `json:"FixedTime,omitempty" xml:"FixedTime,omitempty"`
	// The time of day corresponding to the offset day, in HH:MM format.
	//
	// example:
	//
	// 18:00
	OffsetDayOfTime *string `json:"OffsetDayOfTime,omitempty" xml:"OffsetDayOfTime,omitempty"`
	// The offset unit. An empty value indicates no offset. Valid values:
	//
	// - 1: days
	//
	// - 2: hours
	//
	// - 3: minutes
	//
	// example:
	//
	// 1
	OffsetUnit *int32 `json:"OffsetUnit,omitempty" xml:"OffsetUnit,omitempty"`
	// The offset value.
	//
	// example:
	//
	// 1
	OffsetValue *int32 `json:"OffsetValue,omitempty" xml:"OffsetValue,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule) GetAnchor() *int32 {
	return s.Anchor
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule) GetFixedTime() *string {
	return s.FixedTime
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule) GetOffsetDayOfTime() *string {
	return s.OffsetDayOfTime
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule) GetOffsetUnit() *int32 {
	return s.OffsetUnit
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule) GetOffsetValue() *int32 {
	return s.OffsetValue
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule) SetAnchor(v int32) *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule {
	s.Anchor = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule) SetFixedTime(v string) *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule {
	s.FixedTime = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule) SetOffsetDayOfTime(v string) *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule {
	s.OffsetDayOfTime = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule) SetOffsetUnit(v int32) *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule {
	s.OffsetUnit = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule) SetOffsetValue(v int32) *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule {
	s.OffsetValue = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEffectTimePointRule) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsUseRuleEntryTimePeriods struct {
	// The start time.
	//
	// example:
	//
	// 08:00
	BeginTime *string `json:"BeginTime,omitempty" xml:"BeginTime,omitempty"`
	// The end time.
	//
	// example:
	//
	// 17:00
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsUseRuleEntryTimePeriods) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsUseRuleEntryTimePeriods) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEntryTimePeriods) GetBeginTime() *string {
	return s.BeginTime
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEntryTimePeriods) GetEndTime() *string {
	return s.EndTime
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEntryTimePeriods) SetBeginTime(v string) *TicketPageQueryProductResponseBodyDataProductsUseRuleEntryTimePeriods {
	s.BeginTime = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEntryTimePeriods) SetEndTime(v string) *TicketPageQueryProductResponseBodyDataProductsUseRuleEntryTimePeriods {
	s.EndTime = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEntryTimePeriods) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsUseRuleEntryWithVoucherRule struct {
	// The supplementary information for the voucher.
	//
	// example:
	//
	// Enter with QR code
	VoucherRemark *string `json:"VoucherRemark,omitempty" xml:"VoucherRemark,omitempty"`
	// The voucher types.
	//
	// example:
	//
	// [1]
	VoucherTypes []*int32 `json:"VoucherTypes,omitempty" xml:"VoucherTypes,omitempty" type:"Repeated"`
}

func (s TicketPageQueryProductResponseBodyDataProductsUseRuleEntryWithVoucherRule) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsUseRuleEntryWithVoucherRule) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEntryWithVoucherRule) GetVoucherRemark() *string {
	return s.VoucherRemark
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEntryWithVoucherRule) GetVoucherTypes() []*int32 {
	return s.VoucherTypes
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEntryWithVoucherRule) SetVoucherRemark(v string) *TicketPageQueryProductResponseBodyDataProductsUseRuleEntryWithVoucherRule {
	s.VoucherRemark = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEntryWithVoucherRule) SetVoucherTypes(v []*int32) *TicketPageQueryProductResponseBodyDataProductsUseRuleEntryWithVoucherRule {
	s.VoucherTypes = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleEntryWithVoucherRule) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsUseRulePickupsRule struct {
	// The list of ticket collection addresses.
	//
	// example:
	//
	// Scenic area visitor center
	PickupsAddress *string `json:"PickupsAddress,omitempty" xml:"PickupsAddress,omitempty"`
	// The supplementary information for the voucher.
	//
	// example:
	//
	// Collect ticket with SMS confirmation
	VoucherRemark *string `json:"VoucherRemark,omitempty" xml:"VoucherRemark,omitempty"`
	// The voucher types.
	//
	// example:
	//
	// [1]
	VoucherTypes []*int32 `json:"VoucherTypes,omitempty" xml:"VoucherTypes,omitempty" type:"Repeated"`
}

func (s TicketPageQueryProductResponseBodyDataProductsUseRulePickupsRule) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsUseRulePickupsRule) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRulePickupsRule) GetPickupsAddress() *string {
	return s.PickupsAddress
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRulePickupsRule) GetVoucherRemark() *string {
	return s.VoucherRemark
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRulePickupsRule) GetVoucherTypes() []*int32 {
	return s.VoucherTypes
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRulePickupsRule) SetPickupsAddress(v string) *TicketPageQueryProductResponseBodyDataProductsUseRulePickupsRule {
	s.PickupsAddress = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRulePickupsRule) SetVoucherRemark(v string) *TicketPageQueryProductResponseBodyDataProductsUseRulePickupsRule {
	s.VoucherRemark = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRulePickupsRule) SetVoucherTypes(v []*int32) *TicketPageQueryProductResponseBodyDataProductsUseRulePickupsRule {
	s.VoucherTypes = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRulePickupsRule) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule struct {
	// The available days per week. Valid values: 1 (Monday) through 7 (Sunday).
	//
	// example:
	//
	// [1, 2, 3, 4, 5, 6, 7]
	AvailableWeeks []*int32 `json:"AvailableWeeks,omitempty" xml:"AvailableWeeks,omitempty" type:"Repeated"`
	// The start of the validity period. An empty value indicates negative infinity.
	From *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom `json:"From,omitempty" xml:"From,omitempty" type:"Struct"`
	// The end of the validity period. An empty value indicates positive infinity.
	To *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo `json:"To,omitempty" xml:"To,omitempty" type:"Struct"`
	// The unavailable dates in yyyy-MM-dd format.
	//
	// example:
	//
	// ["2026-01-01"]
	UnavailableDates []*string `json:"UnavailableDates,omitempty" xml:"UnavailableDates,omitempty" type:"Repeated"`
}

func (s TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule) GetAvailableWeeks() []*int32 {
	return s.AvailableWeeks
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule) GetFrom() *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom {
	return s.From
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule) GetTo() *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo {
	return s.To
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule) GetUnavailableDates() []*string {
	return s.UnavailableDates
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule) SetAvailableWeeks(v []*int32) *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule {
	s.AvailableWeeks = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule) SetFrom(v *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom) *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule {
	s.From = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule) SetTo(v *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo) *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule {
	s.To = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule) SetUnavailableDates(v []*string) *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule {
	s.UnavailableDates = v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRule) Validate() error {
	if s.From != nil {
		if err := s.From.Validate(); err != nil {
			return err
		}
	}
	if s.To != nil {
		if err := s.To.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom struct {
	// The anchor type. Valid values:
	//
	// - 1: fixed time
	//
	// - 2: selected travel date
	//
	// - 3: ticket issuance time
	//
	// - 4: expiration date
	//
	// example:
	//
	// 1
	Anchor *int32 `json:"Anchor,omitempty" xml:"Anchor,omitempty"`
	// The fixed time. Required when anchor=1. Format: yyyy-MM-dd.
	//
	// example:
	//
	// 2026-01-01
	FixedTime *string `json:"FixedTime,omitempty" xml:"FixedTime,omitempty"`
	// The time of day corresponding to the offset day, in HH:MM format.
	//
	// example:
	//
	// 18:00
	OffsetDayOfTime *string `json:"OffsetDayOfTime,omitempty" xml:"OffsetDayOfTime,omitempty"`
	// The offset unit. An empty value indicates no offset. Valid values:
	//
	// - 1: days
	//
	// - 2: hours
	//
	// - 3: minutes
	//
	// example:
	//
	// 1
	OffsetUnit *int32 `json:"OffsetUnit,omitempty" xml:"OffsetUnit,omitempty"`
	// The offset value.
	//
	// example:
	//
	// 1
	OffsetValue *int32 `json:"OffsetValue,omitempty" xml:"OffsetValue,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom) GetAnchor() *int32 {
	return s.Anchor
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom) GetFixedTime() *string {
	return s.FixedTime
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom) GetOffsetDayOfTime() *string {
	return s.OffsetDayOfTime
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom) GetOffsetUnit() *int32 {
	return s.OffsetUnit
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom) GetOffsetValue() *int32 {
	return s.OffsetValue
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom) SetAnchor(v int32) *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom {
	s.Anchor = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom) SetFixedTime(v string) *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom {
	s.FixedTime = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom) SetOffsetDayOfTime(v string) *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom {
	s.OffsetDayOfTime = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom) SetOffsetUnit(v int32) *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom {
	s.OffsetUnit = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom) SetOffsetValue(v int32) *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom {
	s.OffsetValue = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleFrom) Validate() error {
	return dara.Validate(s)
}

type TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo struct {
	// The anchor type. Valid values:
	//
	// - 1: fixed time
	//
	// - 2: selected travel date
	//
	// - 3: ticket issuance time
	//
	// - 4: expiration date
	//
	// example:
	//
	// 1
	Anchor *int32 `json:"Anchor,omitempty" xml:"Anchor,omitempty"`
	// The fixed time. Required when anchor=1. Format: yyyy-MM-dd.
	//
	// example:
	//
	// 2026-01-01
	FixedTime *string `json:"FixedTime,omitempty" xml:"FixedTime,omitempty"`
	// The time of day corresponding to the offset day, in HH:MM format.
	//
	// example:
	//
	// 18:00
	OffsetDayOfTime *string `json:"OffsetDayOfTime,omitempty" xml:"OffsetDayOfTime,omitempty"`
	// The offset unit. An empty value indicates no offset. Valid values:
	//
	// - 1: days
	//
	// - 2: hours
	//
	// - 3: minutes
	//
	// example:
	//
	// 1
	OffsetUnit *int32 `json:"OffsetUnit,omitempty" xml:"OffsetUnit,omitempty"`
	// The offset value.
	//
	// example:
	//
	// 1
	OffsetValue *int32 `json:"OffsetValue,omitempty" xml:"OffsetValue,omitempty"`
}

func (s TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo) String() string {
	return dara.Prettify(s)
}

func (s TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo) GoString() string {
	return s.String()
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo) GetAnchor() *int32 {
	return s.Anchor
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo) GetFixedTime() *string {
	return s.FixedTime
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo) GetOffsetDayOfTime() *string {
	return s.OffsetDayOfTime
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo) GetOffsetUnit() *int32 {
	return s.OffsetUnit
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo) GetOffsetValue() *int32 {
	return s.OffsetValue
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo) SetAnchor(v int32) *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo {
	s.Anchor = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo) SetFixedTime(v string) *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo {
	s.FixedTime = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo) SetOffsetDayOfTime(v string) *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo {
	s.OffsetDayOfTime = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo) SetOffsetUnit(v int32) *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo {
	s.OffsetUnit = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo) SetOffsetValue(v int32) *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo {
	s.OffsetValue = &v
	return s
}

func (s *TicketPageQueryProductResponseBodyDataProductsUseRuleValidityPeriodRuleTo) Validate() error {
	return dara.Validate(s)
}
