// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaHotelListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCache(v bool) *TravelokaHotelListRequest
	GetCache() *bool
	SetCheckInDate(v string) *TravelokaHotelListRequest
	GetCheckInDate() *string
	SetCheckOutDate(v string) *TravelokaHotelListRequest
	GetCheckOutDate() *string
	SetChildrenAges(v []*int32) *TravelokaHotelListRequest
	GetChildrenAges() []*int32
	SetCurrency(v string) *TravelokaHotelListRequest
	GetCurrency() *string
	SetHotelRatePlanType(v string) *TravelokaHotelListRequest
	GetHotelRatePlanType() *string
	SetLocale(v string) *TravelokaHotelListRequest
	GetLocale() *string
	SetNumAdults(v int32) *TravelokaHotelListRequest
	GetNumAdults() *int32
	SetNumChildren(v int32) *TravelokaHotelListRequest
	GetNumChildren() *int32
	SetNumRooms(v int32) *TravelokaHotelListRequest
	GetNumRooms() *int32
	SetProviderHotelIds(v []*string) *TravelokaHotelListRequest
	GetProviderHotelIds() []*string
	SetRateTypes(v []*string) *TravelokaHotelListRequest
	GetRateTypes() []*string
	SetSourceMarket(v string) *TravelokaHotelListRequest
	GetSourceMarket() *string
}

type TravelokaHotelListRequest struct {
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
	ChildrenAges []*int32 `json:"childrenAges,omitempty" xml:"childrenAges,omitempty" type:"Repeated"`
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
	ProviderHotelIds []*string `json:"providerHotelIds,omitempty" xml:"providerHotelIds,omitempty" type:"Repeated"`
	// example:
	//
	// ["PAY_NOW"]
	RateTypes []*string `json:"rateTypes,omitempty" xml:"rateTypes,omitempty" type:"Repeated"`
	// example:
	//
	// ID
	SourceMarket *string `json:"sourceMarket,omitempty" xml:"sourceMarket,omitempty"`
}

func (s TravelokaHotelListRequest) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelListRequest) GoString() string {
	return s.String()
}

func (s *TravelokaHotelListRequest) GetCache() *bool {
	return s.Cache
}

func (s *TravelokaHotelListRequest) GetCheckInDate() *string {
	return s.CheckInDate
}

func (s *TravelokaHotelListRequest) GetCheckOutDate() *string {
	return s.CheckOutDate
}

func (s *TravelokaHotelListRequest) GetChildrenAges() []*int32 {
	return s.ChildrenAges
}

func (s *TravelokaHotelListRequest) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaHotelListRequest) GetHotelRatePlanType() *string {
	return s.HotelRatePlanType
}

func (s *TravelokaHotelListRequest) GetLocale() *string {
	return s.Locale
}

func (s *TravelokaHotelListRequest) GetNumAdults() *int32 {
	return s.NumAdults
}

func (s *TravelokaHotelListRequest) GetNumChildren() *int32 {
	return s.NumChildren
}

func (s *TravelokaHotelListRequest) GetNumRooms() *int32 {
	return s.NumRooms
}

func (s *TravelokaHotelListRequest) GetProviderHotelIds() []*string {
	return s.ProviderHotelIds
}

func (s *TravelokaHotelListRequest) GetRateTypes() []*string {
	return s.RateTypes
}

func (s *TravelokaHotelListRequest) GetSourceMarket() *string {
	return s.SourceMarket
}

func (s *TravelokaHotelListRequest) SetCache(v bool) *TravelokaHotelListRequest {
	s.Cache = &v
	return s
}

func (s *TravelokaHotelListRequest) SetCheckInDate(v string) *TravelokaHotelListRequest {
	s.CheckInDate = &v
	return s
}

func (s *TravelokaHotelListRequest) SetCheckOutDate(v string) *TravelokaHotelListRequest {
	s.CheckOutDate = &v
	return s
}

func (s *TravelokaHotelListRequest) SetChildrenAges(v []*int32) *TravelokaHotelListRequest {
	s.ChildrenAges = v
	return s
}

func (s *TravelokaHotelListRequest) SetCurrency(v string) *TravelokaHotelListRequest {
	s.Currency = &v
	return s
}

func (s *TravelokaHotelListRequest) SetHotelRatePlanType(v string) *TravelokaHotelListRequest {
	s.HotelRatePlanType = &v
	return s
}

func (s *TravelokaHotelListRequest) SetLocale(v string) *TravelokaHotelListRequest {
	s.Locale = &v
	return s
}

func (s *TravelokaHotelListRequest) SetNumAdults(v int32) *TravelokaHotelListRequest {
	s.NumAdults = &v
	return s
}

func (s *TravelokaHotelListRequest) SetNumChildren(v int32) *TravelokaHotelListRequest {
	s.NumChildren = &v
	return s
}

func (s *TravelokaHotelListRequest) SetNumRooms(v int32) *TravelokaHotelListRequest {
	s.NumRooms = &v
	return s
}

func (s *TravelokaHotelListRequest) SetProviderHotelIds(v []*string) *TravelokaHotelListRequest {
	s.ProviderHotelIds = v
	return s
}

func (s *TravelokaHotelListRequest) SetRateTypes(v []*string) *TravelokaHotelListRequest {
	s.RateTypes = v
	return s
}

func (s *TravelokaHotelListRequest) SetSourceMarket(v string) *TravelokaHotelListRequest {
	s.SourceMarket = &v
	return s
}

func (s *TravelokaHotelListRequest) Validate() error {
	return dara.Validate(s)
}
