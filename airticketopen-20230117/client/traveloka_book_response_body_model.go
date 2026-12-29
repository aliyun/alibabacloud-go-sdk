// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaBookResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *TravelokaBookResponseBodyData) *TravelokaBookResponseBody
	GetData() *TravelokaBookResponseBodyData
	SetErrorCode(v string) *TravelokaBookResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *TravelokaBookResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *TravelokaBookResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TravelokaBookResponseBody
	GetSuccess() *bool
	SetTracerId(v string) *TravelokaBookResponseBody
	GetTracerId() *string
}

type TravelokaBookResponseBody struct {
	Data *TravelokaBookResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s TravelokaBookResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookResponseBody) GoString() string {
	return s.String()
}

func (s *TravelokaBookResponseBody) GetData() *TravelokaBookResponseBodyData {
	return s.Data
}

func (s *TravelokaBookResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *TravelokaBookResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *TravelokaBookResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TravelokaBookResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TravelokaBookResponseBody) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookResponseBody) SetData(v *TravelokaBookResponseBodyData) *TravelokaBookResponseBody {
	s.Data = v
	return s
}

func (s *TravelokaBookResponseBody) SetErrorCode(v string) *TravelokaBookResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *TravelokaBookResponseBody) SetErrorMsg(v string) *TravelokaBookResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *TravelokaBookResponseBody) SetRequestId(v string) *TravelokaBookResponseBody {
	s.RequestId = &v
	return s
}

func (s *TravelokaBookResponseBody) SetSuccess(v bool) *TravelokaBookResponseBody {
	s.Success = &v
	return s
}

func (s *TravelokaBookResponseBody) SetTracerId(v string) *TravelokaBookResponseBody {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaBookResponseBodyData struct {
	TracerId *string                                `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
	BookSpec *TravelokaBookResponseBodyDataBookSpec `json:"bookSpec,omitempty" xml:"bookSpec,omitempty" type:"Struct"`
	// example:
	//
	// IO1
	BookingToken  *string `json:"bookingToken,omitempty" xml:"bookingToken,omitempty"`
	FailureReason *string `json:"failureReason,omitempty" xml:"failureReason,omitempty"`
	// example:
	//
	// OK
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s TravelokaBookResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookResponseBodyData) GoString() string {
	return s.String()
}

func (s *TravelokaBookResponseBodyData) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookResponseBodyData) GetBookSpec() *TravelokaBookResponseBodyDataBookSpec {
	return s.BookSpec
}

func (s *TravelokaBookResponseBodyData) GetBookingToken() *string {
	return s.BookingToken
}

func (s *TravelokaBookResponseBodyData) GetFailureReason() *string {
	return s.FailureReason
}

func (s *TravelokaBookResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *TravelokaBookResponseBodyData) SetTracerId(v string) *TravelokaBookResponseBodyData {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookResponseBodyData) SetBookSpec(v *TravelokaBookResponseBodyDataBookSpec) *TravelokaBookResponseBodyData {
	s.BookSpec = v
	return s
}

func (s *TravelokaBookResponseBodyData) SetBookingToken(v string) *TravelokaBookResponseBodyData {
	s.BookingToken = &v
	return s
}

func (s *TravelokaBookResponseBodyData) SetFailureReason(v string) *TravelokaBookResponseBodyData {
	s.FailureReason = &v
	return s
}

func (s *TravelokaBookResponseBodyData) SetStatus(v string) *TravelokaBookResponseBodyData {
	s.Status = &v
	return s
}

func (s *TravelokaBookResponseBodyData) Validate() error {
	if s.BookSpec != nil {
		if err := s.BookSpec.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaBookResponseBodyDataBookSpec struct {
	TracerId *string `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
	// example:
	//
	// 2026-11-01
	CheckInDate *string `json:"checkInDate,omitempty" xml:"checkInDate,omitempty"`
	// example:
	//
	// 2026-11-03
	CheckOutDate *string                                       `json:"checkOutDate,omitempty" xml:"checkOutDate,omitempty"`
	Contact      *TravelokaBookResponseBodyDataBookSpecContact `json:"contact,omitempty" xml:"contact,omitempty" type:"Struct"`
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
	// PAY_NOW
	RateType        *string                                               `json:"rateType,omitempty" xml:"rateType,omitempty"`
	RoomSpecs       []*TravelokaBookResponseBodyDataBookSpecRoomSpecs     `json:"roomSpecs,omitempty" xml:"roomSpecs,omitempty" type:"Repeated"`
	SellingRate     *TravelokaBookResponseBodyDataBookSpecSellingRate     `json:"sellingRate,omitempty" xml:"sellingRate,omitempty" type:"Struct"`
	TotalSearchRate *TravelokaBookResponseBodyDataBookSpecTotalSearchRate `json:"totalSearchRate,omitempty" xml:"totalSearchRate,omitempty" type:"Struct"`
	// example:
	//
	// U1
	UniqueId *string `json:"uniqueId,omitempty" xml:"uniqueId,omitempty"`
	// example:
	//
	// true
	WifiIncluded *bool `json:"wifiIncluded,omitempty" xml:"wifiIncluded,omitempty"`
}

func (s TravelokaBookResponseBodyDataBookSpec) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookResponseBodyDataBookSpec) GoString() string {
	return s.String()
}

