// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaIssueRequest interface {
	dara.Model
	String() string
	GoString() string
	SetHotelBooking(v *TravelokaIssueRequestHotelBooking) *TravelokaIssueRequest
	GetHotelBooking() *TravelokaIssueRequestHotelBooking
}

type TravelokaIssueRequest struct {
	HotelBooking *TravelokaIssueRequestHotelBooking `json:"hotelBooking,omitempty" xml:"hotelBooking,omitempty" type:"Struct"`
}

func (s TravelokaIssueRequest) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueRequest) GoString() string {
	return s.String()
}

func (s *TravelokaIssueRequest) GetHotelBooking() *TravelokaIssueRequestHotelBooking {
	return s.HotelBooking
}

func (s *TravelokaIssueRequest) SetHotelBooking(v *TravelokaIssueRequestHotelBooking) *TravelokaIssueRequest {
	s.HotelBooking = v
	return s
}

func (s *TravelokaIssueRequest) Validate() error {
	if s.HotelBooking != nil {
		if err := s.HotelBooking.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaIssueRequestHotelBooking struct {
	// example:
	//
	// IO1
	BookingToken *string `json:"bookingToken,omitempty" xml:"bookingToken,omitempty"`
	// example:
	//
	// H001
	ProviderHotelId *string                                   `json:"providerHotelId,omitempty" xml:"providerHotelId,omitempty"`
	Rooms           []*TravelokaIssueRequestHotelBookingRooms `json:"rooms,omitempty" xml:"rooms,omitempty" type:"Repeated"`
	// example:
	//
	// U1
	UniqueId *string `json:"uniqueId,omitempty" xml:"uniqueId,omitempty"`
}

func (s TravelokaIssueRequestHotelBooking) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueRequestHotelBooking) GoString() string {
	return s.String()
}

func (s *TravelokaIssueRequestHotelBooking) GetBookingToken() *string {
	return s.BookingToken
}

func (s *TravelokaIssueRequestHotelBooking) GetProviderHotelId() *string {
	return s.ProviderHotelId
}

func (s *TravelokaIssueRequestHotelBooking) GetRooms() []*TravelokaIssueRequestHotelBookingRooms {
	return s.Rooms
}

func (s *TravelokaIssueRequestHotelBooking) GetUniqueId() *string {
	return s.UniqueId
}

func (s *TravelokaIssueRequestHotelBooking) SetBookingToken(v string) *TravelokaIssueRequestHotelBooking {
	s.BookingToken = &v
	return s
}

func (s *TravelokaIssueRequestHotelBooking) SetProviderHotelId(v string) *TravelokaIssueRequestHotelBooking {
	s.ProviderHotelId = &v
	return s
}

func (s *TravelokaIssueRequestHotelBooking) SetRooms(v []*TravelokaIssueRequestHotelBookingRooms) *TravelokaIssueRequestHotelBooking {
	s.Rooms = v
	return s
}

func (s *TravelokaIssueRequestHotelBooking) SetUniqueId(v string) *TravelokaIssueRequestHotelBooking {
	s.UniqueId = &v
	return s
}

func (s *TravelokaIssueRequestHotelBooking) Validate() error {
	if s.Rooms != nil {
		for _, item := range s.Rooms {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type TravelokaIssueRequestHotelBookingRooms struct {
	// example:
	//
	// T1
	AvailabilityToken *string                                                  `json:"availabilityToken,omitempty" xml:"availabilityToken,omitempty"`
	GuestInfo         *TravelokaIssueRequestHotelBookingRoomsGuestInfo         `json:"guestInfo,omitempty" xml:"guestInfo,omitempty" type:"Struct"`
	PerRoomBookedRate *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate `json:"perRoomBookedRate,omitempty" xml:"perRoomBookedRate,omitempty" type:"Struct"`
	// example:
	//
	// R001
	ProviderHotelRoomId *string `json:"providerHotelRoomId,omitempty" xml:"providerHotelRoomId,omitempty"`
}

func (s TravelokaIssueRequestHotelBookingRooms) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueRequestHotelBookingRooms) GoString() string {
	return s.String()
}

func (s *TravelokaIssueRequestHotelBookingRooms) GetAvailabilityToken() *string {
	return s.AvailabilityToken
}

func (s *TravelokaIssueRequestHotelBookingRooms) GetGuestInfo() *TravelokaIssueRequestHotelBookingRoomsGuestInfo {
	return s.GuestInfo
}

func (s *TravelokaIssueRequestHotelBookingRooms) GetPerRoomBookedRate() *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate {
	return s.PerRoomBookedRate
}

func (s *TravelokaIssueRequestHotelBookingRooms) GetProviderHotelRoomId() *string {
	return s.ProviderHotelRoomId
}

func (s *TravelokaIssueRequestHotelBookingRooms) SetAvailabilityToken(v string) *TravelokaIssueRequestHotelBookingRooms {
	s.AvailabilityToken = &v
	return s
}

func (s *TravelokaIssueRequestHotelBookingRooms) SetGuestInfo(v *TravelokaIssueRequestHotelBookingRoomsGuestInfo) *TravelokaIssueRequestHotelBookingRooms {
	s.GuestInfo = v
	return s
}

func (s *TravelokaIssueRequestHotelBookingRooms) SetPerRoomBookedRate(v *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate) *TravelokaIssueRequestHotelBookingRooms {
	s.PerRoomBookedRate = v
	return s
}

func (s *TravelokaIssueRequestHotelBookingRooms) SetProviderHotelRoomId(v string) *TravelokaIssueRequestHotelBookingRooms {
	s.ProviderHotelRoomId = &v
	return s
}

func (s *TravelokaIssueRequestHotelBookingRooms) Validate() error {
	if s.GuestInfo != nil {
		if err := s.GuestInfo.Validate(); err != nil {
			return err
		}
	}
	if s.PerRoomBookedRate != nil {
		if err := s.PerRoomBookedRate.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaIssueRequestHotelBookingRoomsGuestInfo struct {
	Guests []*TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests `json:"guests,omitempty" xml:"guests,omitempty" type:"Repeated"`
	// example:
	//
	// 2
	NumAdults *int32 `json:"numAdults,omitempty" xml:"numAdults,omitempty"`
	// example:
	//
	// 0
	NumChildren *int32 `json:"numChildren,omitempty" xml:"numChildren,omitempty"`
}

func (s TravelokaIssueRequestHotelBookingRoomsGuestInfo) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueRequestHotelBookingRoomsGuestInfo) GoString() string {
	return s.String()
}

func (s *TravelokaIssueRequestHotelBookingRoomsGuestInfo) GetGuests() []*TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests {
	return s.Guests
}

func (s *TravelokaIssueRequestHotelBookingRoomsGuestInfo) GetNumAdults() *int32 {
	return s.NumAdults
}

func (s *TravelokaIssueRequestHotelBookingRoomsGuestInfo) GetNumChildren() *int32 {
	return s.NumChildren
}

func (s *TravelokaIssueRequestHotelBookingRoomsGuestInfo) SetGuests(v []*TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests) *TravelokaIssueRequestHotelBookingRoomsGuestInfo {
	s.Guests = v
	return s
}

func (s *TravelokaIssueRequestHotelBookingRoomsGuestInfo) SetNumAdults(v int32) *TravelokaIssueRequestHotelBookingRoomsGuestInfo {
	s.NumAdults = &v
	return s
}

func (s *TravelokaIssueRequestHotelBookingRoomsGuestInfo) SetNumChildren(v int32) *TravelokaIssueRequestHotelBookingRoomsGuestInfo {
	s.NumChildren = &v
	return s
}

func (s *TravelokaIssueRequestHotelBookingRoomsGuestInfo) Validate() error {
	if s.Guests != nil {
		for _, item := range s.Guests {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests struct {
	TracerId *string `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
	// example:
	//
	// Jane
	FirstName *string `json:"firstName,omitempty" xml:"firstName,omitempty"`
	// example:
	//
	// Doe
	LastName *string `json:"lastName,omitempty" xml:"lastName,omitempty"`
	// example:
	//
	// MR
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
}

func (s TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests) GoString() string {
	return s.String()
}

func (s *TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests) GetFirstName() *string {
	return s.FirstName
}

func (s *TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests) GetLastName() *string {
	return s.LastName
}

func (s *TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests) GetTitle() *string {
	return s.Title
}

func (s *TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests) SetTracerId(v string) *TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests {
	s.TracerId = &v
	return s
}

func (s *TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests) SetFirstName(v string) *TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests {
	s.FirstName = &v
	return s
}

func (s *TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests) SetLastName(v string) *TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests {
	s.LastName = &v
	return s
}

func (s *TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests) SetTitle(v string) *TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests {
	s.Title = &v
	return s
}

func (s *TravelokaIssueRequestHotelBookingRoomsGuestInfoGuests) Validate() error {
	return dara.Validate(s)
}

type TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate struct {
	TracerId *string `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
	// example:
	//
	// USD
	Currency *string `json:"currency,omitempty" xml:"currency,omitempty"`
	// example:
	//
	// 0
	Fees *float64 `json:"fees,omitempty" xml:"fees,omitempty"`
	// example:
	//
	// 0
	Taxes *float64 `json:"taxes,omitempty" xml:"taxes,omitempty"`
	// example:
	//
	// 100.00
	TotalFare *float64 `json:"totalFare,omitempty" xml:"totalFare,omitempty"`
}

func (s TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate) GoString() string {
	return s.String()
}

func (s *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate) GetFees() *float64 {
	return s.Fees
}

func (s *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate) GetTaxes() *float64 {
	return s.Taxes
}

func (s *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate) GetTotalFare() *float64 {
	return s.TotalFare
}

func (s *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate) SetTracerId(v string) *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate {
	s.TracerId = &v
	return s
}

func (s *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate) SetCurrency(v string) *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate {
	s.Currency = &v
	return s
}

func (s *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate) SetFees(v float64) *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate {
	s.Fees = &v
	return s
}

func (s *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate) SetTaxes(v float64) *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate {
	s.Taxes = &v
	return s
}

func (s *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate) SetTotalFare(v float64) *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate {
	s.TotalFare = &v
	return s
}

func (s *TravelokaIssueRequestHotelBookingRoomsPerRoomBookedRate) Validate() error {
	return dara.Validate(s)
}
