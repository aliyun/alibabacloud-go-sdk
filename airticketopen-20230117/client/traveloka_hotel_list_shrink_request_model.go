// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaHotelListShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCache(v bool) *TravelokaHotelListShrinkRequest
	GetCache() *bool
	SetCheckInDate(v string) *TravelokaHotelListShrinkRequest
	GetCheckInDate() *string
	SetCheckOutDate(v string) *TravelokaHotelListShrinkRequest
	GetCheckOutDate() *string
	SetChildrenAgesShrink(v string) *TravelokaHotelListShrinkRequest
	GetChildrenAgesShrink() *string
	SetCurrency(v string) *TravelokaHotelListShrinkRequest
	GetCurrency() *string
	SetHotelRatePlanType(v string) *TravelokaHotelListShrinkRequest
	GetHotelRatePlanType() *string
	SetLocale(v string) *TravelokaHotelListShrinkRequest
	GetLocale() *string
	SetNumAdults(v int32) *TravelokaHotelListShrinkRequest
	GetNumAdults() *int32
	SetNumChildren(v int32) *TravelokaHotelListShrinkRequest
	GetNumChildren() *int32
	SetNumRooms(v int32) *TravelokaHotelListShrinkRequest
	GetNumRooms() *int32
	SetProviderHotelIdsShrink(v string) *TravelokaHotelListShrinkRequest
	GetProviderHotelIdsShrink() *string
	SetRateTypesShrink(v string) *TravelokaHotelListShrinkRequest
	GetRateTypesShrink() *string
	SetSourceMarket(v string) *TravelokaHotelListShrinkRequest
	GetSourceMarket() *string
}

type TravelokaHotelListShrinkRequest struct {
	// example:
	//
	// false
	Cache *bool `json:"cache,omitempty" xml:"cache,omitempty"`
	// example:
	//
	// 2026-08-16
	CheckInDate *string `json:"checkInDate,omitempty" xml:"checkInDate,omitempty"`
	// example:
	//
	// 2026-08-18
	CheckOutDate *string `json:"checkOutDate,omitempty" xml:"checkOutDate,omitempty"`
	// example:
	//
	// [8]
	ChildrenAgesShrink *string `json:"childrenAges,omitempty" xml:"childrenAges,omitempty"`
	// example:
	//
	// USD
	Currency *string `json:"currency,omitempty" xml:"currency,omitempty"`
	// example:
	//
	// RETAIL
	HotelRatePlanType *string `json:"hotelRatePlanType,omitempty" xml:"hotelRatePlanType,omitempty"`
	// example:
	//
	// en_US
	Locale *string `json:"locale,omitempty" xml:"locale,omitempty"`
	// example:
	//
	// 2
	NumAdults *int32 `json:"numAdults,omitempty" xml:"numAdults,omitempty"`
	// example:
	//
	// 0
	NumChildren *int32 `json:"numChildren,omitempty" xml:"numChildren,omitempty"`
	// example:
	//
	// 1
	NumRooms *int32 `json:"numRooms,omitempty" xml:"numRooms,omitempty"`
	// example:
	//
	// ["H001","H002"]
	ProviderHotelIdsShrink *string `json:"providerHotelIds,omitempty" xml:"providerHotelIds,omitempty"`
	// example:
	//
	// ["PAY_NOW"]
	RateTypesShrink *string `json:"rateTypes,omitempty" xml:"rateTypes,omitempty"`
	// example:
	//
	// ID
	SourceMarket *string `json:"sourceMarket,omitempty" xml:"sourceMarket,omitempty"`
}

func (s TravelokaHotelListShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelListShrinkRequest) GoString() string {
	return s.String()
}

func (s *TravelokaHotelListShrinkRequest) GetCache() *bool {
	return s.Cache
}

func (s *TravelokaHotelListShrinkRequest) GetCheckInDate() *string {
	return s.CheckInDate
}

func (s *TravelokaHotelListShrinkRequest) GetCheckOutDate() *string {
	return s.CheckOutDate
}

func (s *TravelokaHotelListShrinkRequest) GetChildrenAgesShrink() *string {
	return s.ChildrenAgesShrink
}

func (s *TravelokaHotelListShrinkRequest) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaHotelListShrinkRequest) GetHotelRatePlanType() *string {
	return s.HotelRatePlanType
}

func (s *TravelokaHotelListShrinkRequest) GetLocale() *string {
	return s.Locale
}

func (s *TravelokaHotelListShrinkRequest) GetNumAdults() *int32 {
	return s.NumAdults
}

func (s *TravelokaHotelListShrinkRequest) GetNumChildren() *int32 {
	return s.NumChildren
}

func (s *TravelokaHotelListShrinkRequest) GetNumRooms() *int32 {
	return s.NumRooms
}

func (s *TravelokaHotelListShrinkRequest) GetProviderHotelIdsShrink() *string {
	return s.ProviderHotelIdsShrink
}

func (s *TravelokaHotelListShrinkRequest) GetRateTypesShrink() *string {
	return s.RateTypesShrink
}

func (s *TravelokaHotelListShrinkRequest) GetSourceMarket() *string {
	return s.SourceMarket
}

func (s *TravelokaHotelListShrinkRequest) SetCache(v bool) *TravelokaHotelListShrinkRequest {
	s.Cache = &v
	return s
}

func (s *TravelokaHotelListShrinkRequest) SetCheckInDate(v string) *TravelokaHotelListShrinkRequest {
	s.CheckInDate = &v
	return s
}

func (s *TravelokaHotelListShrinkRequest) SetCheckOutDate(v string) *TravelokaHotelListShrinkRequest {
	s.CheckOutDate = &v
	return s
}

func (s *TravelokaHotelListShrinkRequest) SetChildrenAgesShrink(v string) *TravelokaHotelListShrinkRequest {
	s.ChildrenAgesShrink = &v
	return s
}

func (s *TravelokaHotelListShrinkRequest) SetCurrency(v string) *TravelokaHotelListShrinkRequest {
	s.Currency = &v
	return s
}

func (s *TravelokaHotelListShrinkRequest) SetHotelRatePlanType(v string) *TravelokaHotelListShrinkRequest {
	s.HotelRatePlanType = &v
	return s
}

func (s *TravelokaHotelListShrinkRequest) SetLocale(v string) *TravelokaHotelListShrinkRequest {
	s.Locale = &v
	return s
}

func (s *TravelokaHotelListShrinkRequest) SetNumAdults(v int32) *TravelokaHotelListShrinkRequest {
	s.NumAdults = &v
	return s
}

func (s *TravelokaHotelListShrinkRequest) SetNumChildren(v int32) *TravelokaHotelListShrinkRequest {
	s.NumChildren = &v
	return s
}

func (s *TravelokaHotelListShrinkRequest) SetNumRooms(v int32) *TravelokaHotelListShrinkRequest {
	s.NumRooms = &v
	return s
}

func (s *TravelokaHotelListShrinkRequest) SetProviderHotelIdsShrink(v string) *TravelokaHotelListShrinkRequest {
	s.ProviderHotelIdsShrink = &v
	return s
}

func (s *TravelokaHotelListShrinkRequest) SetRateTypesShrink(v string) *TravelokaHotelListShrinkRequest {
	s.RateTypesShrink = &v
	return s
}

func (s *TravelokaHotelListShrinkRequest) SetSourceMarket(v string) *TravelokaHotelListShrinkRequest {
	s.SourceMarket = &v
	return s
}

func (s *TravelokaHotelListShrinkRequest) Validate() error {
	return dara.Validate(s)
}
