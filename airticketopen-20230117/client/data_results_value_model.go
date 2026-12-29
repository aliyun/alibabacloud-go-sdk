// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDataResultsValue interface {
	dara.Model
	String() string
	GoString() string
	SetRoom(v *DataResultsValueRoom) *DataResultsValue
	GetRoom() *DataResultsValueRoom
	SetInventories(v []*DataResultsValueInventories) *DataResultsValue
	GetInventories() []*DataResultsValueInventories
	SetTracerId(v string) *DataResultsValue
	GetTracerId() *string
}

type DataResultsValue struct {
	Room        *DataResultsValueRoom          `json:"room,omitempty" xml:"room,omitempty" type:"Struct"`
	Inventories []*DataResultsValueInventories `json:"inventories,omitempty" xml:"inventories,omitempty" type:"Repeated"`
	TracerId    *string                        `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
}

func (s DataResultsValue) String() string {
	return dara.Prettify(s)
}

func (s DataResultsValue) GoString() string {
	return s.String()
}

func (s *DataResultsValue) GetRoom() *DataResultsValueRoom {
	return s.Room
}

func (s *DataResultsValue) GetInventories() []*DataResultsValueInventories {
	return s.Inventories
}

func (s *DataResultsValue) GetTracerId() *string {
	return s.TracerId
}

func (s *DataResultsValue) SetRoom(v *DataResultsValueRoom) *DataResultsValue {
	s.Room = v
	return s
}

func (s *DataResultsValue) SetInventories(v []*DataResultsValueInventories) *DataResultsValue {
	s.Inventories = v
	return s
}

func (s *DataResultsValue) SetTracerId(v string) *DataResultsValue {
	s.TracerId = &v
	return s
}

func (s *DataResultsValue) Validate() error {
	if s.Room != nil {
		if err := s.Room.Validate(); err != nil {
			return err
		}
	}
	if s.Inventories != nil {
		for _, item := range s.Inventories {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DataResultsValueRoom struct {
	// example:
	//
	// R001
	ProviderHotelRoomId *string `json:"providerHotelRoomId,omitempty" xml:"providerHotelRoomId,omitempty"`
	// example:
	//
	// H001
	ProviderHotelId *string `json:"providerHotelId,omitempty" xml:"providerHotelId,omitempty"`
	// example:
	//
	// Deluxe King Room
	Caption         *string                              `json:"caption,omitempty" xml:"caption,omitempty"`
	Description     *string                              `json:"description,omitempty" xml:"description,omitempty"`
	Size            *DataResultsValueRoomSize            `json:"size,omitempty" xml:"size,omitempty" type:"Struct"`
	Beds            []*DataResultsValueRoomBeds          `json:"beds,omitempty" xml:"beds,omitempty" type:"Repeated"`
	OccupancyPolicy *DataResultsValueRoomOccupancyPolicy `json:"occupancyPolicy,omitempty" xml:"occupancyPolicy,omitempty" type:"Struct"`
	// example:
	//
	// DOUBLE
	HotelRoomType *string `json:"hotelRoomType,omitempty" xml:"hotelRoomType,omitempty"`
	View          *string `json:"view,omitempty" xml:"view,omitempty"`
	HasTerrace    *bool   `json:"hasTerrace,omitempty" xml:"hasTerrace,omitempty"`
	// example:
	//
	// NS
	SmokingPreferences *string                               `json:"smokingPreferences,omitempty" xml:"smokingPreferences,omitempty"`
	EmbeddedAssets     []*DataResultsValueRoomEmbeddedAssets `json:"embeddedAssets,omitempty" xml:"embeddedAssets,omitempty" type:"Repeated"`
}

func (s DataResultsValueRoom) String() string {
	return dara.Prettify(s)
}

func (s DataResultsValueRoom) GoString() string {
	return s.String()
}

func (s *DataResultsValueRoom) GetProviderHotelRoomId() *string {
	return s.ProviderHotelRoomId
}

func (s *DataResultsValueRoom) GetProviderHotelId() *string {
	return s.ProviderHotelId
}

func (s *DataResultsValueRoom) GetCaption() *string {
	return s.Caption
}

func (s *DataResultsValueRoom) GetDescription() *string {
	return s.Description
}

func (s *DataResultsValueRoom) GetSize() *DataResultsValueRoomSize {
	return s.Size
}

func (s *DataResultsValueRoom) GetBeds() []*DataResultsValueRoomBeds {
	return s.Beds
}

func (s *DataResultsValueRoom) GetOccupancyPolicy() *DataResultsValueRoomOccupancyPolicy {
	return s.OccupancyPolicy
}

func (s *DataResultsValueRoom) GetHotelRoomType() *string {
	return s.HotelRoomType
}

func (s *DataResultsValueRoom) GetView() *string {
	return s.View
}

func (s *DataResultsValueRoom) GetHasTerrace() *bool {
	return s.HasTerrace
}

func (s *DataResultsValueRoom) GetSmokingPreferences() *string {
	return s.SmokingPreferences
}

func (s *DataResultsValueRoom) GetEmbeddedAssets() []*DataResultsValueRoomEmbeddedAssets {
	return s.EmbeddedAssets
}

func (s *DataResultsValueRoom) SetProviderHotelRoomId(v string) *DataResultsValueRoom {
	s.ProviderHotelRoomId = &v
	return s
}

func (s *DataResultsValueRoom) SetProviderHotelId(v string) *DataResultsValueRoom {
	s.ProviderHotelId = &v
	return s
}

func (s *DataResultsValueRoom) SetCaption(v string) *DataResultsValueRoom {
	s.Caption = &v
	return s
}

func (s *DataResultsValueRoom) SetDescription(v string) *DataResultsValueRoom {
	s.Description = &v
	return s
}

func (s *DataResultsValueRoom) SetSize(v *DataResultsValueRoomSize) *DataResultsValueRoom {
	s.Size = v
	return s
}

func (s *DataResultsValueRoom) SetBeds(v []*DataResultsValueRoomBeds) *DataResultsValueRoom {
	s.Beds = v
	return s
}

func (s *DataResultsValueRoom) SetOccupancyPolicy(v *DataResultsValueRoomOccupancyPolicy) *DataResultsValueRoom {
	s.OccupancyPolicy = v
	return s
}

func (s *DataResultsValueRoom) SetHotelRoomType(v string) *DataResultsValueRoom {
	s.HotelRoomType = &v
	return s
}

func (s *DataResultsValueRoom) SetView(v string) *DataResultsValueRoom {
	s.View = &v
	return s
}

func (s *DataResultsValueRoom) SetHasTerrace(v bool) *DataResultsValueRoom {
	s.HasTerrace = &v
	return s
}

func (s *DataResultsValueRoom) SetSmokingPreferences(v string) *DataResultsValueRoom {
	s.SmokingPreferences = &v
	return s
}

func (s *DataResultsValueRoom) SetEmbeddedAssets(v []*DataResultsValueRoomEmbeddedAssets) *DataResultsValueRoom {
	s.EmbeddedAssets = v
	return s
}

func (s *DataResultsValueRoom) Validate() error {
	if s.Size != nil {
		if err := s.Size.Validate(); err != nil {
			return err
		}
	}
	if s.Beds != nil {
		for _, item := range s.Beds {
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
	if s.EmbeddedAssets != nil {
		for _, item := range s.EmbeddedAssets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DataResultsValueRoomSize struct {
	// example:
	//
	// 30
	Size *float64 `json:"size,omitempty" xml:"size,omitempty"`
	// example:
	//
	// SQUARE_METER
	Unit *string `json:"unit,omitempty" xml:"unit,omitempty"`
}

func (s DataResultsValueRoomSize) String() string {
	return dara.Prettify(s)
}

func (s DataResultsValueRoomSize) GoString() string {
	return s.String()
}

func (s *DataResultsValueRoomSize) GetSize() *float64 {
	return s.Size
}

func (s *DataResultsValueRoomSize) GetUnit() *string {
	return s.Unit
}

func (s *DataResultsValueRoomSize) SetSize(v float64) *DataResultsValueRoomSize {
	s.Size = &v
	return s
}

func (s *DataResultsValueRoomSize) SetUnit(v string) *DataResultsValueRoomSize {
	s.Unit = &v
	return s
}

func (s *DataResultsValueRoomSize) Validate() error {
	return dara.Validate(s)
}

type DataResultsValueRoomBeds struct {
	// example:
	//
	// 1
	NumBeds *int32 `json:"numBeds,omitempty" xml:"numBeds,omitempty"`
	// example:
	//
	// KING
	BedType     *string `json:"bedType,omitempty" xml:"bedType,omitempty"`
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
}

func (s DataResultsValueRoomBeds) String() string {
	return dara.Prettify(s)
}

func (s DataResultsValueRoomBeds) GoString() string {
	return s.String()
}

func (s *DataResultsValueRoomBeds) GetNumBeds() *int32 {
	return s.NumBeds
}

func (s *DataResultsValueRoomBeds) GetBedType() *string {
	return s.BedType
}

func (s *DataResultsValueRoomBeds) GetDescription() *string {
	return s.Description
}

func (s *DataResultsValueRoomBeds) SetNumBeds(v int32) *DataResultsValueRoomBeds {
	s.NumBeds = &v
	return s
}

func (s *DataResultsValueRoomBeds) SetBedType(v string) *DataResultsValueRoomBeds {
	s.BedType = &v
	return s
}

func (s *DataResultsValueRoomBeds) SetDescription(v string) *DataResultsValueRoomBeds {
	s.Description = &v
	return s
}

func (s *DataResultsValueRoomBeds) Validate() error {
	return dara.Validate(s)
}

type DataResultsValueRoomOccupancyPolicy struct {
	// example:
	//
	// 2
	MaxOccupancy *int32 `json:"maxOccupancy,omitempty" xml:"maxOccupancy,omitempty"`
	// example:
	//
	// 1
	MaxChildOccupancy *int32 `json:"maxChildOccupancy,omitempty" xml:"maxChildOccupancy,omitempty"`
}

func (s DataResultsValueRoomOccupancyPolicy) String() string {
	return dara.Prettify(s)
}

func (s DataResultsValueRoomOccupancyPolicy) GoString() string {
	return s.String()
}

func (s *DataResultsValueRoomOccupancyPolicy) GetMaxOccupancy() *int32 {
	return s.MaxOccupancy
}

func (s *DataResultsValueRoomOccupancyPolicy) GetMaxChildOccupancy() *int32 {
	return s.MaxChildOccupancy
}

func (s *DataResultsValueRoomOccupancyPolicy) SetMaxOccupancy(v int32) *DataResultsValueRoomOccupancyPolicy {
	s.MaxOccupancy = &v
	return s
}

func (s *DataResultsValueRoomOccupancyPolicy) SetMaxChildOccupancy(v int32) *DataResultsValueRoomOccupancyPolicy {
	s.MaxChildOccupancy = &v
	return s
}

func (s *DataResultsValueRoomOccupancyPolicy) Validate() error {
	return dara.Validate(s)
}

type DataResultsValueRoomEmbeddedAssets struct {
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
	// example:
	//
	// 800
	Width *int32 `json:"width,omitempty" xml:"width,omitempty"`
	// example:
	//
	// 600
	Height *int32 `json:"height,omitempty" xml:"height,omitempty"`
}

func (s DataResultsValueRoomEmbeddedAssets) String() string {
	return dara.Prettify(s)
}

func (s DataResultsValueRoomEmbeddedAssets) GoString() string {
	return s.String()
}

func (s *DataResultsValueRoomEmbeddedAssets) GetUrl() *string {
	return s.Url
}

func (s *DataResultsValueRoomEmbeddedAssets) GetWidth() *int32 {
	return s.Width
}

func (s *DataResultsValueRoomEmbeddedAssets) GetHeight() *int32 {
	return s.Height
}

func (s *DataResultsValueRoomEmbeddedAssets) SetUrl(v string) *DataResultsValueRoomEmbeddedAssets {
	s.Url = &v
	return s
}

func (s *DataResultsValueRoomEmbeddedAssets) SetWidth(v int32) *DataResultsValueRoomEmbeddedAssets {
	s.Width = &v
	return s
}

func (s *DataResultsValueRoomEmbeddedAssets) SetHeight(v int32) *DataResultsValueRoomEmbeddedAssets {
	s.Height = &v
	return s
}

func (s *DataResultsValueRoomEmbeddedAssets) Validate() error {
	return dara.Validate(s)
}

type DataResultsValueInventories struct {
	// example:
	//
	// T1
	AvailabilityToken *string `json:"availabilityToken,omitempty" xml:"availabilityToken,omitempty"`
	// example:
	//
	// PAY_NOW
	RateType *string `json:"rateType,omitempty" xml:"rateType,omitempty"`
	// example:
	//
	// true
	BreakfastIncluded *bool                                `json:"breakfastIncluded,omitempty" xml:"breakfastIncluded,omitempty"`
	MealPlan          *DataResultsValueInventoriesMealPlan `json:"mealPlan,omitempty" xml:"mealPlan,omitempty" type:"Struct"`
	WifiIncluded      *bool                                `json:"wifiIncluded,omitempty" xml:"wifiIncluded,omitempty"`
	// example:
	//
	// USD
	Currency             *string                                          `json:"currency,omitempty" xml:"currency,omitempty"`
	ProviderOriginalRate *DataResultsValueInventoriesProviderOriginalRate `json:"providerOriginalRate,omitempty" xml:"providerOriginalRate,omitempty" type:"Struct"`
	// example:
	//
	// 1
	NumChargedRooms *int32 `json:"numChargedRooms,omitempty" xml:"numChargedRooms,omitempty"`
	// example:
	//
	// true
	Refundable         *bool                                          `json:"refundable,omitempty" xml:"refundable,omitempty"`
	CancellationPolicy *DataResultsValueInventoriesCancellationPolicy `json:"cancellationPolicy,omitempty" xml:"cancellationPolicy,omitempty" type:"Struct"`
	// example:
	//
	// 0
	CommissionRate *float64 `json:"commissionRate,omitempty" xml:"commissionRate,omitempty"`
}

func (s DataResultsValueInventories) String() string {
	return dara.Prettify(s)
}

func (s DataResultsValueInventories) GoString() string {
	return s.String()
}

func (s *DataResultsValueInventories) GetAvailabilityToken() *string {
	return s.AvailabilityToken
}

func (s *DataResultsValueInventories) GetRateType() *string {
	return s.RateType
}

func (s *DataResultsValueInventories) GetBreakfastIncluded() *bool {
	return s.BreakfastIncluded
}

func (s *DataResultsValueInventories) GetMealPlan() *DataResultsValueInventoriesMealPlan {
	return s.MealPlan
}

func (s *DataResultsValueInventories) GetWifiIncluded() *bool {
	return s.WifiIncluded
}

func (s *DataResultsValueInventories) GetCurrency() *string {
	return s.Currency
}

func (s *DataResultsValueInventories) GetProviderOriginalRate() *DataResultsValueInventoriesProviderOriginalRate {
	return s.ProviderOriginalRate
}

func (s *DataResultsValueInventories) GetNumChargedRooms() *int32 {
	return s.NumChargedRooms
}

func (s *DataResultsValueInventories) GetRefundable() *bool {
	return s.Refundable
}

func (s *DataResultsValueInventories) GetCancellationPolicy() *DataResultsValueInventoriesCancellationPolicy {
	return s.CancellationPolicy
}

func (s *DataResultsValueInventories) GetCommissionRate() *float64 {
	return s.CommissionRate
}

func (s *DataResultsValueInventories) SetAvailabilityToken(v string) *DataResultsValueInventories {
	s.AvailabilityToken = &v
	return s
}

func (s *DataResultsValueInventories) SetRateType(v string) *DataResultsValueInventories {
	s.RateType = &v
	return s
}

func (s *DataResultsValueInventories) SetBreakfastIncluded(v bool) *DataResultsValueInventories {
	s.BreakfastIncluded = &v
	return s
}

func (s *DataResultsValueInventories) SetMealPlan(v *DataResultsValueInventoriesMealPlan) *DataResultsValueInventories {
	s.MealPlan = v
	return s
}

func (s *DataResultsValueInventories) SetWifiIncluded(v bool) *DataResultsValueInventories {
	s.WifiIncluded = &v
	return s
}

func (s *DataResultsValueInventories) SetCurrency(v string) *DataResultsValueInventories {
	s.Currency = &v
	return s
}

func (s *DataResultsValueInventories) SetProviderOriginalRate(v *DataResultsValueInventoriesProviderOriginalRate) *DataResultsValueInventories {
	s.ProviderOriginalRate = v
	return s
}

func (s *DataResultsValueInventories) SetNumChargedRooms(v int32) *DataResultsValueInventories {
	s.NumChargedRooms = &v
	return s
}

func (s *DataResultsValueInventories) SetRefundable(v bool) *DataResultsValueInventories {
	s.Refundable = &v
	return s
}

func (s *DataResultsValueInventories) SetCancellationPolicy(v *DataResultsValueInventoriesCancellationPolicy) *DataResultsValueInventories {
	s.CancellationPolicy = v
	return s
}

func (s *DataResultsValueInventories) SetCommissionRate(v float64) *DataResultsValueInventories {
	s.CommissionRate = &v
	return s
}

func (s *DataResultsValueInventories) Validate() error {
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
	if s.CancellationPolicy != nil {
		if err := s.CancellationPolicy.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DataResultsValueInventoriesMealPlan struct {
	// example:
	//
	// BF
	Code *string                                 `json:"code,omitempty" xml:"code,omitempty"`
	Pax  *DataResultsValueInventoriesMealPlanPax `json:"pax,omitempty" xml:"pax,omitempty" type:"Struct"`
}

func (s DataResultsValueInventoriesMealPlan) String() string {
	return dara.Prettify(s)
}

func (s DataResultsValueInventoriesMealPlan) GoString() string {
	return s.String()
}

func (s *DataResultsValueInventoriesMealPlan) GetCode() *string {
	return s.Code
}

func (s *DataResultsValueInventoriesMealPlan) GetPax() *DataResultsValueInventoriesMealPlanPax {
	return s.Pax
}

func (s *DataResultsValueInventoriesMealPlan) SetCode(v string) *DataResultsValueInventoriesMealPlan {
	s.Code = &v
	return s
}

func (s *DataResultsValueInventoriesMealPlan) SetPax(v *DataResultsValueInventoriesMealPlanPax) *DataResultsValueInventoriesMealPlan {
	s.Pax = v
	return s
}

func (s *DataResultsValueInventoriesMealPlan) Validate() error {
	if s.Pax != nil {
		if err := s.Pax.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DataResultsValueInventoriesMealPlanPax struct {
	// example:
	//
	// 1
	Adults *int32 `json:"adults,omitempty" xml:"adults,omitempty"`
}

func (s DataResultsValueInventoriesMealPlanPax) String() string {
	return dara.Prettify(s)
}

func (s DataResultsValueInventoriesMealPlanPax) GoString() string {
	return s.String()
}

func (s *DataResultsValueInventoriesMealPlanPax) GetAdults() *int32 {
	return s.Adults
}

func (s *DataResultsValueInventoriesMealPlanPax) SetAdults(v int32) *DataResultsValueInventoriesMealPlanPax {
	s.Adults = &v
	return s
}

func (s *DataResultsValueInventoriesMealPlanPax) Validate() error {
	return dara.Validate(s)
}

type DataResultsValueInventoriesProviderOriginalRate struct {
	// example:
	//
	// USD
	Currency *string `json:"currency,omitempty" xml:"currency,omitempty"`
	// example:
	//
	// 100.00
	TotalFare *float64 `json:"totalFare,omitempty" xml:"totalFare,omitempty"`
	// example:
	//
	// 0
	Taxes *float64 `json:"taxes,omitempty" xml:"taxes,omitempty"`
	// example:
	//
	// 0
	Fees *float64 `json:"fees,omitempty" xml:"fees,omitempty"`
}

func (s DataResultsValueInventoriesProviderOriginalRate) String() string {
	return dara.Prettify(s)
}

func (s DataResultsValueInventoriesProviderOriginalRate) GoString() string {
	return s.String()
}

func (s *DataResultsValueInventoriesProviderOriginalRate) GetCurrency() *string {
	return s.Currency
}

func (s *DataResultsValueInventoriesProviderOriginalRate) GetTotalFare() *float64 {
	return s.TotalFare
}

func (s *DataResultsValueInventoriesProviderOriginalRate) GetTaxes() *float64 {
	return s.Taxes
}

func (s *DataResultsValueInventoriesProviderOriginalRate) GetFees() *float64 {
	return s.Fees
}

func (s *DataResultsValueInventoriesProviderOriginalRate) SetCurrency(v string) *DataResultsValueInventoriesProviderOriginalRate {
	s.Currency = &v
	return s
}

func (s *DataResultsValueInventoriesProviderOriginalRate) SetTotalFare(v float64) *DataResultsValueInventoriesProviderOriginalRate {
	s.TotalFare = &v
	return s
}

func (s *DataResultsValueInventoriesProviderOriginalRate) SetTaxes(v float64) *DataResultsValueInventoriesProviderOriginalRate {
	s.Taxes = &v
	return s
}

func (s *DataResultsValueInventoriesProviderOriginalRate) SetFees(v float64) *DataResultsValueInventoriesProviderOriginalRate {
	s.Fees = &v
	return s
}

func (s *DataResultsValueInventoriesProviderOriginalRate) Validate() error {
	return dara.Validate(s)
}

type DataResultsValueInventoriesCancellationPolicy struct {
	ProviderCancellationPolicyInfoList []*DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList `json:"providerCancellationPolicyInfoList,omitempty" xml:"providerCancellationPolicyInfoList,omitempty" type:"Repeated"`
}

func (s DataResultsValueInventoriesCancellationPolicy) String() string {
	return dara.Prettify(s)
}

func (s DataResultsValueInventoriesCancellationPolicy) GoString() string {
	return s.String()
}

func (s *DataResultsValueInventoriesCancellationPolicy) GetProviderCancellationPolicyInfoList() []*DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList {
	return s.ProviderCancellationPolicyInfoList
}

func (s *DataResultsValueInventoriesCancellationPolicy) SetProviderCancellationPolicyInfoList(v []*DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList) *DataResultsValueInventoriesCancellationPolicy {
	s.ProviderCancellationPolicyInfoList = v
	return s
}

func (s *DataResultsValueInventoriesCancellationPolicy) Validate() error {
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

type DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList struct {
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
	// 1
	NightCount *int32 `json:"nightCount,omitempty" xml:"nightCount,omitempty"`
	// example:
	//
	// USD
	Currency *string `json:"currency,omitempty" xml:"currency,omitempty"`
}

func (s DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList) String() string {
	return dara.Prettify(s)
}

func (s DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList) GoString() string {
	return s.String()
}

func (s *DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList) GetCancelDateTime() *string {
	return s.CancelDateTime
}

func (s *DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList) GetCancellationFee() *float64 {
	return s.CancellationFee
}

func (s *DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList) GetNightCount() *int32 {
	return s.NightCount
}

func (s *DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList) GetCurrency() *string {
	return s.Currency
}

func (s *DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList) SetCancelDateTime(v string) *DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList {
	s.CancelDateTime = &v
	return s
}

func (s *DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList) SetCancellationFee(v float64) *DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList {
	s.CancellationFee = &v
	return s
}

func (s *DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList) SetNightCount(v int32) *DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList {
	s.NightCount = &v
	return s
}

func (s *DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList) SetCurrency(v string) *DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList {
	s.Currency = &v
	return s
}

func (s *DataResultsValueInventoriesCancellationPolicyProviderCancellationPolicyInfoList) Validate() error {
	return dara.Validate(s)
}
