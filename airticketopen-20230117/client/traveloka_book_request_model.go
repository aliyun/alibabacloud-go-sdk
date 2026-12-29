// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaBookRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckInDate(v string) *TravelokaBookRequest
	GetCheckInDate() *string
	SetCheckOutDate(v string) *TravelokaBookRequest
	GetCheckOutDate() *string
	SetChildrenAges(v []*int32) *TravelokaBookRequest
	GetChildrenAges() []*int32
	SetContact(v *TravelokaBookRequestContact) *TravelokaBookRequest
	GetContact() *TravelokaBookRequestContact
	SetGuests(v []*TravelokaBookRequestGuests) *TravelokaBookRequest
	GetGuests() []*TravelokaBookRequestGuests
	SetNumAdults(v int32) *TravelokaBookRequest
	GetNumAdults() *int32
	SetNumChildren(v int32) *TravelokaBookRequest
	GetNumChildren() *int32
	SetNumRooms(v int32) *TravelokaBookRequest
	GetNumRooms() *int32
	SetProviderHotelId(v string) *TravelokaBookRequest
	GetProviderHotelId() *string
	SetRoomSpecs(v []*TravelokaBookRequestRoomSpecs) *TravelokaBookRequest
	GetRoomSpecs() []*TravelokaBookRequestRoomSpecs
	SetSpecialRequest(v string) *TravelokaBookRequest
	GetSpecialRequest() *string
	SetUniqueId(v string) *TravelokaBookRequest
	GetUniqueId() *string
}

type TravelokaBookRequest struct {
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
	ChildrenAges []*int32                      `json:"childrenAges,omitempty" xml:"childrenAges,omitempty" type:"Repeated"`
	Contact      *TravelokaBookRequestContact  `json:"contact,omitempty" xml:"contact,omitempty" type:"Struct"`
	Guests       []*TravelokaBookRequestGuests `json:"guests,omitempty" xml:"guests,omitempty" type:"Repeated"`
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
	RoomSpecs      []*TravelokaBookRequestRoomSpecs `json:"roomSpecs,omitempty" xml:"roomSpecs,omitempty" type:"Repeated"`
	SpecialRequest *string                          `json:"specialRequest,omitempty" xml:"specialRequest,omitempty"`
	// example:
	//
	// U1
	UniqueId *string `json:"uniqueId,omitempty" xml:"uniqueId,omitempty"`
}

func (s TravelokaBookRequest) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookRequest) GoString() string {
	return s.String()
}

func (s *TravelokaBookRequest) GetCheckInDate() *string {
	return s.CheckInDate
}

func (s *TravelokaBookRequest) GetCheckOutDate() *string {
	return s.CheckOutDate
}

func (s *TravelokaBookRequest) GetChildrenAges() []*int32 {
	return s.ChildrenAges
}

func (s *TravelokaBookRequest) GetContact() *TravelokaBookRequestContact {
	return s.Contact
}

func (s *TravelokaBookRequest) GetGuests() []*TravelokaBookRequestGuests {
	return s.Guests
}

func (s *TravelokaBookRequest) GetNumAdults() *int32 {
	return s.NumAdults
}

func (s *TravelokaBookRequest) GetNumChildren() *int32 {
	return s.NumChildren
}

func (s *TravelokaBookRequest) GetNumRooms() *int32 {
	return s.NumRooms
}

func (s *TravelokaBookRequest) GetProviderHotelId() *string {
	return s.ProviderHotelId
}

func (s *TravelokaBookRequest) GetRoomSpecs() []*TravelokaBookRequestRoomSpecs {
	return s.RoomSpecs
}

func (s *TravelokaBookRequest) GetSpecialRequest() *string {
	return s.SpecialRequest
}

func (s *TravelokaBookRequest) GetUniqueId() *string {
	return s.UniqueId
}

func (s *TravelokaBookRequest) SetCheckInDate(v string) *TravelokaBookRequest {
	s.CheckInDate = &v
	return s
}

func (s *TravelokaBookRequest) SetCheckOutDate(v string) *TravelokaBookRequest {
	s.CheckOutDate = &v
	return s
}

func (s *TravelokaBookRequest) SetChildrenAges(v []*int32) *TravelokaBookRequest {
	s.ChildrenAges = v
	return s
}

func (s *TravelokaBookRequest) SetContact(v *TravelokaBookRequestContact) *TravelokaBookRequest {
	s.Contact = v
	return s
}

func (s *TravelokaBookRequest) SetGuests(v []*TravelokaBookRequestGuests) *TravelokaBookRequest {
	s.Guests = v
	return s
}

func (s *TravelokaBookRequest) SetNumAdults(v int32) *TravelokaBookRequest {
	s.NumAdults = &v
	return s
}

func (s *TravelokaBookRequest) SetNumChildren(v int32) *TravelokaBookRequest {
	s.NumChildren = &v
	return s
}