func (s *TravelokaBookResponseBodyDataBookSpec) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookResponseBodyDataBookSpec) GetCheckInDate() *string {
	return s.CheckInDate
}

func (s *TravelokaBookResponseBodyDataBookSpec) GetCheckOutDate() *string {
	return s.CheckOutDate
}

func (s *TravelokaBookResponseBodyDataBookSpec) GetContact() *TravelokaBookResponseBodyDataBookSpecContact {
	return s.Contact
}

func (s *TravelokaBookResponseBodyDataBookSpec) GetNumAdults() *int32 {
	return s.NumAdults
}

func (s *TravelokaBookResponseBodyDataBookSpec) GetNumChildren() *int32 {
	return s.NumChildren
}

func (s *TravelokaBookResponseBodyDataBookSpec) GetNumRooms() *int32 {
	return s.NumRooms
}

func (s *TravelokaBookResponseBodyDataBookSpec) GetProviderHotelId() *string {
	return s.ProviderHotelId
}

func (s *TravelokaBookResponseBodyDataBookSpec) GetRateType() *string {
	return s.RateType
}

func (s *TravelokaBookResponseBodyDataBookSpec) GetRoomSpecs() []*TravelokaBookResponseBodyDataBookSpecRoomSpecs {
	return s.RoomSpecs
}

func (s *TravelokaBookResponseBodyDataBookSpec) GetSellingRate() *TravelokaBookResponseBodyDataBookSpecSellingRate {
	return s.SellingRate
}

func (s *TravelokaBookResponseBodyDataBookSpec) GetTotalSearchRate() *TravelokaBookResponseBodyDataBookSpecTotalSearchRate {
	return s.TotalSearchRate
}

func (s *TravelokaBookResponseBodyDataBookSpec) GetUniqueId() *string {
	return s.UniqueId
}

func (s *TravelokaBookResponseBodyDataBookSpec) GetWifiIncluded() *bool {
	return s.WifiIncluded
}

