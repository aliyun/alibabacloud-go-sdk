// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPriceInfo interface {
	dara.Model
	String() string
	GoString() string
	SetCurrency(v string) *PriceInfo
	GetCurrency() *string
	SetDiscountAmount(v string) *PriceInfo
	GetDiscountAmount() *string
	SetMaxCu(v int32) *PriceInfo
	GetMaxCu() *int32
	SetMaxDiscountAmount(v string) *PriceInfo
	GetMaxDiscountAmount() *string
	SetMaxOriginalAmount(v string) *PriceInfo
	GetMaxOriginalAmount() *string
	SetMaxPriceModules(v []*PriceInfoMaxPriceModules) *PriceInfo
	GetMaxPriceModules() []*PriceInfoMaxPriceModules
	SetMaxTaxAmount(v string) *PriceInfo
	GetMaxTaxAmount() *string
	SetMaxTradeAmount(v string) *PriceInfo
	GetMaxTradeAmount() *string
	SetMinCu(v int32) *PriceInfo
	GetMinCu() *int32
	SetOptionalPromotions(v []*PromotionInfo) *PriceInfo
	GetOptionalPromotions() []*PromotionInfo
	SetOriginalAmount(v string) *PriceInfo
	GetOriginalAmount() *string
	SetPriceModules(v []*PriceInfoPriceModules) *PriceInfo
	GetPriceModules() []*PriceInfoPriceModules
	SetResizeDirection(v string) *PriceInfo
	GetResizeDirection() *string
	SetResizeItems(v map[string]*string) *PriceInfo
	GetResizeItems() map[string]*string
	SetResizePreviewId(v string) *PriceInfo
	GetResizePreviewId() *string
	SetRules(v []*PriceInfoRules) *PriceInfo
	GetRules() []*PriceInfoRules
	SetTaxAmount(v string) *PriceInfo
	GetTaxAmount() *string
	SetTradeAmount(v string) *PriceInfo
	GetTradeAmount() *string
}

type PriceInfo struct {
	Currency       *string `json:"currency,omitempty" xml:"currency,omitempty"`
	DiscountAmount *string `json:"discountAmount,omitempty" xml:"discountAmount,omitempty"`
	// example:
	//
	// 52
	MaxCu *int32 `json:"maxCu,omitempty" xml:"maxCu,omitempty"`
	// example:
	//
	// 0.0000
	MaxDiscountAmount *string `json:"maxDiscountAmount,omitempty" xml:"maxDiscountAmount,omitempty"`
	// example:
	//
	// 17.0144
	MaxOriginalAmount *string                     `json:"maxOriginalAmount,omitempty" xml:"maxOriginalAmount,omitempty"`
	MaxPriceModules   []*PriceInfoMaxPriceModules `json:"maxPriceModules,omitempty" xml:"maxPriceModules,omitempty" type:"Repeated"`
	// example:
	//
	// 0.0000
	MaxTaxAmount *string `json:"maxTaxAmount,omitempty" xml:"maxTaxAmount,omitempty"`
	// example:
	//
	// 17.0144
	MaxTradeAmount *string `json:"maxTradeAmount,omitempty" xml:"maxTradeAmount,omitempty"`
	// example:
	//
	// 24
	MinCu              *int32                   `json:"minCu,omitempty" xml:"minCu,omitempty"`
	OptionalPromotions []*PromotionInfo         `json:"optionalPromotions,omitempty" xml:"optionalPromotions,omitempty" type:"Repeated"`
	OriginalAmount     *string                  `json:"originalAmount,omitempty" xml:"originalAmount,omitempty"`
	PriceModules       []*PriceInfoPriceModules `json:"priceModules,omitempty" xml:"priceModules,omitempty" type:"Repeated"`
	// 自动询价返回 UPGRADE、DOWNGRADE、MIXED、EQUAL_PRICE 或 NO_CHANGE。混合升降需拆分提交。
	//
	// example:
	//
	// UPGRADE
	ResizeDirection *string `json:"resizeDirection,omitempty" xml:"resizeDirection,omitempty"`
	// 按组件或计费项返回方向，例如 query 表示 Query Node。
	//
	// example:
	//
	// {"query":"UPGRADE"}
	ResizeItems map[string]*string `json:"resizeItems,omitempty" xml:"resizeItems,omitempty"`
	// 仅在自动询价可提交时返回。提交相同变配方案时传给 UpdateInstance。
	//
	// example:
	//
	// 68ae2188-35ca-44a5-8a08-1caecf789d31
	ResizePreviewId *string           `json:"resizePreviewId,omitempty" xml:"resizePreviewId,omitempty"`
	Rules           []*PriceInfoRules `json:"rules,omitempty" xml:"rules,omitempty" type:"Repeated"`
	TaxAmount       *string           `json:"taxAmount,omitempty" xml:"taxAmount,omitempty"`
	TradeAmount     *string           `json:"tradeAmount,omitempty" xml:"tradeAmount,omitempty"`
}

