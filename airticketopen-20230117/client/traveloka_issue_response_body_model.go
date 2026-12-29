// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaIssueResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *TravelokaIssueResponseBodyData) *TravelokaIssueResponseBody
	GetData() *TravelokaIssueResponseBodyData
	SetErrorCode(v string) *TravelokaIssueResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *TravelokaIssueResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *TravelokaIssueResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TravelokaIssueResponseBody
	GetSuccess() *bool
	SetTracerId(v string) *TravelokaIssueResponseBody
	GetTracerId() *string
}

type TravelokaIssueResponseBody struct {
	Data *TravelokaIssueResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// example:
	//
	// CreateOrderFailed
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// example:
	//
	// 创建订单失败
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// example:
	//
	// 260E4F99-983D-1919-834C-5C42E98E5B2B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// example:
	//
	// true
	Success  *bool   `json:"Success,omitempty" xml:"Success,omitempty"`
	TracerId *string `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
}

func (s TravelokaIssueResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueResponseBody) GoString() string {
	return s.String()
}

func (s *TravelokaIssueResponseBody) GetData() *TravelokaIssueResponseBodyData {
	return s.Data
}

func (s *TravelokaIssueResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *TravelokaIssueResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *TravelokaIssueResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TravelokaIssueResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TravelokaIssueResponseBody) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaIssueResponseBody) SetData(v *TravelokaIssueResponseBodyData) *TravelokaIssueResponseBody {
	s.Data = v
	return s
}

func (s *TravelokaIssueResponseBody) SetErrorCode(v string) *TravelokaIssueResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *TravelokaIssueResponseBody) SetErrorMsg(v string) *TravelokaIssueResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *TravelokaIssueResponseBody) SetRequestId(v string) *TravelokaIssueResponseBody {
	s.RequestId = &v
	return s
}

func (s *TravelokaIssueResponseBody) SetSuccess(v bool) *TravelokaIssueResponseBody {
	s.Success = &v
	return s
}

func (s *TravelokaIssueResponseBody) SetTracerId(v string) *TravelokaIssueResponseBody {
	s.TracerId = &v
	return s
}

func (s *TravelokaIssueResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaIssueResponseBodyData struct {
	TracerId *string                                `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
	Booking  *TravelokaIssueResponseBodyDataBooking `json:"booking,omitempty" xml:"booking,omitempty" type:"Struct"`
	// example:
	//
	// SOLD_OUT
	FailureReason *string `json:"failureReason,omitempty" xml:"failureReason,omitempty"`
	// example:
	//
	// OK
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s TravelokaIssueResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueResponseBodyData) GoString() string {
	return s.String()
}

func (s *TravelokaIssueResponseBodyData) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaIssueResponseBodyData) GetBooking() *TravelokaIssueResponseBodyDataBooking {
	return s.Booking
}

func (s *TravelokaIssueResponseBodyData) GetFailureReason() *string {
	return s.FailureReason
}

func (s *TravelokaIssueResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *TravelokaIssueResponseBodyData) SetTracerId(v string) *TravelokaIssueResponseBodyData {
	s.TracerId = &v
	return s
}

func (s *TravelokaIssueResponseBodyData) SetBooking(v *TravelokaIssueResponseBodyDataBooking) *TravelokaIssueResponseBodyData {
	s.Booking = v
	return s
}

func (s *TravelokaIssueResponseBodyData) SetFailureReason(v string) *TravelokaIssueResponseBodyData {
	s.FailureReason = &v
	return s
}

func (s *TravelokaIssueResponseBodyData) SetStatus(v string) *TravelokaIssueResponseBodyData {
	s.Status = &v
	return s
}

