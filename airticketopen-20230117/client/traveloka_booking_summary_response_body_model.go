// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaBookingSummaryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *TravelokaBookingSummaryResponseBodyData) *TravelokaBookingSummaryResponseBody
	GetData() *TravelokaBookingSummaryResponseBodyData
	SetErrorCode(v string) *TravelokaBookingSummaryResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *TravelokaBookingSummaryResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *TravelokaBookingSummaryResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TravelokaBookingSummaryResponseBody
	GetSuccess() *bool
	SetTracerId(v string) *TravelokaBookingSummaryResponseBody
	GetTracerId() *string
}

type TravelokaBookingSummaryResponseBody struct {
	Data *TravelokaBookingSummaryResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s TravelokaBookingSummaryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookingSummaryResponseBody) GoString() string {
	return s.String()
}

func (s *TravelokaBookingSummaryResponseBody) GetData() *TravelokaBookingSummaryResponseBodyData {
	return s.Data
}

func (s *TravelokaBookingSummaryResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *TravelokaBookingSummaryResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *TravelokaBookingSummaryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TravelokaBookingSummaryResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TravelokaBookingSummaryResponseBody) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookingSummaryResponseBody) SetData(v *TravelokaBookingSummaryResponseBodyData) *TravelokaBookingSummaryResponseBody {
	s.Data = v
	return s
}