func (s *TravelokaBookRequest) SetNumRooms(v int32) *TravelokaBookRequest {
	s.NumRooms = &v
	return s
}

func (s *TravelokaBookRequest) SetProviderHotelId(v string) *TravelokaBookRequest {
	s.ProviderHotelId = &v
	return s
}

func (s *TravelokaBookRequest) SetRoomSpecs(v []*TravelokaBookRequestRoomSpecs) *TravelokaBookRequest {
	s.RoomSpecs = v
	return s
}

func (s *TravelokaBookRequest) SetSpecialRequest(v string) *TravelokaBookRequest {
	s.SpecialRequest = &v
	return s
}

func (s *TravelokaBookRequest) SetUniqueId(v string) *TravelokaBookRequest {
	s.UniqueId = &v
	return s
}

func (s *TravelokaBookRequest) Validate() error {
	if s.Contact != nil {
		if err := s.Contact.Validate(); err != nil {
			return err
		}
	}
	if s.Guests != nil {
		for _, item := range s.Guests {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RoomSpecs != nil {
		for _, item := range s.RoomSpecs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type TravelokaBookRequestContact struct {
	TracerId *string `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
	// example:
	//
	// john@example.com
	Email *string `json:"email,omitempty" xml:"email,omitempty"`
	// example:
	//
	// John
	FirstName *string `json:"firstName,omitempty" xml:"firstName,omitempty"`
	// example:
	//
	// Doe
	LastName *string `json:"lastName,omitempty" xml:"lastName,omitempty"`
	// example:
	//
	// MR
	PersonTitle *string `json:"personTitle,omitempty" xml:"personTitle,omitempty"`
	// example:
	//
	// ["+628123456789"]
	Phone []*string `json:"phone,omitempty" xml:"phone,omitempty" type:"Repeated"`
}

func (s TravelokaBookRequestContact) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookRequestContact) GoString() string {
	return s.String()
}

func (s *TravelokaBookRequestContact) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookRequestContact) GetEmail() *string {
	return s.Email
}

func (s *TravelokaBookRequestContact) GetFirstName() *string {
	return s.FirstName
}

func (s *TravelokaBookRequestContact) GetLastName() *string {
	return s.LastName
}

func (s *TravelokaBookRequestContact) GetPersonTitle() *string {
	return s.PersonTitle
}

func (s *TravelokaBookRequestContact) GetPhone() []*string {
	return s.Phone
}

func (s *TravelokaBookRequestContact) SetTracerId(v string) *TravelokaBookRequestContact {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookRequestContact) SetEmail(v string) *TravelokaBookRequestContact {
	s.Email = &v
	return s
}

func (s *TravelokaBookRequestContact) SetFirstName(v string) *TravelokaBookRequestContact {
	s.FirstName = &v
	return s
}

func (s *TravelokaBookRequestContact) SetLastName(v string) *TravelokaBookRequestContact {
	s.LastName = &v
	return s
}

func (s *TravelokaBookRequestContact) SetPersonTitle(v string) *TravelokaBookRequestContact {
	s.PersonTitle = &v
	return s
}

func (s *TravelokaBookRequestContact) SetPhone(v []*string) *TravelokaBookRequestContact {
	s.Phone = v
	return s
}

func (s *TravelokaBookRequestContact) Validate() error {
	return dara.Validate(s)
}

type TravelokaBookRequestGuests struct {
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

func (s TravelokaBookRequestGuests) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookRequestGuests) GoString() string {
	return s.String()
}

func (s *TravelokaBookRequestGuests) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookRequestGuests) GetFirstName() *string {
	return s.FirstName
}

func (s *TravelokaBookRequestGuests) GetLastName() *string {
	return s.LastName
}

func (s *TravelokaBookRequestGuests) GetTitle() *string {
	return s.Title
}

func (s *TravelokaBookRequestGuests) SetTracerId(v string) *TravelokaBookRequestGuests {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookRequestGuests) SetFirstName(v string) *TravelokaBookRequestGuests {
	s.FirstName = &v
	return s
}

func (s *TravelokaBookRequestGuests) SetLastName(v string) *TravelokaBookRequestGuests {
	s.LastName = &v
	return s
}

func (s *TravelokaBookRequestGuests) SetTitle(v string) *TravelokaBookRequestGuests {
	s.Title = &v
	return s
}

func (s *TravelokaBookRequestGuests) Validate() error {
	return dara.Validate(s)
}

type TravelokaBookRequestRoomSpecs struct {
	TracerId *string `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// 4b1c2b99-be21-4a08-882a-e8b01a944af8
	AvailabilityToken *string `json:"availabilityToken,omitempty" xml:"availabilityToken,omitempty"`
	// example:
	//
	// false
	BreakfastIncluded *bool `json:"breakfastIncluded,omitempty" xml:"breakfastIncluded,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// R001
	ProviderHotelRoomId *string `json:"providerHotelRoomId,omitempty" xml:"providerHotelRoomId,omitempty"`
	// example:
	//
	// true
	Refundable  *bool                                     `json:"refundable,omitempty" xml:"refundable,omitempty"`
	SellingRate *TravelokaBookRequestRoomSpecsSellingRate `json:"sellingRate,omitempty" xml:"sellingRate,omitempty" type:"Struct"`
	// example:
	//
	// true
	WifiIncluded *bool `json:"wifiIncluded,omitempty" xml:"wifiIncluded,omitempty"`
}

func (s TravelokaBookRequestRoomSpecs) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookRequestRoomSpecs) GoString() string {
	return s.String()
}

func (s *TravelokaBookRequestRoomSpecs) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookRequestRoomSpecs) GetAvailabilityToken() *string {
	return s.AvailabilityToken
}

func (s *TravelokaBookRequestRoomSpecs) GetBreakfastIncluded() *bool {
	return s.BreakfastIncluded
}

func (s *TravelokaBookRequestRoomSpecs) GetProviderHotelRoomId() *string {
	return s.ProviderHotelRoomId
}

func (s *TravelokaBookRequestRoomSpecs) GetRefundable() *bool {
	return s.Refundable
}

func (s *TravelokaBookRequestRoomSpecs) GetSellingRate() *TravelokaBookRequestRoomSpecsSellingRate {
	return s.SellingRate
}

func (s *TravelokaBookRequestRoomSpecs) GetWifiIncluded() *bool {
	return s.WifiIncluded
}

func (s *TravelokaBookRequestRoomSpecs) SetTracerId(v string) *TravelokaBookRequestRoomSpecs {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookRequestRoomSpecs) SetAvailabilityToken(v string) *TravelokaBookRequestRoomSpecs {
	s.AvailabilityToken = &v
	return s
}

func (s *TravelokaBookRequestRoomSpecs) SetBreakfastIncluded(v bool) *TravelokaBookRequestRoomSpecs {
	s.BreakfastIncluded = &v
	return s
}

func (s *TravelokaBookRequestRoomSpecs) SetProviderHotelRoomId(v string) *TravelokaBookRequestRoomSpecs {
	s.ProviderHotelRoomId = &v
	return s
}

func (s *TravelokaBookRequestRoomSpecs) SetRefundable(v bool) *TravelokaBookRequestRoomSpecs {
	s.Refundable = &v
	return s
}

func (s *TravelokaBookRequestRoomSpecs) SetSellingRate(v *TravelokaBookRequestRoomSpecsSellingRate) *TravelokaBookRequestRoomSpecs {
	s.SellingRate = v
	return s
}

func (s *TravelokaBookRequestRoomSpecs) SetWifiIncluded(v bool) *TravelokaBookRequestRoomSpecs {
	s.WifiIncluded = &v
	return s
}

func (s *TravelokaBookRequestRoomSpecs) Validate() error {
	if s.SellingRate != nil {
		if err := s.SellingRate.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaBookRequestRoomSpecsSellingRate struct {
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

func (s TravelokaBookRequestRoomSpecsSellingRate) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookRequestRoomSpecsSellingRate) GoString() string {
	return s.String()
}

func (s *TravelokaBookRequestRoomSpecsSellingRate) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookRequestRoomSpecsSellingRate) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaBookRequestRoomSpecsSellingRate) GetFees() *float64 {
	return s.Fees
}

func (s *TravelokaBookRequestRoomSpecsSellingRate) GetTaxes() *float64 {
	return s.Taxes
}

func (s *TravelokaBookRequestRoomSpecsSellingRate) GetTotalFare() *float64 {
	return s.TotalFare
}

func (s *TravelokaBookRequestRoomSpecsSellingRate) SetTracerId(v string) *TravelokaBookRequestRoomSpecsSellingRate {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookRequestRoomSpecsSellingRate) SetCurrency(v string) *TravelokaBookRequestRoomSpecsSellingRate {
	s.Currency = &v
	return s
}

func (s *TravelokaBookRequestRoomSpecsSellingRate) SetFees(v float64) *TravelokaBookRequestRoomSpecsSellingRate {
	s.Fees = &v
	return s
}

func (s *TravelokaBookRequestRoomSpecsSellingRate) SetTaxes(v float64) *TravelokaBookRequestRoomSpecsSellingRate {
	s.Taxes = &v
	return s
}

func (s *TravelokaBookRequestRoomSpecsSellingRate) SetTotalFare(v float64) *TravelokaBookRequestRoomSpecsSellingRate {
	s.TotalFare = &v
	return s
}

func (s *TravelokaBookRequestRoomSpecsSellingRate) Validate() error {
	return dara.Validate(s)
}
