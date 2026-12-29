// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaRoomListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *TravelokaRoomListResponseBodyData) *TravelokaRoomListResponseBody
	GetData() *TravelokaRoomListResponseBodyData
	SetErrorCode(v string) *TravelokaRoomListResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *TravelokaRoomListResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *TravelokaRoomListResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TravelokaRoomListResponseBody
	GetSuccess() *bool
	SetTracerId(v string) *TravelokaRoomListResponseBody
	GetTracerId() *string
}

type TravelokaRoomListResponseBody struct {
	Data *TravelokaRoomListResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// example:
	//
	// CityCodeRequired
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// example:
	//
	// 城市编码不能为空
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

func (s TravelokaRoomListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TravelokaRoomListResponseBody) GoString() string {
	return s.String()
}

func (s *TravelokaRoomListResponseBody) GetData() *TravelokaRoomListResponseBodyData {
	return s.Data
}

func (s *TravelokaRoomListResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *TravelokaRoomListResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *TravelokaRoomListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TravelokaRoomListResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TravelokaRoomListResponseBody) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaRoomListResponseBody) SetData(v *TravelokaRoomListResponseBodyData) *TravelokaRoomListResponseBody {
	s.Data = v
	return s
}

func (s *TravelokaRoomListResponseBody) SetErrorCode(v string) *TravelokaRoomListResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *TravelokaRoomListResponseBody) SetErrorMsg(v string) *TravelokaRoomListResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *TravelokaRoomListResponseBody) SetRequestId(v string) *TravelokaRoomListResponseBody {
	s.RequestId = &v
	return s
}

func (s *TravelokaRoomListResponseBody) SetSuccess(v bool) *TravelokaRoomListResponseBody {
	s.Success = &v
	return s
}

func (s *TravelokaRoomListResponseBody) SetTracerId(v string) *TravelokaRoomListResponseBody {
	s.TracerId = &v
	return s
}