func (s PriceInfo) String() string {
	return dara.Prettify(s)
}

func (s PriceInfo) GoString() string {
	return s.String()
}

func (s *PriceInfo) GetCurrency() *string {
	return s.Currency
}

func (s *PriceInfo) GetDiscountAmount() *string {
	return s.DiscountAmount
}

func (s *PriceInfo) GetMaxCu() *int32 {
	return s.MaxCu
}

func (s *PriceInfo) GetMaxDiscountAmount() *string {
	return s.MaxDiscountAmount
}

func (s *PriceInfo) GetMaxOriginalAmount() *string {
	return s.MaxOriginalAmount
}

func (s *PriceInfo) GetMaxPriceModules() []*PriceInfoMaxPriceModules {
	return s.MaxPriceModules
}

func (s *PriceInfo) GetMaxTaxAmount() *string {
	return s.MaxTaxAmount
}

func (s *PriceInfo) GetMaxTradeAmount() *string {
	return s.MaxTradeAmount
}

func (s *PriceInfo) GetMinCu() *int32 {
	return s.MinCu
}

func (s *PriceInfo) GetOptionalPromotions() []*PromotionInfo {
	return s.OptionalPromotions
}

func (s *PriceInfo) GetOriginalAmount() *string {
	return s.OriginalAmount
}

func (s *PriceInfo) GetPriceModules() []*PriceInfoPriceModules {
	return s.PriceModules
}

func (s *PriceInfo) GetResizeDirection() *string {
	return s.ResizeDirection
}

func (s *PriceInfo) GetResizeItems() map[string]*string {
	return s.ResizeItems
}

func (s *PriceInfo) GetResizePreviewId() *string {
	return s.ResizePreviewId
}

func (s *PriceInfo) GetRules() []*PriceInfoRules {
	return s.Rules
}

func (s *PriceInfo) GetTaxAmount() *string {
	return s.TaxAmount
}

func (s *PriceInfo) GetTradeAmount() *string {
	return s.TradeAmount
}

func (s *PriceInfo) SetCurrency(v string) *PriceInfo {
	s.Currency = &v
	return s
}

func (s *PriceInfo) SetDiscountAmount(v string) *PriceInfo {
	s.DiscountAmount = &v
	return s
}

func (s *PriceInfo) SetMaxCu(v int32) *PriceInfo {
	s.MaxCu = &v
	return s
}

func (s *PriceInfo) SetMaxDiscountAmount(v string) *PriceInfo {
	s.MaxDiscountAmount = &v
	return s
}

func (s *PriceInfo) SetMaxOriginalAmount(v string) *PriceInfo {
	s.MaxOriginalAmount = &v
	return s
}

func (s *PriceInfo) SetMaxPriceModules(v []*PriceInfoMaxPriceModules) *PriceInfo {
	s.MaxPriceModules = v
	return s
}

func (s *PriceInfo) SetMaxTaxAmount(v string) *PriceInfo {
	s.MaxTaxAmount = &v
	return s
}

func (s *PriceInfo) SetMaxTradeAmount(v string) *PriceInfo {
	s.MaxTradeAmount = &v
	return s
}

func (s *PriceInfo) SetMinCu(v int32) *PriceInfo {
	s.MinCu = &v
	return s
}

func (s *PriceInfo) SetOptionalPromotions(v []*PromotionInfo) *PriceInfo {
	s.OptionalPromotions = v
	return s
}

func (s *PriceInfo) SetOriginalAmount(v string) *PriceInfo {
	s.OriginalAmount = &v
	return s
}

