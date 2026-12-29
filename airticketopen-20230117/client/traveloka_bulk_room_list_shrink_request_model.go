// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaBulkRoomListShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCache(v bool) *TravelokaBulkRoomListShrinkRequest
	GetCache() *bool
	SetCheapestOnly(v bool) *TravelokaBulkRoomListShrinkRequest
	GetCheapestOnly() *bool
	SetCheckInDate(v string) *TravelokaBulkRoomListShrinkRequest
	GetCheckInDate() *string
	SetCheckOutDate(v string) *TravelokaBulkRoomListShrinkRequest
	GetCheckOutDate() *string
	SetChildrenAgesShrink(v string) *TravelokaBulkRoomListShrinkRequest
	GetChildrenAgesShrink() *string
	SetCurrency(v string) *TravelokaBulkRoomListShrinkRequest
	GetCurrency() *string
	SetHotelRatePlanType(v string) *TravelokaBulkRoomListShrinkRequest
	GetHotelRatePlanType() *string
	SetLocale(v string) *TravelokaBulkRoomListShrinkRequest
	GetLocale() *string
	SetNumAdults(v int32) *TravelokaBulkRoomListShrinkRequest
	GetNumAdults() *int32
	SetNumChildren(v int32) *TravelokaBulkRoomListShrinkRequest
	GetNumChildren() *int32
	SetNumRooms(v int32) *TravelokaBulkRoomListShrinkRequest
	GetNumRooms() *int32
	SetProviderHotelIdsShrink(v string) *TravelokaBulkRoomListShrinkRequest
	GetProviderHotelIdsShrink() *string
	SetRateTypesShrink(v string) *TravelokaBulkRoomListShrinkRequest
	GetRateTypesShrink() *string
	SetSourceMarket(v string) *TravelokaBulkRoomListShrinkRequest
	GetSourceMarket() *string
}

type TravelokaBulkRoomListShrinkRequest struct {
	// example:
	//
	// false
	Cache *bool `json:"cache,omitempty" xml:"cache,omitempty"`
	// example:
	//
	// true
	CheapestOnly *bool `json:"cheapestOnly,omitempty" xml:"cheapestOnly,omitempty"`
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

func (s TravelokaBulkRoomListShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBulkRoomListShrinkRequest) GoString() string {
	return s.String()
}

func (s *TravelokaBulkRoomListShrinkRequest) GetCache() *bool {
	return s.Cache
}

func (s *TravelokaBulkRoomListShrinkRequest) GetCheapestOnly() *bool {
	return s.CheapestOnly
}

func (s *TravelokaBulkRoomListShrinkRequest) GetCheckInDate() *string {
	return s.CheckInDate
}

func (s *TravelokaBulkRoomListShrinkRequest) GetCheckOutDate() *string {
	return s.CheckOutDate
}

func (s *TravelokaBulkRoomListShrinkRequest) GetChildrenAgesShrink() *string {
	return s.ChildrenAgesShrink
}

func (s *TravelokaBulkRoomListShrinkRequest) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaBulkRoomListShrinkRequest) GetHotelRatePlanType() *string {
	return s.HotelRatePlanType
}

func (s *TravelokaBulkRoomListShrinkRequest) GetLocale() *string {
	return s.Locale
}

func (s *TravelokaBulkRoomListShrinkRequest) GetNumAdults() *int32 {
	return s.NumAdults
}

func (s *TravelokaBulkRoomListShrinkRequest) GetNumChildren() *int32 {
	return s.NumChildren
}

func (s *TravelokaBulkRoomListShrinkRequest) GetNumRooms() *int32 {
	return s.NumRooms
}

func (s *TravelokaBulkRoomListShrinkRequest) GetProviderHotelIdsShrink() *string {
	return s.ProviderHotelIdsShrink
}

func (s *TravelokaBulkRoomListShrinkRequest) GetRateTypesShrink() *string {
	return s.RateTypesShrink
}

func (s *TravelokaBulkRoomListShrinkRequest) GetSourceMarket() *string {
	return s.SourceMarket
}

func (s *TravelokaBulkRoomListShrinkRequest) SetCache(v bool) *TravelokaBulkRoomListShrinkRequest {
	s.Cache = &v
	return s
}

func (s *TravelokaBulkRoomListShrinkRequest) SetCheapestOnly(v bool) *TravelokaBulkRoomListShrinkRequest {
	s.CheapestOnly = &v
	return s
}

func (s *TravelokaBulkRoomListShrinkRequest) SetCheckInDate(v string) *TravelokaBulkRoomListShrinkRequest {
	s.CheckInDate = &v
	return s
}

func (s *TravelokaBulkRoomListShrinkRequest) SetCheckOutDate(v string) *TravelokaBulkRoomListShrinkRequest {
	s.CheckOutDate = &v
	return s
}

func (s *TravelokaBulkRoomListShrinkRequest) SetChildrenAgesShrink(v string) *TravelokaBulkRoomListShrinkRequest {
	s.ChildrenAgesShrink = &v
	return s
}

func (s *TravelokaBulkRoomListShrinkRequest) SetCurrency(v string) *TravelokaBulkRoomListShrinkRequest {
	s.Currency = &v
	return s
}

func (s *TravelokaBulkRoomListShrinkRequest) SetHotelRatePlanType(v string) *TravelokaBulkRoomListShrinkRequest {
	s.HotelRatePlanType = &v
	return s
}

func (s *TravelokaBulkRoomListShrinkRequest) SetLocale(v string) *TravelokaBulkRoomListShrinkRequest {
	s.Locale = &v
	return s
}

func (s *TravelokaBulkRoomListShrinkRequest) SetNumAdults(v int32) *TravelokaBulkRoomListShrinkRequest {
	s.NumAdults = &v
	return s
}

func (s *TravelokaBulkRoomListShrinkRequest) SetNumChildren(v int32) *TravelokaBulkRoomListShrinkRequest {
	s.NumChildren = &v
	return s
}

func (s *TravelokaBulkRoomListShrinkRequest) SetNumRooms(v int32) *TravelokaBulkRoomListShrinkRequest {
	s.NumRooms = &v
	return s
}

func (s *TravelokaBulkRoomListShrinkRequest) SetProviderHotelIdsShrink(v string) *TravelokaBulkRoomListShrinkRequest {
	s.ProviderHotelIdsShrink = &v
	return s
}

func (s *TravelokaBulkRoomListShrinkRequest) SetRateTypesShrink(v string) *TravelokaBulkRoomListShrinkRequest {
	s.RateTypesShrink = &v
	return s
}

func (s *TravelokaBulkRoomListShrinkRequest) SetSourceMarket(v string) *TravelokaBulkRoomListShrinkRequest {
	s.SourceMarket = &v
	return s
}

func (s *TravelokaBulkRoomListShrinkRequest) Validate() error {
	return dara.Validate(s)
}
