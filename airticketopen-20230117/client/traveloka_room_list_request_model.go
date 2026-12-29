// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaRoomListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountNo(v int64) *TravelokaRoomListRequest
	GetAccountNo() *int64
	SetAvailabilityToken(v string) *TravelokaRoomListRequest
	GetAvailabilityToken() *string
	SetCache(v bool) *TravelokaRoomListRequest
	GetCache() *bool
	SetCheckInDate(v string) *TravelokaRoomListRequest
	GetCheckInDate() *string
	SetCheckOutDate(v string) *TravelokaRoomListRequest
	GetCheckOutDate() *string
	SetChildrenAges(v []*int32) *TravelokaRoomListRequest
	GetChildrenAges() []*int32
	SetCurrency(v string) *TravelokaRoomListRequest
	GetCurrency() *string
	SetLocale(v string) *TravelokaRoomListRequest
	GetLocale() *string
	SetNumAdults(v int32) *TravelokaRoomListRequest
	GetNumAdults() *int32
	SetNumChildren(v int32) *TravelokaRoomListRequest
	GetNumChildren() *int32
	SetNumRooms(v int32) *TravelokaRoomListRequest
	GetNumRooms() *int32
	SetProviderHotelId(v string) *TravelokaRoomListRequest
	GetProviderHotelId() *string
	SetProviderHotelRoomId(v string) *TravelokaRoomListRequest
	GetProviderHotelRoomId() *string
	SetRateTypes(v []*string) *TravelokaRoomListRequest
	GetRateTypes() []*string
}

type TravelokaRoomListRequest struct {
	// example:
	//
	// 123456
	AccountNo *int64 `json:"AccountNo,omitempty" xml:"AccountNo,omitempty"`
	// example:
	//
	// T1
	AvailabilityToken *string `json:"availabilityToken,omitempty" xml:"availabilityToken,omitempty"`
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
	// H001
	ProviderHotelId *string `json:"providerHotelId,omitempty" xml:"providerHotelId,omitempty"`
	// example:
	//
	// R001
	ProviderHotelRoomId *string `json:"providerHotelRoomId,omitempty" xml:"providerHotelRoomId,omitempty"`
	// example:
	//
	// ["PAY_NOW"]
	RateTypes []*string `json:"rateTypes,omitempty" xml:"rateTypes,omitempty" type:"Repeated"`
}

func (s TravelokaRoomListRequest) String() string {
	return dara.Prettify(s)
}

func (s TravelokaRoomListRequest) GoString() string {
	return s.String()
}

func (s *TravelokaRoomListRequest) GetAccountNo() *int64 {
	return s.AccountNo
}

func (s *TravelokaRoomListRequest) GetAvailabilityToken() *string {
	return s.AvailabilityToken
}

func (s *TravelokaRoomListRequest) GetCache() *bool {
	return s.Cache
}

func (s *TravelokaRoomListRequest) GetCheckInDate() *string {
	return s.CheckInDate
}

func (s *TravelokaRoomListRequest) GetCheckOutDate() *string {
	return s.CheckOutDate
}

func (s *TravelokaRoomListRequest) GetChildrenAges() []*int32 {
	return s.ChildrenAges
}

func (s *TravelokaRoomListRequest) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaRoomListRequest) GetLocale() *string {
	return s.Locale
}

func (s *TravelokaRoomListRequest) GetNumAdults() *int32 {
	return s.NumAdults
}

func (s *TravelokaRoomListRequest) GetNumChildren() *int32 {
	return s.NumChildren
}

func (s *TravelokaRoomListRequest) GetNumRooms() *int32 {
	return s.NumRooms
}

func (s *TravelokaRoomListRequest) GetProviderHotelId() *string {
	return s.ProviderHotelId
}

func (s *TravelokaRoomListRequest) GetProviderHotelRoomId() *string {
	return s.ProviderHotelRoomId
}

func (s *TravelokaRoomListRequest) GetRateTypes() []*string {
	return s.RateTypes
}

func (s *TravelokaRoomListRequest) SetAccountNo(v int64) *TravelokaRoomListRequest {
	s.AccountNo = &v
	return s
}

func (s *TravelokaRoomListRequest) SetAvailabilityToken(v string) *TravelokaRoomListRequest {
	s.AvailabilityToken = &v
	return s
}

func (s *TravelokaRoomListRequest) SetCache(v bool) *TravelokaRoomListRequest {
	s.Cache = &v
	return s
}

func (s *TravelokaRoomListRequest) SetCheckInDate(v string) *TravelokaRoomListRequest {
	s.CheckInDate = &v
	return s
}

func (s *TravelokaRoomListRequest) SetCheckOutDate(v string) *TravelokaRoomListRequest {
	s.CheckOutDate = &v
	return s
}

func (s *TravelokaRoomListRequest) SetChildrenAges(v []*int32) *TravelokaRoomListRequest {
	s.ChildrenAges = v
	return s
}

func (s *TravelokaRoomListRequest) SetCurrency(v string) *TravelokaRoomListRequest {
	s.Currency = &v
	return s
}

func (s *TravelokaRoomListRequest) SetLocale(v string) *TravelokaRoomListRequest {
	s.Locale = &v
	return s
}

func (s *TravelokaRoomListRequest) SetNumAdults(v int32) *TravelokaRoomListRequest {
	s.NumAdults = &v
	return s
}

func (s *TravelokaRoomListRequest) SetNumChildren(v int32) *TravelokaRoomListRequest {
	s.NumChildren = &v
	return s
}

func (s *TravelokaRoomListRequest) SetNumRooms(v int32) *TravelokaRoomListRequest {
	s.NumRooms = &v
	return s
}

func (s *TravelokaRoomListRequest) SetProviderHotelId(v string) *TravelokaRoomListRequest {
	s.ProviderHotelId = &v
	return s
}

func (s *TravelokaRoomListRequest) SetProviderHotelRoomId(v string) *TravelokaRoomListRequest {
	s.ProviderHotelRoomId = &v
	return s
}

func (s *TravelokaRoomListRequest) SetRateTypes(v []*string) *TravelokaRoomListRequest {
	s.RateTypes = v
	return s
}

func (s *TravelokaRoomListRequest) Validate() error {
	return dara.Validate(s)
}