func (s *PriceInfo) SetPriceModules(v []*PriceInfoPriceModules) *PriceInfo {
	s.PriceModules = v
	return s
}

func (s *PriceInfo) SetResizeDirection(v string) *PriceInfo {
	s.ResizeDirection = &v
	return s
}

func (s *PriceInfo) SetResizeItems(v map[string]*string) *PriceInfo {
	s.ResizeItems = v
	return s
}

func (s *PriceInfo) SetResizePreviewId(v string) *PriceInfo {
	s.ResizePreviewId = &v
	return s
}

func (s *PriceInfo) SetRules(v []*PriceInfoRules) *PriceInfo {
	s.Rules = v
	return s
}

func (s *PriceInfo) SetTaxAmount(v string) *PriceInfo {
	s.TaxAmount = &v
	return s
}

func (s *PriceInfo) SetTradeAmount(v string) *PriceInfo {
	s.TradeAmount = &v
	return s
}

func (s *PriceInfo) Validate() error {
	if s.MaxPriceModules != nil {
		for _, item := range s.MaxPriceModules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.OptionalPromotions != nil {
		for _, item := range s.OptionalPromotions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PriceModules != nil {
		for _, item := range s.PriceModules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Rules != nil {
		for _, item := range s.Rules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type PriceInfoMaxPriceModules struct {
	// example:
	//
	// 17.0144
	OriginalAmount *string `json:"originalAmount,omitempty" xml:"originalAmount,omitempty"`
	// example:
	//
	// compute
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s PriceInfoMaxPriceModules) String() string {
	return dara.Prettify(s)
}

func (s PriceInfoMaxPriceModules) GoString() string {
	return s.String()
}

func (s *PriceInfoMaxPriceModules) GetOriginalAmount() *string {
	return s.OriginalAmount
}

func (s *PriceInfoMaxPriceModules) GetType() *string {
	return s.Type
}

func (s *PriceInfoMaxPriceModules) SetOriginalAmount(v string) *PriceInfoMaxPriceModules {
	s.OriginalAmount = &v
	return s
}

func (s *PriceInfoMaxPriceModules) SetType(v string) *PriceInfoMaxPriceModules {
	s.Type = &v
	return s
}

func (s *PriceInfoMaxPriceModules) Validate() error {
	return dara.Validate(s)
}

type PriceInfoPriceModules struct {
	OriginalAmount *string `json:"originalAmount,omitempty" xml:"originalAmount,omitempty"`
	Type           *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s PriceInfoPriceModules) String() string {
	return dara.Prettify(s)
}

func (s PriceInfoPriceModules) GoString() string {
	return s.String()
}

func (s *PriceInfoPriceModules) GetOriginalAmount() *string {
	return s.OriginalAmount
}

func (s *PriceInfoPriceModules) GetType() *string {
	return s.Type
}

func (s *PriceInfoPriceModules) SetOriginalAmount(v string) *PriceInfoPriceModules {
	s.OriginalAmount = &v
	return s
}

func (s *PriceInfoPriceModules) SetType(v string) *PriceInfoPriceModules {
	s.Type = &v
	return s
}

func (s *PriceInfoPriceModules) Validate() error {
	return dara.Validate(s)
}

type PriceInfoRules struct {
	Amount *string `json:"amount,omitempty" xml:"amount,omitempty"`
	Name   *string `json:"name,omitempty" xml:"name,omitempty"`
	RuleId *string `json:"ruleId,omitempty" xml:"ruleId,omitempty"`
}

func (s PriceInfoRules) String() string {
	return dara.Prettify(s)
}

func (s PriceInfoRules) GoString() string {
	return s.String()
}

func (s *PriceInfoRules) GetAmount() *string {
	return s.Amount
}

func (s *PriceInfoRules) GetName() *string {
	return s.Name
}

func (s *PriceInfoRules) GetRuleId() *string {
	return s.RuleId
}

func (s *PriceInfoRules) SetAmount(v string) *PriceInfoRules {
	s.Amount = &v
	return s
}

func (s *PriceInfoRules) SetName(v string) *PriceInfoRules {
	s.Name = &v
	return s
}

func (s *PriceInfoRules) SetRuleId(v string) *PriceInfoRules {
	s.RuleId = &v
	return s
}

func (s *PriceInfoRules) Validate() error {
	return dara.Validate(s)
}
