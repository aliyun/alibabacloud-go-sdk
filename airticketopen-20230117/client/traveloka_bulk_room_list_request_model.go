// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaBulkRoomListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCache(v bool) *TravelokaBulkRoomListRequest
	GetCache() *bool
	SetCheapestOnly(v bool) *TravelokaBulkRoomListRequest
	GetCheapestOnly() *bool
	SetCheckInDate(v string) *TravelokaBulkRoomListRequest
	GetCheckInDate() *string
	SetCheckOutDate(v string) *TravelokaBulkRoomListRequest
	GetCheckOutDate() *string
	SetChildrenAges(v []*int32) *TravelokaBulkRoomListRequest
	GetChildrenAges() []*int32
	SetCurrency(v string) *TravelokaBulkRoomListRequest
	GetCurrency() *string
	SetHotelRatePlanType(v string) *TravelokaBulkRoomListRequest
	GetHotelRatePlanType() *string
	SetLocale(v string) *TravelokaBulkRoomListRequest
	GetLocale() *string
	SetNumAdults(v int32) *TravelokaBulkRoomListRequest
	GetNumAdults() *int32
	SetNumChildren(v int32) *TravelokaBulkRoomListRequest
	GetNumChildren() *int32
	SetNumRooms(v int32) *TravelokaBulkRoomListRequest
	GetNumRooms() *int32
	SetProviderHotelIds(v []*string) *TravelokaBulkRoomListRequest
	GetProviderHotelIds() []*string
	SetRateTypes(v []*string) *TravelokaBulkRoomListRequest
	GetRateTypes() []*string
	SetSourceMarket(v string) *TravelokaBulkRoomListRequest
	GetSourceMarket() *string
}

type TravelokaBulkRoomListRequest struct {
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

func (s TravelokaBulkRoomListRequest) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBulkRoomListRequest) GoString() string {
	return s.String()
}

func (s *TravelokaBulkRoomListRequest) GetCache() *bool {
	return s.Cache
}

func (s *TravelokaBulkRoomListRequest) GetCheapestOnly() *bool {
	return s.CheapestOnly
}

func (s *TravelokaBulkRoomListRequest) GetCheckInDate() *string {
	return s.CheckInDate
}

func (s *TravelokaBulkRoomListRequest) GetCheckOutDate() *string {
	return s.CheckOutDate
}

func (s *TravelokaBulkRoomListRequest) GetChildrenAges() []*int32 {
	return s.ChildrenAges
}

func (s *TravelokaBulkRoomListRequest) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaBulkRoomListRequest) GetHotelRatePlanType() *string {
	return s.HotelRatePlanType
}

func (s *TravelokaBulkRoomListRequest) GetLocale() *string {
	return s.Locale
}

func (s *TravelokaBulkRoomListRequest) GetNumAdults() *int32 {
	return s.NumAdults
}

func (s *TravelokaBulkRoomListRequest) GetNumChildren() *int32 {
	return s.NumChildren
}

func (s *TravelokaBulkRoomListRequest) GetNumRooms() *int32 {
	return s.NumRooms
}

func (s *TravelokaBulkRoomListRequest) GetProviderHotelIds() []*string {
	return s.ProviderHotelIds
}

func (s *TravelokaBulkRoomListRequest) GetRateTypes() []*string {
	return s.RateTypes
}

func (s *TravelokaBulkRoomListRequest) GetSourceMarket() *string {
	return s.SourceMarket
}

func (s *TravelokaBulkRoomListRequest) SetCache(v bool) *TravelokaBulkRoomListRequest {
	s.Cache = &v
	return s
}

func (s *TravelokaBulkRoomListRequest) SetCheapestOnly(v bool) *TravelokaBulkRoomListRequest {
	s.CheapestOnly = &v
	return s
}

func (s *TravelokaBulkRoomListRequest) SetCheckInDate(v string) *TravelokaBulkRoomListRequest {
	s.CheckInDate = &v
	return s
}

func (s *TravelokaBulkRoomListRequest) SetCheckOutDate(v string) *TravelokaBulkRoomListRequest {
	s.CheckOutDate = &v
	return s
}

func (s *TravelokaBulkRoomListRequest) SetChildrenAges(v []*int32) *TravelokaBulkRoomListRequest {
	s.ChildrenAges = v
	return s
}

func (s *TravelokaBulkRoomListRequest) SetCurrency(v string) *TravelokaBulkRoomListRequest {
	s.Currency = &v
	return s
}

func (s *TravelokaBulkRoomListRequest) SetHotelRatePlanType(v string) *TravelokaBulkRoomListRequest {
	s.HotelRatePlanType = &v
	return s
}

func (s *TravelokaBulkRoomListRequest) SetLocale(v string) *TravelokaBulkRoomListRequest {
	s.Locale = &v
	return s
}

func (s *TravelokaBulkRoomListRequest) SetNumAdults(v int32) *TravelokaBulkRoomListRequest {
	s.NumAdults = &v
	return s
}

func (s *TravelokaBulkRoomListRequest) SetNumChildren(v int32) *TravelokaBulkRoomListRequest {
	s.NumChildren = &v
	return s
}

func (s *TravelokaBulkRoomListRequest) SetNumRooms(v int32) *TravelokaBulkRoomListRequest {
	s.NumRooms = &v
	return s
}

func (s *TravelokaBulkRoomListRequest) SetProviderHotelIds(v []*string) *TravelokaBulkRoomListRequest {
	s.ProviderHotelIds = v
	return s
}

func (s *TravelokaBulkRoomListRequest) SetRateTypes(v []*string) *TravelokaBulkRoomListRequest {
	s.RateTypes = v
	return s
}

func (s *TravelokaBulkRoomListRequest) SetSourceMarket(v string) *TravelokaBulkRoomListRequest {
	s.SourceMarket = &v
	return s
}

func (s *TravelokaBulkRoomListRequest) Validate() error {
	return dara.Validate(s)
}
