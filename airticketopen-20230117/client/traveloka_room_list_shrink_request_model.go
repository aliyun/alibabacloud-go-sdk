// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaRoomListShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountNo(v int64) *TravelokaRoomListShrinkRequest
	GetAccountNo() *int64
	SetAvailabilityToken(v string) *TravelokaRoomListShrinkRequest
	GetAvailabilityToken() *string
	SetCache(v bool) *TravelokaRoomListShrinkRequest
	GetCache() *bool
	SetCheckInDate(v string) *TravelokaRoomListShrinkRequest
	GetCheckInDate() *string
	SetCheckOutDate(v string) *TravelokaRoomListShrinkRequest
	GetCheckOutDate() *string
	SetChildrenAgesShrink(v string) *TravelokaRoomListShrinkRequest
	GetChildrenAgesShrink() *string
	SetCurrency(v string) *TravelokaRoomListShrinkRequest
	GetCurrency() *string
	SetLocale(v string) *TravelokaRoomListShrinkRequest
	GetLocale() *string
	SetNumAdults(v int32) *TravelokaRoomListShrinkRequest
	GetNumAdults() *int32
	SetNumChildren(v int32) *TravelokaRoomListShrinkRequest
	GetNumChildren() *int32
	SetNumRooms(v int32) *TravelokaRoomListShrinkRequest
	GetNumRooms() *int32
	SetProviderHotelId(v string) *TravelokaRoomListShrinkRequest
	GetProviderHotelId() *string
	SetProviderHotelRoomId(v string) *TravelokaRoomListShrinkRequest
	GetProviderHotelRoomId() *string
	SetRateTypesShrink(v string) *TravelokaRoomListShrinkRequest
	GetRateTypesShrink() *string
}

type TravelokaRoomListShrinkRequest struct {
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
	ChildrenAgesShrink *string `json:"childrenAges,omitempty" xml:"childrenAges,omitempty"`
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
	RateTypesShrink *string `json:"rateTypes,omitempty" xml:"rateTypes,omitempty"`
}

func (s TravelokaRoomListShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s TravelokaRoomListShrinkRequest) GoString() string {
	return s.String()
}

func (s *TravelokaRoomListShrinkRequest) GetAccountNo() *int64 {
	return s.AccountNo
}

func (s *TravelokaRoomListShrinkRequest) GetAvailabilityToken() *string {
	return s.AvailabilityToken
}

func (s *TravelokaRoomListShrinkRequest) GetCache() *bool {
	return s.Cache
}

func (s *TravelokaRoomListShrinkRequest) GetCheckInDate() *string {
	return s.CheckInDate
}

func (s *TravelokaRoomListShrinkRequest) GetCheckOutDate() *string {
	return s.CheckOutDate
}

func (s *TravelokaRoomListShrinkRequest) GetChildrenAgesShrink() *string {
	return s.ChildrenAgesShrink
}

func (s *TravelokaRoomListShrinkRequest) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaRoomListShrinkRequest) GetLocale() *string {
	return s.Locale
}

func (s *TravelokaRoomListShrinkRequest) GetNumAdults() *int32 {
	return s.NumAdults
}

func (s *TravelokaRoomListShrinkRequest) GetNumChildren() *int32 {
	return s.NumChildren
}

func (s *TravelokaRoomListShrinkRequest) GetNumRooms() *int32 {
	return s.NumRooms
}

func (s *TravelokaRoomListShrinkRequest) GetProviderHotelId() *string {
	return s.ProviderHotelId
}

func (s *TravelokaRoomListShrinkRequest) GetProviderHotelRoomId() *string {
	return s.ProviderHotelRoomId
}

func (s *TravelokaRoomListShrinkRequest) GetRateTypesShrink() *string {
	return s.RateTypesShrink
}

func (s *TravelokaRoomListShrinkRequest) SetAccountNo(v int64) *TravelokaRoomListShrinkRequest {
	s.AccountNo = &v
	return s
}

func (s *TravelokaRoomListShrinkRequest) SetAvailabilityToken(v string) *TravelokaRoomListShrinkRequest {
	s.AvailabilityToken = &v
	return s
}

func (s *TravelokaRoomListShrinkRequest) SetCache(v bool) *TravelokaRoomListShrinkRequest {
	s.Cache = &v
	return s
}

func (s *TravelokaRoomListShrinkRequest) SetCheckInDate(v string) *TravelokaRoomListShrinkRequest {
	s.CheckInDate = &v
	return s
}

func (s *TravelokaRoomListShrinkRequest) SetCheckOutDate(v string) *TravelokaRoomListShrinkRequest {
	s.CheckOutDate = &v
	return s
}

func (s *TravelokaRoomListShrinkRequest) SetChildrenAgesShrink(v string) *TravelokaRoomListShrinkRequest {
	s.ChildrenAgesShrink = &v
	return s
}

func (s *TravelokaRoomListShrinkRequest) SetCurrency(v string) *TravelokaRoomListShrinkRequest {
	s.Currency = &v
	return s
}

func (s *TravelokaRoomListShrinkRequest) SetLocale(v string) *TravelokaRoomListShrinkRequest {
	s.Locale = &v
	return s
}

func (s *TravelokaRoomListShrinkRequest) SetNumAdults(v int32) *TravelokaRoomListShrinkRequest {
	s.NumAdults = &v
	return s
}

func (s *TravelokaRoomListShrinkRequest) SetNumChildren(v int32) *TravelokaRoomListShrinkRequest {
	s.NumChildren = &v
	return s
}

func (s *TravelokaRoomListShrinkRequest) SetNumRooms(v int32) *TravelokaRoomListShrinkRequest {
	s.NumRooms = &v
	return s
}

func (s *TravelokaRoomListShrinkRequest) SetProviderHotelId(v string) *TravelokaRoomListShrinkRequest {
	s.ProviderHotelId = &v
	return s
}

func (s *TravelokaRoomListShrinkRequest) SetProviderHotelRoomId(v string) *TravelokaRoomListShrinkRequest {
	s.ProviderHotelRoomId = &v
	return s
}

func (s *TravelokaRoomListShrinkRequest) SetRateTypesShrink(v string) *TravelokaRoomListShrinkRequest {
	s.RateTypesShrink = &v
	return s
}

func (s *TravelokaRoomListShrinkRequest) Validate() error {
	return dara.Validate(s)
}