func (s *TravelokaBookResponseBodyDataBookSpec) SetTracerId(v string) *TravelokaBookResponseBodyDataBookSpec {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpec) SetCheckInDate(v string) *TravelokaBookResponseBodyDataBookSpec {
	s.CheckInDate = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpec) SetCheckOutDate(v string) *TravelokaBookResponseBodyDataBookSpec {
	s.CheckOutDate = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpec) SetContact(v *TravelokaBookResponseBodyDataBookSpecContact) *TravelokaBookResponseBodyDataBookSpec {
	s.Contact = v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpec) SetNumAdults(v int32) *TravelokaBookResponseBodyDataBookSpec {
	s.NumAdults = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpec) SetNumChildren(v int32) *TravelokaBookResponseBodyDataBookSpec {
	s.NumChildren = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpec) SetNumRooms(v int32) *TravelokaBookResponseBodyDataBookSpec {
	s.NumRooms = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpec) SetProviderHotelId(v string) *TravelokaBookResponseBodyDataBookSpec {
	s.ProviderHotelId = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpec) SetRateType(v string) *TravelokaBookResponseBodyDataBookSpec {
	s.RateType = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpec) SetRoomSpecs(v []*TravelokaBookResponseBodyDataBookSpecRoomSpecs) *TravelokaBookResponseBodyDataBookSpec {
	s.RoomSpecs = v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpec) SetSellingRate(v *TravelokaBookResponseBodyDataBookSpecSellingRate) *TravelokaBookResponseBodyDataBookSpec {
	s.SellingRate = v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpec) SetTotalSearchRate(v *TravelokaBookResponseBodyDataBookSpecTotalSearchRate) *TravelokaBookResponseBodyDataBookSpec {
	s.TotalSearchRate = v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpec) SetUniqueId(v string) *TravelokaBookResponseBodyDataBookSpec {
	s.UniqueId = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpec) SetWifiIncluded(v bool) *TravelokaBookResponseBodyDataBookSpec {
	s.WifiIncluded = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpec) Validate() error {
	if s.Contact != nil {
		if err := s.Contact.Validate(); err != nil {
			return err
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
	if s.SellingRate != nil {
		if err := s.SellingRate.Validate(); err != nil {
			return err
		}
	}
	if s.TotalSearchRate != nil {
		if err := s.TotalSearchRate.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaBookResponseBodyDataBookSpecContact struct {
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

func (s TravelokaBookResponseBodyDataBookSpecContact) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookResponseBodyDataBookSpecContact) GoString() string {
	return s.String()
}

func (s *TravelokaBookResponseBodyDataBookSpecContact) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookResponseBodyDataBookSpecContact) GetEmail() *string {
	return s.Email
}

func (s *TravelokaBookResponseBodyDataBookSpecContact) GetFirstName() *string {
	return s.FirstName
}

func (s *TravelokaBookResponseBodyDataBookSpecContact) GetLastName() *string {
	return s.LastName
}

func (s *TravelokaBookResponseBodyDataBookSpecContact) GetPersonTitle() *string {
	return s.PersonTitle
}

func (s *TravelokaBookResponseBodyDataBookSpecContact) GetPhone() []*string {
	return s.Phone
}

func (s *TravelokaBookResponseBodyDataBookSpecContact) SetTracerId(v string) *TravelokaBookResponseBodyDataBookSpecContact {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecContact) SetEmail(v string) *TravelokaBookResponseBodyDataBookSpecContact {
	s.Email = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecContact) SetFirstName(v string) *TravelokaBookResponseBodyDataBookSpecContact {
	s.FirstName = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecContact) SetLastName(v string) *TravelokaBookResponseBodyDataBookSpecContact {
	s.LastName = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecContact) SetPersonTitle(v string) *TravelokaBookResponseBodyDataBookSpecContact {
	s.PersonTitle = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecContact) SetPhone(v []*string) *TravelokaBookResponseBodyDataBookSpecContact {
	s.Phone = v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecContact) Validate() error {
	return dara.Validate(s)
}

type TravelokaBookResponseBodyDataBookSpecRoomSpecs struct {
	TracerId *string `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
	// example:
	//
	// 4b1c2b99-be21-4a08-882a-e8b01a944af8
	AvailabilityToken *string `json:"availabilityToken,omitempty" xml:"availabilityToken,omitempty"`
	// example:
	//
	// false
	BreakfastIncluded *bool `json:"breakfastIncluded,omitempty" xml:"breakfastIncluded,omitempty"`
	// example:
	//
	// R001
	ProviderHotelRoomId *string `json:"providerHotelRoomId,omitempty" xml:"providerHotelRoomId,omitempty"`
	// example:
	//
	// true
	Refundable  *bool                                                      `json:"refundable,omitempty" xml:"refundable,omitempty"`
	SellingRate *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate `json:"sellingRate,omitempty" xml:"sellingRate,omitempty" type:"Struct"`
	// example:
	//
	// true
	WifiIncluded *bool `json:"wifiIncluded,omitempty" xml:"wifiIncluded,omitempty"`
}

func (s TravelokaBookResponseBodyDataBookSpecRoomSpecs) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookResponseBodyDataBookSpecRoomSpecs) GoString() string {
	return s.String()
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecs) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecs) GetAvailabilityToken() *string {
	return s.AvailabilityToken
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecs) GetBreakfastIncluded() *bool {
	return s.BreakfastIncluded
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecs) GetProviderHotelRoomId() *string {
	return s.ProviderHotelRoomId
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecs) GetRefundable() *bool {
	return s.Refundable
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecs) GetSellingRate() *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate {
	return s.SellingRate
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecs) GetWifiIncluded() *bool {
	return s.WifiIncluded
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecs) SetTracerId(v string) *TravelokaBookResponseBodyDataBookSpecRoomSpecs {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecs) SetAvailabilityToken(v string) *TravelokaBookResponseBodyDataBookSpecRoomSpecs {
	s.AvailabilityToken = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecs) SetBreakfastIncluded(v bool) *TravelokaBookResponseBodyDataBookSpecRoomSpecs {
	s.BreakfastIncluded = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecs) SetProviderHotelRoomId(v string) *TravelokaBookResponseBodyDataBookSpecRoomSpecs {
	s.ProviderHotelRoomId = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecs) SetRefundable(v bool) *TravelokaBookResponseBodyDataBookSpecRoomSpecs {
	s.Refundable = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecs) SetSellingRate(v *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate) *TravelokaBookResponseBodyDataBookSpecRoomSpecs {
	s.SellingRate = v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecs) SetWifiIncluded(v bool) *TravelokaBookResponseBodyDataBookSpecRoomSpecs {
	s.WifiIncluded = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecs) Validate() error {
	if s.SellingRate != nil {
		if err := s.SellingRate.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate struct {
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

func (s TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate) GoString() string {
	return s.String()
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate) GetFees() *float64 {
	return s.Fees
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate) GetTaxes() *float64 {
	return s.Taxes
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate) GetTotalFare() *float64 {
	return s.TotalFare
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate) SetTracerId(v string) *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate) SetCurrency(v string) *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate {
	s.Currency = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate) SetFees(v float64) *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate {
	s.Fees = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate) SetTaxes(v float64) *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate {
	s.Taxes = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate) SetTotalFare(v float64) *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate {
	s.TotalFare = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecRoomSpecsSellingRate) Validate() error {
	return dara.Validate(s)
}

type TravelokaBookResponseBodyDataBookSpecSellingRate struct {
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

func (s TravelokaBookResponseBodyDataBookSpecSellingRate) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookResponseBodyDataBookSpecSellingRate) GoString() string {
	return s.String()
}

func (s *TravelokaBookResponseBodyDataBookSpecSellingRate) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookResponseBodyDataBookSpecSellingRate) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaBookResponseBodyDataBookSpecSellingRate) GetFees() *float64 {
	return s.Fees
}

func (s *TravelokaBookResponseBodyDataBookSpecSellingRate) GetTaxes() *float64 {
	return s.Taxes
}

func (s *TravelokaBookResponseBodyDataBookSpecSellingRate) GetTotalFare() *float64 {
	return s.TotalFare
}

func (s *TravelokaBookResponseBodyDataBookSpecSellingRate) SetTracerId(v string) *TravelokaBookResponseBodyDataBookSpecSellingRate {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecSellingRate) SetCurrency(v string) *TravelokaBookResponseBodyDataBookSpecSellingRate {
	s.Currency = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecSellingRate) SetFees(v float64) *TravelokaBookResponseBodyDataBookSpecSellingRate {
	s.Fees = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecSellingRate) SetTaxes(v float64) *TravelokaBookResponseBodyDataBookSpecSellingRate {
	s.Taxes = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecSellingRate) SetTotalFare(v float64) *TravelokaBookResponseBodyDataBookSpecSellingRate {
	s.TotalFare = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecSellingRate) Validate() error {
	return dara.Validate(s)
}

type TravelokaBookResponseBodyDataBookSpecTotalSearchRate struct {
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

func (s TravelokaBookResponseBodyDataBookSpecTotalSearchRate) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookResponseBodyDataBookSpecTotalSearchRate) GoString() string {
	return s.String()
}

func (s *TravelokaBookResponseBodyDataBookSpecTotalSearchRate) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookResponseBodyDataBookSpecTotalSearchRate) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaBookResponseBodyDataBookSpecTotalSearchRate) GetFees() *float64 {
	return s.Fees
}

func (s *TravelokaBookResponseBodyDataBookSpecTotalSearchRate) GetTaxes() *float64 {
	return s.Taxes
}

func (s *TravelokaBookResponseBodyDataBookSpecTotalSearchRate) GetTotalFare() *float64 {
	return s.TotalFare
}

func (s *TravelokaBookResponseBodyDataBookSpecTotalSearchRate) SetTracerId(v string) *TravelokaBookResponseBodyDataBookSpecTotalSearchRate {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecTotalSearchRate) SetCurrency(v string) *TravelokaBookResponseBodyDataBookSpecTotalSearchRate {
	s.Currency = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecTotalSearchRate) SetFees(v float64) *TravelokaBookResponseBodyDataBookSpecTotalSearchRate {
	s.Fees = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecTotalSearchRate) SetTaxes(v float64) *TravelokaBookResponseBodyDataBookSpecTotalSearchRate {
	s.Taxes = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecTotalSearchRate) SetTotalFare(v float64) *TravelokaBookResponseBodyDataBookSpecTotalSearchRate {
	s.TotalFare = &v
	return s
}

func (s *TravelokaBookResponseBodyDataBookSpecTotalSearchRate) Validate() error {
	return dara.Validate(s)
}