func (s *TravelokaBookingSummaryResponseBody) SetErrorCode(v string) *TravelokaBookingSummaryResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBody) SetErrorMsg(v string) *TravelokaBookingSummaryResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBody) SetRequestId(v string) *TravelokaBookingSummaryResponseBody {
	s.RequestId = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBody) SetSuccess(v bool) *TravelokaBookingSummaryResponseBody {
	s.Success = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBody) SetTracerId(v string) *TravelokaBookingSummaryResponseBody {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaBookingSummaryResponseBodyData struct {
	TracerId *string `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
	// example:
	//
	// BT1
	BookingToken *string                                          `json:"bookingToken,omitempty" xml:"bookingToken,omitempty"`
	Guests       []*TravelokaBookingSummaryResponseBodyDataGuests `json:"guests,omitempty" xml:"guests,omitempty" type:"Repeated"`
	// example:
	//
	// ON123456
	IssuanceId *string `json:"issuanceId,omitempty" xml:"issuanceId,omitempty"`
	// example:
	//
	// H001
	ProviderHotelId                *string                                                                  `json:"providerHotelId,omitempty" xml:"providerHotelId,omitempty"`
	ProviderRoomBookingSummaryList []*TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList `json:"providerRoomBookingSummaryList,omitempty" xml:"providerRoomBookingSummaryList,omitempty" type:"Repeated"`
	// example:
	//
	// ISSUED
	Status    *string                                           `json:"status,omitempty" xml:"status,omitempty"`
	TotalRate *TravelokaBookingSummaryResponseBodyDataTotalRate `json:"totalRate,omitempty" xml:"totalRate,omitempty" type:"Struct"`
	// example:
	//
	// U1
	UniqueId *string `json:"uniqueId,omitempty" xml:"uniqueId,omitempty"`
}

func (s TravelokaBookingSummaryResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookingSummaryResponseBodyData) GoString() string {
	return s.String()
}

func (s *TravelokaBookingSummaryResponseBodyData) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookingSummaryResponseBodyData) GetBookingToken() *string {
	return s.BookingToken
}

func (s *TravelokaBookingSummaryResponseBodyData) GetGuests() []*TravelokaBookingSummaryResponseBodyDataGuests {
	return s.Guests
}

func (s *TravelokaBookingSummaryResponseBodyData) GetIssuanceId() *string {
	return s.IssuanceId
}

func (s *TravelokaBookingSummaryResponseBodyData) GetProviderHotelId() *string {
	return s.ProviderHotelId
}

func (s *TravelokaBookingSummaryResponseBodyData) GetProviderRoomBookingSummaryList() []*TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList {
	return s.ProviderRoomBookingSummaryList
}

func (s *TravelokaBookingSummaryResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *TravelokaBookingSummaryResponseBodyData) GetTotalRate() *TravelokaBookingSummaryResponseBodyDataTotalRate {
	return s.TotalRate
}

func (s *TravelokaBookingSummaryResponseBodyData) GetUniqueId() *string {
	return s.UniqueId
}

func (s *TravelokaBookingSummaryResponseBodyData) SetTracerId(v string) *TravelokaBookingSummaryResponseBodyData {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyData) SetBookingToken(v string) *TravelokaBookingSummaryResponseBodyData {
	s.BookingToken = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyData) SetGuests(v []*TravelokaBookingSummaryResponseBodyDataGuests) *TravelokaBookingSummaryResponseBodyData {
	s.Guests = v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyData) SetIssuanceId(v string) *TravelokaBookingSummaryResponseBodyData {
	s.IssuanceId = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyData) SetProviderHotelId(v string) *TravelokaBookingSummaryResponseBodyData {
	s.ProviderHotelId = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyData) SetProviderRoomBookingSummaryList(v []*TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) *TravelokaBookingSummaryResponseBodyData {
	s.ProviderRoomBookingSummaryList = v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyData) SetStatus(v string) *TravelokaBookingSummaryResponseBodyData {
	s.Status = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyData) SetTotalRate(v *TravelokaBookingSummaryResponseBodyDataTotalRate) *TravelokaBookingSummaryResponseBodyData {
	s.TotalRate = v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyData) SetUniqueId(v string) *TravelokaBookingSummaryResponseBodyData {
	s.UniqueId = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyData) Validate() error {
	if s.Guests != nil {
		for _, item := range s.Guests {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ProviderRoomBookingSummaryList != nil {
		for _, item := range s.ProviderRoomBookingSummaryList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TotalRate != nil {
		if err := s.TotalRate.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaBookingSummaryResponseBodyDataGuests struct {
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

func (s TravelokaBookingSummaryResponseBodyDataGuests) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookingSummaryResponseBodyDataGuests) GoString() string {
	return s.String()
}

func (s *TravelokaBookingSummaryResponseBodyDataGuests) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookingSummaryResponseBodyDataGuests) GetFirstName() *string {
	return s.FirstName
}

func (s *TravelokaBookingSummaryResponseBodyDataGuests) GetLastName() *string {
	return s.LastName
}

func (s *TravelokaBookingSummaryResponseBodyDataGuests) GetTitle() *string {
	return s.Title
}

func (s *TravelokaBookingSummaryResponseBodyDataGuests) SetTracerId(v string) *TravelokaBookingSummaryResponseBodyDataGuests {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataGuests) SetFirstName(v string) *TravelokaBookingSummaryResponseBodyDataGuests {
	s.FirstName = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataGuests) SetLastName(v string) *TravelokaBookingSummaryResponseBodyDataGuests {
	s.LastName = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataGuests) SetTitle(v string) *TravelokaBookingSummaryResponseBodyDataGuests {
	s.Title = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataGuests) Validate() error {
	return dara.Validate(s)
}

type TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList struct {
	AvailabilityToken  *string                                                                                  `json:"availabilityToken,omitempty" xml:"availabilityToken,omitempty"`
	CancellationPolicy *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicy `json:"cancellationPolicy,omitempty" xml:"cancellationPolicy,omitempty" type:"Struct"`
	MealPlan           *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlan           `json:"mealPlan,omitempty" xml:"mealPlan,omitempty" type:"Struct"`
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
	// R001
	ProviderHotelRoomId *string `json:"providerHotelRoomId,omitempty" xml:"providerHotelRoomId,omitempty"`
	// example:
	//
	// true
	Refundable    *bool                                                                             `json:"refundable,omitempty" xml:"refundable,omitempty"`
	RoomBookingId *string                                                                           `json:"roomBookingId,omitempty" xml:"roomBookingId,omitempty"`
	SellingRate   *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate `json:"sellingRate,omitempty" xml:"sellingRate,omitempty" type:"Struct"`
	// example:
	//
	// ISSUED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) GoString() string {
	return s.String()
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) GetAvailabilityToken() *string {
	return s.AvailabilityToken
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) GetCancellationPolicy() *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicy {
	return s.CancellationPolicy
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) GetMealPlan() *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlan {
	return s.MealPlan
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) GetNumAdults() *int32 {
	return s.NumAdults
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) GetNumChildren() *int32 {
	return s.NumChildren
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) GetProviderHotelRoomId() *string {
	return s.ProviderHotelRoomId
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) GetRefundable() *bool {
	return s.Refundable
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) GetRoomBookingId() *string {
	return s.RoomBookingId
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) GetSellingRate() *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate {
	return s.SellingRate
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) GetStatus() *string {
	return s.Status
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) SetAvailabilityToken(v string) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList {
	s.AvailabilityToken = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) SetCancellationPolicy(v *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicy) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList {
	s.CancellationPolicy = v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) SetMealPlan(v *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlan) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList {
	s.MealPlan = v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) SetNumAdults(v int32) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList {
	s.NumAdults = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) SetNumChildren(v int32) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList {
	s.NumChildren = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) SetProviderHotelRoomId(v string) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList {
	s.ProviderHotelRoomId = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) SetRefundable(v bool) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList {
	s.Refundable = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) SetRoomBookingId(v string) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList {
	s.RoomBookingId = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) SetSellingRate(v *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList {
	s.SellingRate = v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) SetStatus(v string) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList {
	s.Status = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryList) Validate() error {
	if s.CancellationPolicy != nil {
		if err := s.CancellationPolicy.Validate(); err != nil {
			return err
		}
	}
	if s.MealPlan != nil {
		if err := s.MealPlan.Validate(); err != nil {
			return err
		}
	}
	if s.SellingRate != nil {
		if err := s.SellingRate.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicy struct {
	TracerId                           *string                                                                                                                      `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
	ProviderCancellationPolicyInfoList []*TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList `json:"providerCancellationPolicyInfoList,omitempty" xml:"providerCancellationPolicyInfoList,omitempty" type:"Repeated"`
}

func (s TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicy) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicy) GoString() string {
	return s.String()
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicy) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicy) GetProviderCancellationPolicyInfoList() []*TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList {
	return s.ProviderCancellationPolicyInfoList
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicy) SetTracerId(v string) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicy {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicy) SetProviderCancellationPolicyInfoList(v []*TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicy {
	s.ProviderCancellationPolicyInfoList = v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicy) Validate() error {
	if s.ProviderCancellationPolicyInfoList != nil {
		for _, item := range s.ProviderCancellationPolicyInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList struct {
	TracerId *string `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
	// example:
	//
	// 2026-10-28T00:00:00.000Z
	CancelDateTime  *string  `json:"cancelDateTime,omitempty" xml:"cancelDateTime,omitempty"`
	CancellationFee *float64 `json:"cancellationFee,omitempty" xml:"cancellationFee,omitempty"`
	// example:
	//
	// USD
	Currency *string `json:"currency,omitempty" xml:"currency,omitempty"`
	// example:
	//
	// 1
	NightCount *int32 `json:"nightCount,omitempty" xml:"nightCount,omitempty"`
}

func (s TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList) GoString() string {
	return s.String()
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList) GetCancelDateTime() *string {
	return s.CancelDateTime
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList) GetCancellationFee() *float64 {
	return s.CancellationFee
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList) GetNightCount() *int32 {
	return s.NightCount
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList) SetTracerId(v string) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList) SetCancelDateTime(v string) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList {
	s.CancelDateTime = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList) SetCancellationFee(v float64) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList {
	s.CancellationFee = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList) SetCurrency(v string) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList {
	s.Currency = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList) SetNightCount(v int32) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList {
	s.NightCount = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListCancellationPolicyProviderCancellationPolicyInfoList) Validate() error {
	return dara.Validate(s)
}

type TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlan struct {
	// example:
	//
	// BF
	Code *string                                                                           `json:"code,omitempty" xml:"code,omitempty"`
	Pax  *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlanPax `json:"pax,omitempty" xml:"pax,omitempty" type:"Struct"`
}

func (s TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlan) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlan) GoString() string {
	return s.String()
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlan) GetCode() *string {
	return s.Code
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlan) GetPax() *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlanPax {
	return s.Pax
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlan) SetCode(v string) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlan {
	s.Code = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlan) SetPax(v *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlanPax) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlan {
	s.Pax = v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlan) Validate() error {
	if s.Pax != nil {
		if err := s.Pax.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlanPax struct {
	// example:
	//
	// 2
	Adults *int32 `json:"adults,omitempty" xml:"adults,omitempty"`
}

func (s TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlanPax) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlanPax) GoString() string {
	return s.String()
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlanPax) GetAdults() *int32 {
	return s.Adults
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlanPax) SetAdults(v int32) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlanPax {
	s.Adults = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListMealPlanPax) Validate() error {
	return dara.Validate(s)
}

type TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate struct {
	TracerId *string `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
	// example:
	//
	// USD
	Currency *string `json:"currency,omitempty" xml:"currency,omitempty"`
	// example:
	//
	// 0
	Fees  *float64 `json:"fees,omitempty" xml:"fees,omitempty"`
	Taxes *float64 `json:"taxes,omitempty" xml:"taxes,omitempty"`
	// example:
	//
	// 574
	TotalFare *float64 `json:"totalFare,omitempty" xml:"totalFare,omitempty"`
}

func (s TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate) GoString() string {
	return s.String()
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate) GetFees() *float64 {
	return s.Fees
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate) GetTaxes() *float64 {
	return s.Taxes
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate) GetTotalFare() *float64 {
	return s.TotalFare
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate) SetTracerId(v string) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate) SetCurrency(v string) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate {
	s.Currency = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate) SetFees(v float64) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate {
	s.Fees = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate) SetTaxes(v float64) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate {
	s.Taxes = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate) SetTotalFare(v float64) *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate {
	s.TotalFare = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataProviderRoomBookingSummaryListSellingRate) Validate() error {
	return dara.Validate(s)
}

type TravelokaBookingSummaryResponseBodyDataTotalRate struct {
	TracerId *string `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
	// example:
	//
	// USD
	Currency *string `json:"currency,omitempty" xml:"currency,omitempty"`
	// example:
	//
	// 0
	Fees  *float64 `json:"fees,omitempty" xml:"fees,omitempty"`
	Taxes *float64 `json:"taxes,omitempty" xml:"taxes,omitempty"`
	// example:
	//
	// 574
	TotalFare *float64 `json:"totalFare,omitempty" xml:"totalFare,omitempty"`
}

func (s TravelokaBookingSummaryResponseBodyDataTotalRate) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookingSummaryResponseBodyDataTotalRate) GoString() string {
	return s.String()
}

func (s *TravelokaBookingSummaryResponseBodyDataTotalRate) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaBookingSummaryResponseBodyDataTotalRate) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaBookingSummaryResponseBodyDataTotalRate) GetFees() *float64 {
	return s.Fees
}

func (s *TravelokaBookingSummaryResponseBodyDataTotalRate) GetTaxes() *float64 {
	return s.Taxes
}

func (s *TravelokaBookingSummaryResponseBodyDataTotalRate) GetTotalFare() *float64 {
	return s.TotalFare
}

func (s *TravelokaBookingSummaryResponseBodyDataTotalRate) SetTracerId(v string) *TravelokaBookingSummaryResponseBodyDataTotalRate {
	s.TracerId = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataTotalRate) SetCurrency(v string) *TravelokaBookingSummaryResponseBodyDataTotalRate {
	s.Currency = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataTotalRate) SetFees(v float64) *TravelokaBookingSummaryResponseBodyDataTotalRate {
	s.Fees = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataTotalRate) SetTaxes(v float64) *TravelokaBookingSummaryResponseBodyDataTotalRate {
	s.Taxes = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataTotalRate) SetTotalFare(v float64) *TravelokaBookingSummaryResponseBodyDataTotalRate {
	s.TotalFare = &v
	return s
}

func (s *TravelokaBookingSummaryResponseBodyDataTotalRate) Validate() error {
	return dara.Validate(s)
}