func (s *TravelokaRoomListResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaRoomListResponseBodyData struct {
	Results []*TravelokaRoomListResponseBodyDataResults `json:"results,omitempty" xml:"results,omitempty" type:"Repeated"`
}

func (s TravelokaRoomListResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s TravelokaRoomListResponseBodyData) GoString() string {
	return s.String()
}

func (s *TravelokaRoomListResponseBodyData) GetResults() []*TravelokaRoomListResponseBodyDataResults {
	return s.Results
}

func (s *TravelokaRoomListResponseBodyData) SetResults(v []*TravelokaRoomListResponseBodyDataResults) *TravelokaRoomListResponseBodyData {
	s.Results = v
	return s
}

func (s *TravelokaRoomListResponseBodyData) Validate() error {
	if s.Results != nil {
		for _, item := range s.Results {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type TravelokaRoomListResponseBodyDataResults struct {
	TracerId    *string                                                `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
	Inventories []*TravelokaRoomListResponseBodyDataResultsInventories `json:"inventories,omitempty" xml:"inventories,omitempty" type:"Repeated"`
	Room        *TravelokaRoomListResponseBodyDataResultsRoom          `json:"room,omitempty" xml:"room,omitempty" type:"Struct"`
}

func (s TravelokaRoomListResponseBodyDataResults) String() string {
	return dara.Prettify(s)
}

func (s TravelokaRoomListResponseBodyDataResults) GoString() string {
	return s.String()
}

func (s *TravelokaRoomListResponseBodyDataResults) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaRoomListResponseBodyDataResults) GetInventories() []*TravelokaRoomListResponseBodyDataResultsInventories {
	return s.Inventories
}

func (s *TravelokaRoomListResponseBodyDataResults) GetRoom() *TravelokaRoomListResponseBodyDataResultsRoom {
	return s.Room
}

func (s *TravelokaRoomListResponseBodyDataResults) SetTracerId(v string) *TravelokaRoomListResponseBodyDataResults {
	s.TracerId = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResults) SetInventories(v []*TravelokaRoomListResponseBodyDataResultsInventories) *TravelokaRoomListResponseBodyDataResults {
	s.Inventories = v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResults) SetRoom(v *TravelokaRoomListResponseBodyDataResultsRoom) *TravelokaRoomListResponseBodyDataResults {
	s.Room = v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResults) Validate() error {
	if s.Inventories != nil {
		for _, item := range s.Inventories {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Room != nil {
		if err := s.Room.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaRoomListResponseBodyDataResultsInventories struct {
	// example:
	//
	// T1
	AvailabilityToken *string `json:"availabilityToken,omitempty" xml:"availabilityToken,omitempty"`
	// example:
	//
	// true
	BreakfastIncluded  *bool                                                                  `json:"breakfastIncluded,omitempty" xml:"breakfastIncluded,omitempty"`
	CancellationPolicy *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicy `json:"cancellationPolicy,omitempty" xml:"cancellationPolicy,omitempty" type:"Struct"`
	// example:
	//
	// 0
	CommissionRate *float64 `json:"commissionRate,omitempty" xml:"commissionRate,omitempty"`
	// example:
	//
	// USD
	Currency *string                                                      `json:"currency,omitempty" xml:"currency,omitempty"`
	MealPlan *TravelokaRoomListResponseBodyDataResultsInventoriesMealPlan `json:"mealPlan,omitempty" xml:"mealPlan,omitempty" type:"Struct"`
	// example:
	//
	// 1
	NumChargedRooms      *int32                                                                   `json:"numChargedRooms,omitempty" xml:"numChargedRooms,omitempty"`
	ProviderOriginalRate *TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate `json:"providerOriginalRate,omitempty" xml:"providerOriginalRate,omitempty" type:"Struct"`
	// example:
	//
	// PAY_NOW
	RateType *string `json:"rateType,omitempty" xml:"rateType,omitempty"`
	// example:
	//
	// true
	Refundable   *bool `json:"refundable,omitempty" xml:"refundable,omitempty"`
	WifiIncluded *bool `json:"wifiIncluded,omitempty" xml:"wifiIncluded,omitempty"`
}

func (s TravelokaRoomListResponseBodyDataResultsInventories) String() string {
	return dara.Prettify(s)
}

func (s TravelokaRoomListResponseBodyDataResultsInventories) GoString() string {
	return s.String()
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) GetAvailabilityToken() *string {
	return s.AvailabilityToken
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) GetBreakfastIncluded() *bool {
	return s.BreakfastIncluded
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) GetCancellationPolicy() *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicy {
	return s.CancellationPolicy
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) GetCommissionRate() *float64 {
	return s.CommissionRate
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) GetMealPlan() *TravelokaRoomListResponseBodyDataResultsInventoriesMealPlan {
	return s.MealPlan
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) GetNumChargedRooms() *int32 {
	return s.NumChargedRooms
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) GetProviderOriginalRate() *TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate {
	return s.ProviderOriginalRate
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) GetRateType() *string {
	return s.RateType
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) GetRefundable() *bool {
	return s.Refundable
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) GetWifiIncluded() *bool {
	return s.WifiIncluded
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) SetAvailabilityToken(v string) *TravelokaRoomListResponseBodyDataResultsInventories {
	s.AvailabilityToken = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) SetBreakfastIncluded(v bool) *TravelokaRoomListResponseBodyDataResultsInventories {
	s.BreakfastIncluded = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) SetCancellationPolicy(v *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicy) *TravelokaRoomListResponseBodyDataResultsInventories {
	s.CancellationPolicy = v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) SetCommissionRate(v float64) *TravelokaRoomListResponseBodyDataResultsInventories {
	s.CommissionRate = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) SetCurrency(v string) *TravelokaRoomListResponseBodyDataResultsInventories {
	s.Currency = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) SetMealPlan(v *TravelokaRoomListResponseBodyDataResultsInventoriesMealPlan) *TravelokaRoomListResponseBodyDataResultsInventories {
	s.MealPlan = v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) SetNumChargedRooms(v int32) *TravelokaRoomListResponseBodyDataResultsInventories {
	s.NumChargedRooms = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) SetProviderOriginalRate(v *TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate) *TravelokaRoomListResponseBodyDataResultsInventories {
	s.ProviderOriginalRate = v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) SetRateType(v string) *TravelokaRoomListResponseBodyDataResultsInventories {
	s.RateType = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) SetRefundable(v bool) *TravelokaRoomListResponseBodyDataResultsInventories {
	s.Refundable = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) SetWifiIncluded(v bool) *TravelokaRoomListResponseBodyDataResultsInventories {
	s.WifiIncluded = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventories) Validate() error {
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
	if s.ProviderOriginalRate != nil {
		if err := s.ProviderOriginalRate.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicy struct {
	ProviderCancellationPolicyInfoList []*TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList `json:"providerCancellationPolicyInfoList,omitempty" xml:"providerCancellationPolicyInfoList,omitempty" type:"Repeated"`
}

func (s TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicy) String() string {
	return dara.Prettify(s)
}

func (s TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicy) GoString() string {
	return s.String()
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicy) GetProviderCancellationPolicyInfoList() []*TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList {
	return s.ProviderCancellationPolicyInfoList
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicy) SetProviderCancellationPolicyInfoList(v []*TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList) *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicy {
	s.ProviderCancellationPolicyInfoList = v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicy) Validate() error {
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

type TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList struct {
	// example:
	//
	// 2023-01-01T00:00:00.000Z
	CancelDateTime *string `json:"cancelDateTime,omitempty" xml:"cancelDateTime,omitempty"`
	// example:
	//
	// 50.00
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

func (s TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList) String() string {
	return dara.Prettify(s)
}

func (s TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList) GoString() string {
	return s.String()
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList) GetCancelDateTime() *string {
	return s.CancelDateTime
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList) GetCancellationFee() *float64 {
	return s.CancellationFee
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList) GetNightCount() *int32 {
	return s.NightCount
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList) SetCancelDateTime(v string) *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList {
	s.CancelDateTime = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList) SetCancellationFee(v float64) *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList {
	s.CancellationFee = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList) SetCurrency(v string) *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList {
	s.Currency = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList) SetNightCount(v int32) *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList {
	s.NightCount = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesCancellationPolicyProviderCancellationPolicyInfoList) Validate() error {
	return dara.Validate(s)
}

type TravelokaRoomListResponseBodyDataResultsInventoriesMealPlan struct {
	// example:
	//
	// BF
	Code *string                                                         `json:"code,omitempty" xml:"code,omitempty"`
	Pax  *TravelokaRoomListResponseBodyDataResultsInventoriesMealPlanPax `json:"pax,omitempty" xml:"pax,omitempty" type:"Struct"`
}

func (s TravelokaRoomListResponseBodyDataResultsInventoriesMealPlan) String() string {
	return dara.Prettify(s)
}

func (s TravelokaRoomListResponseBodyDataResultsInventoriesMealPlan) GoString() string {
	return s.String()
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesMealPlan) GetCode() *string {
	return s.Code
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesMealPlan) GetPax() *TravelokaRoomListResponseBodyDataResultsInventoriesMealPlanPax {
	return s.Pax
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesMealPlan) SetCode(v string) *TravelokaRoomListResponseBodyDataResultsInventoriesMealPlan {
	s.Code = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesMealPlan) SetPax(v *TravelokaRoomListResponseBodyDataResultsInventoriesMealPlanPax) *TravelokaRoomListResponseBodyDataResultsInventoriesMealPlan {
	s.Pax = v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesMealPlan) Validate() error {
	if s.Pax != nil {
		if err := s.Pax.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaRoomListResponseBodyDataResultsInventoriesMealPlanPax struct {
	// example:
	//
	// 1
	Adults *int32 `json:"adults,omitempty" xml:"adults,omitempty"`
}

func (s TravelokaRoomListResponseBodyDataResultsInventoriesMealPlanPax) String() string {
	return dara.Prettify(s)
}

func (s TravelokaRoomListResponseBodyDataResultsInventoriesMealPlanPax) GoString() string {
	return s.String()
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesMealPlanPax) GetAdults() *int32 {
	return s.Adults
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesMealPlanPax) SetAdults(v int32) *TravelokaRoomListResponseBodyDataResultsInventoriesMealPlanPax {
	s.Adults = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesMealPlanPax) Validate() error {
	return dara.Validate(s)
}

type TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate struct {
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

func (s TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate) String() string {
	return dara.Prettify(s)
}

func (s TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate) GoString() string {
	return s.String()
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate) GetFees() *float64 {
	return s.Fees
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate) GetTaxes() *float64 {
	return s.Taxes
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate) GetTotalFare() *float64 {
	return s.TotalFare
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate) SetCurrency(v string) *TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate {
	s.Currency = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate) SetFees(v float64) *TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate {
	s.Fees = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate) SetTaxes(v float64) *TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate {
	s.Taxes = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate) SetTotalFare(v float64) *TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate {
	s.TotalFare = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsInventoriesProviderOriginalRate) Validate() error {
	return dara.Validate(s)
}

type TravelokaRoomListResponseBodyDataResultsRoom struct {
	Beds []*TravelokaRoomListResponseBodyDataResultsRoomBeds `json:"beds,omitempty" xml:"beds,omitempty" type:"Repeated"`
	// example:
	//
	// Deluxe King Room
	Caption        *string                                                       `json:"caption,omitempty" xml:"caption,omitempty"`
	Description    *string                                                       `json:"description,omitempty" xml:"description,omitempty"`
	EmbeddedAssets []*TravelokaRoomListResponseBodyDataResultsRoomEmbeddedAssets `json:"embeddedAssets,omitempty" xml:"embeddedAssets,omitempty" type:"Repeated"`
	HasTerrace     *bool                                                         `json:"hasTerrace,omitempty" xml:"hasTerrace,omitempty"`
	// example:
	//
	// DOUBLE
	HotelRoomType   *string                                                      `json:"hotelRoomType,omitempty" xml:"hotelRoomType,omitempty"`
	OccupancyPolicy *TravelokaRoomListResponseBodyDataResultsRoomOccupancyPolicy `json:"occupancyPolicy,omitempty" xml:"occupancyPolicy,omitempty" type:"Struct"`
	// example:
	//
	// H001
	ProviderHotelId *string `json:"providerHotelId,omitempty" xml:"providerHotelId,omitempty"`
	// example:
	//
	// R001
	ProviderHotelRoomId *string                                           `json:"providerHotelRoomId,omitempty" xml:"providerHotelRoomId,omitempty"`
	Size                *TravelokaRoomListResponseBodyDataResultsRoomSize `json:"size,omitempty" xml:"size,omitempty" type:"Struct"`
	// example:
	//
	// NS
	SmokingPreferences *string `json:"smokingPreferences,omitempty" xml:"smokingPreferences,omitempty"`
	View               *string `json:"view,omitempty" xml:"view,omitempty"`
}

func (s TravelokaRoomListResponseBodyDataResultsRoom) String() string {
	return dara.Prettify(s)
}

func (s TravelokaRoomListResponseBodyDataResultsRoom) GoString() string {
	return s.String()
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) GetBeds() []*TravelokaRoomListResponseBodyDataResultsRoomBeds {
	return s.Beds
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) GetCaption() *string {
	return s.Caption
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) GetDescription() *string {
	return s.Description
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) GetEmbeddedAssets() []*TravelokaRoomListResponseBodyDataResultsRoomEmbeddedAssets {
	return s.EmbeddedAssets
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) GetHasTerrace() *bool {
	return s.HasTerrace
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) GetHotelRoomType() *string {
	return s.HotelRoomType
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) GetOccupancyPolicy() *TravelokaRoomListResponseBodyDataResultsRoomOccupancyPolicy {
	return s.OccupancyPolicy
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) GetProviderHotelId() *string {
	return s.ProviderHotelId
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) GetProviderHotelRoomId() *string {
	return s.ProviderHotelRoomId
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) GetSize() *TravelokaRoomListResponseBodyDataResultsRoomSize {
	return s.Size
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) GetSmokingPreferences() *string {
	return s.SmokingPreferences
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) GetView() *string {
	return s.View
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) SetBeds(v []*TravelokaRoomListResponseBodyDataResultsRoomBeds) *TravelokaRoomListResponseBodyDataResultsRoom {
	s.Beds = v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) SetCaption(v string) *TravelokaRoomListResponseBodyDataResultsRoom {
	s.Caption = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) SetDescription(v string) *TravelokaRoomListResponseBodyDataResultsRoom {
	s.Description = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) SetEmbeddedAssets(v []*TravelokaRoomListResponseBodyDataResultsRoomEmbeddedAssets) *TravelokaRoomListResponseBodyDataResultsRoom {
	s.EmbeddedAssets = v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) SetHasTerrace(v bool) *TravelokaRoomListResponseBodyDataResultsRoom {
	s.HasTerrace = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) SetHotelRoomType(v string) *TravelokaRoomListResponseBodyDataResultsRoom {
	s.HotelRoomType = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) SetOccupancyPolicy(v *TravelokaRoomListResponseBodyDataResultsRoomOccupancyPolicy) *TravelokaRoomListResponseBodyDataResultsRoom {
	s.OccupancyPolicy = v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) SetProviderHotelId(v string) *TravelokaRoomListResponseBodyDataResultsRoom {
	s.ProviderHotelId = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) SetProviderHotelRoomId(v string) *TravelokaRoomListResponseBodyDataResultsRoom {
	s.ProviderHotelRoomId = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) SetSize(v *TravelokaRoomListResponseBodyDataResultsRoomSize) *TravelokaRoomListResponseBodyDataResultsRoom {
	s.Size = v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) SetSmokingPreferences(v string) *TravelokaRoomListResponseBodyDataResultsRoom {
	s.SmokingPreferences = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) SetView(v string) *TravelokaRoomListResponseBodyDataResultsRoom {
	s.View = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoom) Validate() error {
	if s.Beds != nil {
		for _, item := range s.Beds {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.EmbeddedAssets != nil {
		for _, item := range s.EmbeddedAssets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.OccupancyPolicy != nil {
		if err := s.OccupancyPolicy.Validate(); err != nil {
			return err
		}
	}
	if s.Size != nil {
		if err := s.Size.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaRoomListResponseBodyDataResultsRoomBeds struct {
	// example:
	//
	// KING
	BedType     *string `json:"bedType,omitempty" xml:"bedType,omitempty"`
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// example:
	//
	// 1
	NumBeds *int32 `json:"numBeds,omitempty" xml:"numBeds,omitempty"`
}

func (s TravelokaRoomListResponseBodyDataResultsRoomBeds) String() string {
	return dara.Prettify(s)
}

func (s TravelokaRoomListResponseBodyDataResultsRoomBeds) GoString() string {
	return s.String()
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomBeds) GetBedType() *string {
	return s.BedType
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomBeds) GetDescription() *string {
	return s.Description
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomBeds) GetNumBeds() *int32 {
	return s.NumBeds
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomBeds) SetBedType(v string) *TravelokaRoomListResponseBodyDataResultsRoomBeds {
	s.BedType = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomBeds) SetDescription(v string) *TravelokaRoomListResponseBodyDataResultsRoomBeds {
	s.Description = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomBeds) SetNumBeds(v int32) *TravelokaRoomListResponseBodyDataResultsRoomBeds {
	s.NumBeds = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomBeds) Validate() error {
	return dara.Validate(s)
}

type TravelokaRoomListResponseBodyDataResultsRoomEmbeddedAssets struct {
	// example:
	//
	// 600
	Height *int32  `json:"height,omitempty" xml:"height,omitempty"`
	Url    *string `json:"url,omitempty" xml:"url,omitempty"`
	// example:
	//
	// 800
	Width *int32 `json:"width,omitempty" xml:"width,omitempty"`
}

func (s TravelokaRoomListResponseBodyDataResultsRoomEmbeddedAssets) String() string {
	return dara.Prettify(s)
}

func (s TravelokaRoomListResponseBodyDataResultsRoomEmbeddedAssets) GoString() string {
	return s.String()
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomEmbeddedAssets) GetHeight() *int32 {
	return s.Height
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomEmbeddedAssets) GetUrl() *string {
	return s.Url
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomEmbeddedAssets) GetWidth() *int32 {
	return s.Width
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomEmbeddedAssets) SetHeight(v int32) *TravelokaRoomListResponseBodyDataResultsRoomEmbeddedAssets {
	s.Height = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomEmbeddedAssets) SetUrl(v string) *TravelokaRoomListResponseBodyDataResultsRoomEmbeddedAssets {
	s.Url = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomEmbeddedAssets) SetWidth(v int32) *TravelokaRoomListResponseBodyDataResultsRoomEmbeddedAssets {
	s.Width = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomEmbeddedAssets) Validate() error {
	return dara.Validate(s)
}

type TravelokaRoomListResponseBodyDataResultsRoomOccupancyPolicy struct {
	// example:
	//
	// 1
	MaxChildOccupancy *int32 `json:"maxChildOccupancy,omitempty" xml:"maxChildOccupancy,omitempty"`
	// example:
	//
	// 2
	MaxOccupancy *int32 `json:"maxOccupancy,omitempty" xml:"maxOccupancy,omitempty"`
}

func (s TravelokaRoomListResponseBodyDataResultsRoomOccupancyPolicy) String() string {
	return dara.Prettify(s)
}

func (s TravelokaRoomListResponseBodyDataResultsRoomOccupancyPolicy) GoString() string {
	return s.String()
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomOccupancyPolicy) GetMaxChildOccupancy() *int32 {
	return s.MaxChildOccupancy
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomOccupancyPolicy) GetMaxOccupancy() *int32 {
	return s.MaxOccupancy
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomOccupancyPolicy) SetMaxChildOccupancy(v int32) *TravelokaRoomListResponseBodyDataResultsRoomOccupancyPolicy {
	s.MaxChildOccupancy = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomOccupancyPolicy) SetMaxOccupancy(v int32) *TravelokaRoomListResponseBodyDataResultsRoomOccupancyPolicy {
	s.MaxOccupancy = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomOccupancyPolicy) Validate() error {
	return dara.Validate(s)
}

type TravelokaRoomListResponseBodyDataResultsRoomSize struct {
	// example:
	//
	// 30
	Size *float64 `json:"size,omitempty" xml:"size,omitempty"`
	// example:
	//
	// SQUARE_METER
	Unit *string `json:"unit,omitempty" xml:"unit,omitempty"`
}

func (s TravelokaRoomListResponseBodyDataResultsRoomSize) String() string {
	return dara.Prettify(s)
}

func (s TravelokaRoomListResponseBodyDataResultsRoomSize) GoString() string {
	return s.String()
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomSize) GetSize() *float64 {
	return s.Size
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomSize) GetUnit() *string {
	return s.Unit
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomSize) SetSize(v float64) *TravelokaRoomListResponseBodyDataResultsRoomSize {
	s.Size = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomSize) SetUnit(v string) *TravelokaRoomListResponseBodyDataResultsRoomSize {
	s.Unit = &v
	return s
}

func (s *TravelokaRoomListResponseBodyDataResultsRoomSize) Validate() error {
	return dara.Validate(s)
}
