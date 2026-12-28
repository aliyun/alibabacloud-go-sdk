// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBuyLxCommodityRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBuyLxCommodityRequest(v *BuyLxCommodityRequestBuyLxCommodityRequest) *BuyLxCommodityRequest
	GetBuyLxCommodityRequest() *BuyLxCommodityRequestBuyLxCommodityRequest
}

type BuyLxCommodityRequest struct {
	// The request parameters for purchasing Lingxiao resources.
	BuyLxCommodityRequest *BuyLxCommodityRequestBuyLxCommodityRequest `json:"BuyLxCommodityRequest,omitempty" xml:"BuyLxCommodityRequest,omitempty" type:"Struct"`
}

func (s BuyLxCommodityRequest) String() string {
	return dara.Prettify(s)
}

func (s BuyLxCommodityRequest) GoString() string {
	return s.String()
}

func (s *BuyLxCommodityRequest) GetBuyLxCommodityRequest() *BuyLxCommodityRequestBuyLxCommodityRequest {
	return s.BuyLxCommodityRequest
}

func (s *BuyLxCommodityRequest) SetBuyLxCommodityRequest(v *BuyLxCommodityRequestBuyLxCommodityRequest) *BuyLxCommodityRequest {
	s.BuyLxCommodityRequest = v
	return s
}

func (s *BuyLxCommodityRequest) Validate() error {
	if s.BuyLxCommodityRequest != nil {
		if err := s.BuyLxCommodityRequest.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BuyLxCommodityRequestBuyLxCommodityRequest struct {
	// The commodity name.
	//
	// example:
	//
	// RESOURCE_UDR
	CommodityName *string `json:"CommodityName,omitempty" xml:"CommodityName,omitempty"`
	// The purchase quantity.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	CommodityNum *int32 `json:"CommodityNum,omitempty" xml:"CommodityNum,omitempty"`
	// The commodity specifications.
	//
	// example:
	//
	// 1
	CommoditySpec *string `json:"CommoditySpec,omitempty" xml:"CommoditySpec,omitempty"`
	// The commodity type.
	//
	// example:
	//
	// sc_flinkserverlessudr_dp_cn_20230331141844_0883
	CommodityType *string `json:"CommodityType,omitempty" xml:"CommodityType,omitempty"`
	// The number of cycles.
	//
	// example:
	//
	// 1
	Duration *int32 `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The billing cycle.
	//
	// example:
	//
	// Month
	PricingCycle *string `json:"PricingCycle,omitempty" xml:"PricingCycle,omitempty"`
}

func (s BuyLxCommodityRequestBuyLxCommodityRequest) String() string {
	return dara.Prettify(s)
}

func (s BuyLxCommodityRequestBuyLxCommodityRequest) GoString() string {
	return s.String()
}

func (s *BuyLxCommodityRequestBuyLxCommodityRequest) GetCommodityName() *string {
	return s.CommodityName
}

func (s *BuyLxCommodityRequestBuyLxCommodityRequest) GetCommodityNum() *int32 {
	return s.CommodityNum
}

func (s *BuyLxCommodityRequestBuyLxCommodityRequest) GetCommoditySpec() *string {
	return s.CommoditySpec
}

func (s *BuyLxCommodityRequestBuyLxCommodityRequest) GetCommodityType() *string {
	return s.CommodityType
}

func (s *BuyLxCommodityRequestBuyLxCommodityRequest) GetDuration() *int32 {
	return s.Duration
}

func (s *BuyLxCommodityRequestBuyLxCommodityRequest) GetPricingCycle() *string {
	return s.PricingCycle
}

func (s *BuyLxCommodityRequestBuyLxCommodityRequest) SetCommodityName(v string) *BuyLxCommodityRequestBuyLxCommodityRequest {
	s.CommodityName = &v
	return s
}

func (s *BuyLxCommodityRequestBuyLxCommodityRequest) SetCommodityNum(v int32) *BuyLxCommodityRequestBuyLxCommodityRequest {
	s.CommodityNum = &v
	return s
}

func (s *BuyLxCommodityRequestBuyLxCommodityRequest) SetCommoditySpec(v string) *BuyLxCommodityRequestBuyLxCommodityRequest {
	s.CommoditySpec = &v
	return s
}

func (s *BuyLxCommodityRequestBuyLxCommodityRequest) SetCommodityType(v string) *BuyLxCommodityRequestBuyLxCommodityRequest {
	s.CommodityType = &v
	return s
}

func (s *BuyLxCommodityRequestBuyLxCommodityRequest) SetDuration(v int32) *BuyLxCommodityRequestBuyLxCommodityRequest {
	s.Duration = &v
	return s
}

func (s *BuyLxCommodityRequestBuyLxCommodityRequest) SetPricingCycle(v string) *BuyLxCommodityRequestBuyLxCommodityRequest {
	s.PricingCycle = &v
	return s
}

func (s *BuyLxCommodityRequestBuyLxCommodityRequest) Validate() error {
	return dara.Validate(s)
}
