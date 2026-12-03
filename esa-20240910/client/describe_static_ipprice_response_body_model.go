// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeStaticIPPriceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPriceModel(v *DescribeStaticIPPriceResponseBodyPriceModel) *DescribeStaticIPPriceResponseBody
	GetPriceModel() *DescribeStaticIPPriceResponseBodyPriceModel
	SetRequestId(v string) *DescribeStaticIPPriceResponseBody
	GetRequestId() *string
}

type DescribeStaticIPPriceResponseBody struct {
	// The pricing information.
	PriceModel *DescribeStaticIPPriceResponseBodyPriceModel `json:"PriceModel,omitempty" xml:"PriceModel,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// EEEBE525-F576-1196-8DAF-2D70CA3F4D2F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeStaticIPPriceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeStaticIPPriceResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeStaticIPPriceResponseBody) GetPriceModel() *DescribeStaticIPPriceResponseBodyPriceModel {
	return s.PriceModel
}

func (s *DescribeStaticIPPriceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeStaticIPPriceResponseBody) SetPriceModel(v *DescribeStaticIPPriceResponseBodyPriceModel) *DescribeStaticIPPriceResponseBody {
	s.PriceModel = v
	return s
}

func (s *DescribeStaticIPPriceResponseBody) SetRequestId(v string) *DescribeStaticIPPriceResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeStaticIPPriceResponseBody) Validate() error {
	if s.PriceModel != nil {
		if err := s.PriceModel.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeStaticIPPriceResponseBodyPriceModel struct {
	// The currency. Valid values:
	//
	// - JPY: Japanese yen
	//
	// - USD: US dollar
	//
	// - CNY: Chinese yuan
	//
	// example:
	//
	// CNY
	Currency *string `json:"Currency,omitempty" xml:"Currency,omitempty"`
	// The discount amount of the order.
	//
	// example:
	//
	// 40
	DiscountPrice *float32 `json:"DiscountPrice,omitempty" xml:"DiscountPrice,omitempty"`
	// The final price of the order, which is the actual transaction price.
	//
	// example:
	//
	// 60
	Price *float32                                         `json:"Price,omitempty" xml:"Price,omitempty"`
	Rule  *DescribeStaticIPPriceResponseBodyPriceModelRule `json:"Rule,omitempty" xml:"Rule,omitempty" type:"Struct"`
	// The original price of the order, which is equal to the actual transaction price plus the discount amount.
	//
	// example:
	//
	// 100
	TotalPrice *float32 `json:"TotalPrice,omitempty" xml:"TotalPrice,omitempty"`
}

func (s DescribeStaticIPPriceResponseBodyPriceModel) String() string {
	return dara.Prettify(s)
}

func (s DescribeStaticIPPriceResponseBodyPriceModel) GoString() string {
	return s.String()
}

func (s *DescribeStaticIPPriceResponseBodyPriceModel) GetCurrency() *string {
	return s.Currency
}

func (s *DescribeStaticIPPriceResponseBodyPriceModel) GetDiscountPrice() *float32 {
	return s.DiscountPrice
}

func (s *DescribeStaticIPPriceResponseBodyPriceModel) GetPrice() *float32 {
	return s.Price
}

func (s *DescribeStaticIPPriceResponseBodyPriceModel) GetRule() *DescribeStaticIPPriceResponseBodyPriceModelRule {
	return s.Rule
}

func (s *DescribeStaticIPPriceResponseBodyPriceModel) GetTotalPrice() *float32 {
	return s.TotalPrice
}

func (s *DescribeStaticIPPriceResponseBodyPriceModel) SetCurrency(v string) *DescribeStaticIPPriceResponseBodyPriceModel {
	s.Currency = &v
	return s
}

func (s *DescribeStaticIPPriceResponseBodyPriceModel) SetDiscountPrice(v float32) *DescribeStaticIPPriceResponseBodyPriceModel {
	s.DiscountPrice = &v
	return s
}

func (s *DescribeStaticIPPriceResponseBodyPriceModel) SetPrice(v float32) *DescribeStaticIPPriceResponseBodyPriceModel {
	s.Price = &v
	return s
}

func (s *DescribeStaticIPPriceResponseBodyPriceModel) SetRule(v *DescribeStaticIPPriceResponseBodyPriceModelRule) *DescribeStaticIPPriceResponseBodyPriceModel {
	s.Rule = v
	return s
}

func (s *DescribeStaticIPPriceResponseBodyPriceModel) SetTotalPrice(v float32) *DescribeStaticIPPriceResponseBodyPriceModel {
	s.TotalPrice = &v
	return s
}

func (s *DescribeStaticIPPriceResponseBodyPriceModel) Validate() error {
	if s.Rule != nil {
		if err := s.Rule.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeStaticIPPriceResponseBodyPriceModelRule struct {
	RuleList []*DescribeStaticIPPriceResponseBodyPriceModelRuleRuleList `json:"RuleList,omitempty" xml:"RuleList,omitempty" type:"Repeated"`
}

func (s DescribeStaticIPPriceResponseBodyPriceModelRule) String() string {
	return dara.Prettify(s)
}

func (s DescribeStaticIPPriceResponseBodyPriceModelRule) GoString() string {
	return s.String()
}

func (s *DescribeStaticIPPriceResponseBodyPriceModelRule) GetRuleList() []*DescribeStaticIPPriceResponseBodyPriceModelRuleRuleList {
	return s.RuleList
}

func (s *DescribeStaticIPPriceResponseBodyPriceModelRule) SetRuleList(v []*DescribeStaticIPPriceResponseBodyPriceModelRuleRuleList) *DescribeStaticIPPriceResponseBodyPriceModelRule {
	s.RuleList = v
	return s
}

func (s *DescribeStaticIPPriceResponseBodyPriceModelRule) Validate() error {
	if s.RuleList != nil {
		for _, item := range s.RuleList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeStaticIPPriceResponseBodyPriceModelRuleRuleList struct {
	Name       *string `json:"Name,omitempty" xml:"Name,omitempty"`
	RuleDescId *int64  `json:"RuleDescId,omitempty" xml:"RuleDescId,omitempty"`
}

func (s DescribeStaticIPPriceResponseBodyPriceModelRuleRuleList) String() string {
	return dara.Prettify(s)
}

func (s DescribeStaticIPPriceResponseBodyPriceModelRuleRuleList) GoString() string {
	return s.String()
}

func (s *DescribeStaticIPPriceResponseBodyPriceModelRuleRuleList) GetName() *string {
	return s.Name
}

func (s *DescribeStaticIPPriceResponseBodyPriceModelRuleRuleList) GetRuleDescId() *int64 {
	return s.RuleDescId
}

func (s *DescribeStaticIPPriceResponseBodyPriceModelRuleRuleList) SetName(v string) *DescribeStaticIPPriceResponseBodyPriceModelRuleRuleList {
	s.Name = &v
	return s
}

func (s *DescribeStaticIPPriceResponseBodyPriceModelRuleRuleList) SetRuleDescId(v int64) *DescribeStaticIPPriceResponseBodyPriceModelRuleRuleList {
	s.RuleDescId = &v
	return s
}

func (s *DescribeStaticIPPriceResponseBodyPriceModelRuleRuleList) Validate() error {
	return dara.Validate(s)
}
