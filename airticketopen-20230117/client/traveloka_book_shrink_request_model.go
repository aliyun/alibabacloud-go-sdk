// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaBookShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckInDate(v string) *TravelokaBookShrinkRequest
	GetCheckInDate() *string
	SetCheckOutDate(v string) *TravelokaBookShrinkRequest
	GetCheckOutDate() *string
	SetChildrenAgesShrink(v string) *TravelokaBookShrinkRequest
	GetChildrenAgesShrink() *string
	SetContactShrink(v string) *TravelokaBookShrinkRequest
	GetContactShrink() *string
	SetGuestsShrink(v string) *TravelokaBookShrinkRequest
	GetGuestsShrink() *string
	SetNumAdults(v int32) *TravelokaBookShrinkRequest
	GetNumAdults() *int32
	SetNumChildren(v int32) *TravelokaBookShrinkRequest
	GetNumChildren() *int32
	SetNumRooms(v int32) *TravelokaBookShrinkRequest
	GetNumRooms() *int32
	SetProviderHotelId(v string) *TravelokaBookShrinkRequest
	GetProviderHotelId() *string
	SetRoomSpecsShrink(v string) *TravelokaBookShrinkRequest
	GetRoomSpecsShrink() *string
	SetSpecialRequest(v string) *TravelokaBookShrinkRequest
	GetSpecialRequest() *string
	SetUniqueId(v string) *TravelokaBookShrinkRequest
	GetUniqueId() *string
}

type TravelokaBookShrinkRequest struct {
	// example:
	//
	// 2026-11-01
	CheckInDate *string `json:"checkInDate,omitempty" xml:"checkInDate,omitempty"`
	// example:
	//
	// 2026-11-03
	CheckOutDate *string `json:"checkOutDate,omitempty" xml:"checkOutDate,omitempty"`
	// example:
	//
	// [8]
	ChildrenAgesShrink *string `json:"childrenAges,omitempty" xml:"childrenAges,omitempty"`
	ContactShrink      *string `json:"contact,omitempty" xml:"contact,omitempty"`
	GuestsShrink       *string `json:"guests,omitempty" xml:"guests,omitempty"`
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
	// This parameter is required.
	//
	// example:
	//
	// H001
	ProviderHotelId *string `json:"providerHotelId,omitempty" xml:"providerHotelId,omitempty"`
	// This parameter is required.
	RoomSpecsShrink *string `json:"roomSpecs,omitempty" xml:"roomSpecs,omitempty"`
	SpecialRequest  *string `json:"specialRequest,omitempty" xml:"specialRequest,omitempty"`
	// example:
	//
	// U1
	UniqueId *string `json:"uniqueId,omitempty" xml:"uniqueId,omitempty"`
}

func (s TravelokaBookShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookShrinkRequest) GoString() string {
	return s.String()
}

func (s *TravelokaBookShrinkRequest) GetCheckInDate() *string {
	return s.CheckInDate
}

func (s *TravelokaBookShrinkRequest) GetCheckOutDate() *string {
	return s.CheckOutDate
}

func (s *TravelokaBookShrinkRequest) GetChildrenAgesShrink() *string {
	return s.ChildrenAgesShrink
}

func (s *TravelokaBookShrinkRequest) GetContactShrink() *string {
	return s.ContactShrink
}

func (s *TravelokaBookShrinkRequest) GetGuestsShrink() *string {
	return s.GuestsShrink
}

func (s *TravelokaBookShrinkRequest) GetNumAdults() *int32 {
	return s.NumAdults
}

func (s *TravelokaBookShrinkRequest) GetNumChildren() *int32 {
	return s.NumChildren
}

func (s *TravelokaBookShrinkRequest) GetNumRooms() *int32 {
	return s.NumRooms
}

func (s *TravelokaBookShrinkRequest) GetProviderHotelId() *string {
	return s.ProviderHotelId
}

func (s *TravelokaBookShrinkRequest) GetRoomSpecsShrink() *string {
	return s.RoomSpecsShrink
}

func (s *TravelokaBookShrinkRequest) GetSpecialRequest() *string {
	return s.SpecialRequest
}

func (s *TravelokaBookShrinkRequest) GetUniqueId() *string {
	return s.UniqueId
}

func (s *TravelokaBookShrinkRequest) SetCheckInDate(v string) *TravelokaBookShrinkRequest {
	s.CheckInDate = &v
	return s
}

func (s *TravelokaBookShrinkRequest) SetCheckOutDate(v string) *TravelokaBookShrinkRequest {
	s.CheckOutDate = &v
	return s
}

func (s *TravelokaBookShrinkRequest) SetChildrenAgesShrink(v string) *TravelokaBookShrinkRequest {
	s.ChildrenAgesShrink = &v
	return s
}

func (s *TravelokaBookShrinkRequest) SetContactShrink(v string) *TravelokaBookShrinkRequest {
	s.ContactShrink = &v
	return s
}

func (s *TravelokaBookShrinkRequest) SetGuestsShrink(v string) *TravelokaBookShrinkRequest {
	s.GuestsShrink = &v
	return s
}

func (s *TravelokaBookShrinkRequest) SetNumAdults(v int32) *TravelokaBookShrinkRequest {
	s.NumAdults = &v
	return s
}

func (s *TravelokaBookShrinkRequest) SetNumChildren(v int32) *TravelokaBookShrinkRequest {
	s.NumChildren = &v
	return s
}

func (s *TravelokaBookShrinkRequest) SetNumRooms(v int32) *TravelokaBookShrinkRequest {
	s.NumRooms = &v
	return s
}

func (s *TravelokaBookShrinkRequest) SetProviderHotelId(v string) *TravelokaBookShrinkRequest {
	s.ProviderHotelId = &v
	return s
}

func (s *TravelokaBookShrinkRequest) SetRoomSpecsShrink(v string) *TravelokaBookShrinkRequest {
	s.RoomSpecsShrink = &v
	return s
}

func (s *TravelokaBookShrinkRequest) SetSpecialRequest(v string) *TravelokaBookShrinkRequest {
	s.SpecialRequest = &v
	return s
}

func (s *TravelokaBookShrinkRequest) SetUniqueId(v string) *TravelokaBookShrinkRequest {
	s.UniqueId = &v
	return s
}

func (s *TravelokaBookShrinkRequest) Validate() error {
	return dara.Validate(s)
}