func (s *TravelokaIssueResponseBodyData) Validate() error {
	if s.Booking != nil {
		if err := s.Booking.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaIssueResponseBodyDataBooking struct {
	// example:
	//
	// ON123456
	IssuanceId *string `json:"issuanceId,omitempty" xml:"issuanceId,omitempty"`
	// example:
	//
	// H001
	ProviderHotelId *string                                       `json:"providerHotelId,omitempty" xml:"providerHotelId,omitempty"`
	Rooms           []*TravelokaIssueResponseBodyDataBookingRooms `json:"rooms,omitempty" xml:"rooms,omitempty" type:"Repeated"`
	// example:
	//
	// FLIGGY_GLOBAL_HOTEL
	SourceProvider *string `json:"sourceProvider,omitempty" xml:"sourceProvider,omitempty"`
	// example:
	//
	// U1
	UniqueId *string `json:"uniqueId,omitempty" xml:"uniqueId,omitempty"`
}

func (s TravelokaIssueResponseBodyDataBooking) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueResponseBodyDataBooking) GoString() string {
	return s.String()
}

func (s *TravelokaIssueResponseBodyDataBooking) GetIssuanceId() *string {
	return s.IssuanceId
}

func (s *TravelokaIssueResponseBodyDataBooking) GetProviderHotelId() *string {
	return s.ProviderHotelId
}

func (s *TravelokaIssueResponseBodyDataBooking) GetRooms() []*TravelokaIssueResponseBodyDataBookingRooms {
	return s.Rooms
}

func (s *TravelokaIssueResponseBodyDataBooking) GetSourceProvider() *string {
	return s.SourceProvider
}

func (s *TravelokaIssueResponseBodyDataBooking) GetUniqueId() *string {
	return s.UniqueId
}

func (s *TravelokaIssueResponseBodyDataBooking) SetIssuanceId(v string) *TravelokaIssueResponseBodyDataBooking {
	s.IssuanceId = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBooking) SetProviderHotelId(v string) *TravelokaIssueResponseBodyDataBooking {
	s.ProviderHotelId = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBooking) SetRooms(v []*TravelokaIssueResponseBodyDataBookingRooms) *TravelokaIssueResponseBodyDataBooking {
	s.Rooms = v
	return s
}

func (s *TravelokaIssueResponseBodyDataBooking) SetSourceProvider(v string) *TravelokaIssueResponseBodyDataBooking {
	s.SourceProvider = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBooking) SetUniqueId(v string) *TravelokaIssueResponseBodyDataBooking {
	s.UniqueId = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBooking) Validate() error {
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

type TravelokaIssueResponseBodyDataBookingRooms struct {
	// example:
	//
	// T1
	AvailabilityToken *string                                              `json:"availabilityToken,omitempty" xml:"availabilityToken,omitempty"`
	GuestInfo         *TravelokaIssueResponseBodyDataBookingRoomsGuestInfo `json:"guestInfo,omitempty" xml:"guestInfo,omitempty" type:"Struct"`
	// example:
	//
	// ON123456-1
	HotelRoomBookingId *string                                                      `json:"hotelRoomBookingId,omitempty" xml:"hotelRoomBookingId,omitempty"`
	PerRoomBookedRate  *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate `json:"perRoomBookedRate,omitempty" xml:"perRoomBookedRate,omitempty" type:"Struct"`
	// example:
	//
	// R001
	ProviderHotelRoomId *string `json:"providerHotelRoomId,omitempty" xml:"providerHotelRoomId,omitempty"`
}

func (s TravelokaIssueResponseBodyDataBookingRooms) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueResponseBodyDataBookingRooms) GoString() string {
	return s.String()
}

func (s *TravelokaIssueResponseBodyDataBookingRooms) GetAvailabilityToken() *string {
	return s.AvailabilityToken
}

func (s *TravelokaIssueResponseBodyDataBookingRooms) GetGuestInfo() *TravelokaIssueResponseBodyDataBookingRoomsGuestInfo {
	return s.GuestInfo
}

func (s *TravelokaIssueResponseBodyDataBookingRooms) GetHotelRoomBookingId() *string {
	return s.HotelRoomBookingId
}

func (s *TravelokaIssueResponseBodyDataBookingRooms) GetPerRoomBookedRate() *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate {
	return s.PerRoomBookedRate
}

func (s *TravelokaIssueResponseBodyDataBookingRooms) GetProviderHotelRoomId() *string {
	return s.ProviderHotelRoomId
}

func (s *TravelokaIssueResponseBodyDataBookingRooms) SetAvailabilityToken(v string) *TravelokaIssueResponseBodyDataBookingRooms {
	s.AvailabilityToken = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBookingRooms) SetGuestInfo(v *TravelokaIssueResponseBodyDataBookingRoomsGuestInfo) *TravelokaIssueResponseBodyDataBookingRooms {
	s.GuestInfo = v
	return s
}

func (s *TravelokaIssueResponseBodyDataBookingRooms) SetHotelRoomBookingId(v string) *TravelokaIssueResponseBodyDataBookingRooms {
	s.HotelRoomBookingId = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBookingRooms) SetPerRoomBookedRate(v *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate) *TravelokaIssueResponseBodyDataBookingRooms {
	s.PerRoomBookedRate = v
	return s
}

func (s *TravelokaIssueResponseBodyDataBookingRooms) SetProviderHotelRoomId(v string) *TravelokaIssueResponseBodyDataBookingRooms {
	s.ProviderHotelRoomId = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBookingRooms) Validate() error {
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

type TravelokaIssueResponseBodyDataBookingRoomsGuestInfo struct {
	Guests []*TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests `json:"guests,omitempty" xml:"guests,omitempty" type:"Repeated"`
	// example:
	//
	// 2
	NumAdults *int32 `json:"numAdults,omitempty" xml:"numAdults,omitempty"`
	// example:
	//
	// 0
	NumChildren *int32 `json:"numChildren,omitempty" xml:"numChildren,omitempty"`
}

func (s TravelokaIssueResponseBodyDataBookingRoomsGuestInfo) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueResponseBodyDataBookingRoomsGuestInfo) GoString() string {
	return s.String()
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsGuestInfo) GetGuests() []*TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests {
	return s.Guests
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsGuestInfo) GetNumAdults() *int32 {
	return s.NumAdults
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsGuestInfo) GetNumChildren() *int32 {
	return s.NumChildren
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsGuestInfo) SetGuests(v []*TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests) *TravelokaIssueResponseBodyDataBookingRoomsGuestInfo {
	s.Guests = v
	return s
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsGuestInfo) SetNumAdults(v int32) *TravelokaIssueResponseBodyDataBookingRoomsGuestInfo {
	s.NumAdults = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsGuestInfo) SetNumChildren(v int32) *TravelokaIssueResponseBodyDataBookingRoomsGuestInfo {
	s.NumChildren = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsGuestInfo) Validate() error {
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

type TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests struct {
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

func (s TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests) GoString() string {
	return s.String()
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests) GetFirstName() *string {
	return s.FirstName
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests) GetLastName() *string {
	return s.LastName
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests) GetTitle() *string {
	return s.Title
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests) SetTracerId(v string) *TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests {
	s.TracerId = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests) SetFirstName(v string) *TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests {
	s.FirstName = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests) SetLastName(v string) *TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests {
	s.LastName = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests) SetTitle(v string) *TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests {
	s.Title = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsGuestInfoGuests) Validate() error {
	return dara.Validate(s)
}

type TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate struct {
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

func (s TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate) GoString() string {
	return s.String()
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate) GetFees() *float64 {
	return s.Fees
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate) GetTaxes() *float64 {
	return s.Taxes
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate) GetTotalFare() *float64 {
	return s.TotalFare
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate) SetTracerId(v string) *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate {
	s.TracerId = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate) SetCurrency(v string) *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate {
	s.Currency = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate) SetFees(v float64) *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate {
	s.Fees = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate) SetTaxes(v float64) *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate {
	s.Taxes = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate) SetTotalFare(v float64) *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate {
	s.TotalFare = &v
	return s
}

func (s *TravelokaIssueResponseBodyDataBookingRoomsPerRoomBookedRate) Validate() error {
	return dara.Validate(s)
}
