// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaHotelListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *TravelokaHotelListResponseBodyData) *TravelokaHotelListResponseBody
	GetData() *TravelokaHotelListResponseBodyData
	SetErrorCode(v string) *TravelokaHotelListResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *TravelokaHotelListResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *TravelokaHotelListResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TravelokaHotelListResponseBody
	GetSuccess() *bool
	SetTracerId(v string) *TravelokaHotelListResponseBody
	GetTracerId() *string
}

type TravelokaHotelListResponseBody struct {
	Data *TravelokaHotelListResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s TravelokaHotelListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelListResponseBody) GoString() string {
	return s.String()
}

func (s *TravelokaHotelListResponseBody) GetData() *TravelokaHotelListResponseBodyData {
	return s.Data
}

func (s *TravelokaHotelListResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *TravelokaHotelListResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *TravelokaHotelListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TravelokaHotelListResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TravelokaHotelListResponseBody) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaHotelListResponseBody) SetData(v *TravelokaHotelListResponseBodyData) *TravelokaHotelListResponseBody {
	s.Data = v
	return s
}

func (s *TravelokaHotelListResponseBody) SetErrorCode(v string) *TravelokaHotelListResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *TravelokaHotelListResponseBody) SetErrorMsg(v string) *TravelokaHotelListResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *TravelokaHotelListResponseBody) SetRequestId(v string) *TravelokaHotelListResponseBody {
	s.RequestId = &v
	return s
}

func (s *TravelokaHotelListResponseBody) SetSuccess(v bool) *TravelokaHotelListResponseBody {
	s.Success = &v
	return s
}

func (s *TravelokaHotelListResponseBody) SetTracerId(v string) *TravelokaHotelListResponseBody {
	s.TracerId = &v
	return s
}

func (s *TravelokaHotelListResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaHotelListResponseBodyData struct {
	Results []*TravelokaHotelListResponseBodyDataResults `json:"results,omitempty" xml:"results,omitempty" type:"Repeated"`
}

func (s TravelokaHotelListResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelListResponseBodyData) GoString() string {
	return s.String()
}

func (s *TravelokaHotelListResponseBodyData) GetResults() []*TravelokaHotelListResponseBodyDataResults {
	return s.Results
}

func (s *TravelokaHotelListResponseBodyData) SetResults(v []*TravelokaHotelListResponseBodyDataResults) *TravelokaHotelListResponseBodyData {
	s.Results = v
	return s
}

func (s *TravelokaHotelListResponseBodyData) Validate() error {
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

type TravelokaHotelListResponseBodyDataResults struct {
	TracerId       *string                                                  `json:"TracerId,omitempty" xml:"TracerId,omitempty"`
	HotelInventory *TravelokaHotelListResponseBodyDataResultsHotelInventory `json:"hotelInventory,omitempty" xml:"hotelInventory,omitempty" type:"Struct"`
	// example:
	//
	// H001
	ProviderHotelId *string                                           `json:"providerHotelId,omitempty" xml:"providerHotelId,omitempty"`
	Rooms           []*TravelokaHotelListResponseBodyDataResultsRooms `json:"rooms,omitempty" xml:"rooms,omitempty" type:"Repeated"`
}

func (s TravelokaHotelListResponseBodyDataResults) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelListResponseBodyDataResults) GoString() string {
	return s.String()
}

func (s *TravelokaHotelListResponseBodyDataResults) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaHotelListResponseBodyDataResults) GetHotelInventory() *TravelokaHotelListResponseBodyDataResultsHotelInventory {
	return s.HotelInventory
}

func (s *TravelokaHotelListResponseBodyDataResults) GetProviderHotelId() *string {
	return s.ProviderHotelId
}

func (s *TravelokaHotelListResponseBodyDataResults) GetRooms() []*TravelokaHotelListResponseBodyDataResultsRooms {
	return s.Rooms
}

func (s *TravelokaHotelListResponseBodyDataResults) SetTracerId(v string) *TravelokaHotelListResponseBodyDataResults {
	s.TracerId = &v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResults) SetHotelInventory(v *TravelokaHotelListResponseBodyDataResultsHotelInventory) *TravelokaHotelListResponseBodyDataResults {
	s.HotelInventory = v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResults) SetProviderHotelId(v string) *TravelokaHotelListResponseBodyDataResults {
	s.ProviderHotelId = &v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResults) SetRooms(v []*TravelokaHotelListResponseBodyDataResultsRooms) *TravelokaHotelListResponseBodyDataResults {
	s.Rooms = v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResults) Validate() error {
	if s.HotelInventory != nil {
		if err := s.HotelInventory.Validate(); err != nil {
			return err
		}
	}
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

type TravelokaHotelListResponseBodyDataResultsHotelInventory struct {
	// example:
	//
	// USD
	Currency *string `json:"currency,omitempty" xml:"currency,omitempty"`
	// example:
	//
	// Deluxe King Room
	HotelRoomName *string `json:"hotelRoomName,omitempty" xml:"hotelRoomName,omitempty"`
	// example:
	//
	// 0
	MaxExtraBeds *int32 `json:"maxExtraBeds,omitempty" xml:"maxExtraBeds,omitempty"`
	// example:
	//
	// 1
	NumChargedRooms      *int32                                                                       `json:"numChargedRooms,omitempty" xml:"numChargedRooms,omitempty"`
	ProviderOriginalRate *TravelokaHotelListResponseBodyDataResultsHotelInventoryProviderOriginalRate `json:"providerOriginalRate,omitempty" xml:"providerOriginalRate,omitempty" type:"Struct"`
}

func (s TravelokaHotelListResponseBodyDataResultsHotelInventory) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelListResponseBodyDataResultsHotelInventory) GoString() string {
	return s.String()
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventory) GetCurrency() *string {
	return s.Currency
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventory) GetHotelRoomName() *string {
	return s.HotelRoomName
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventory) GetMaxExtraBeds() *int32 {
	return s.MaxExtraBeds
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventory) GetNumChargedRooms() *int32 {
	return s.NumChargedRooms
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventory) GetProviderOriginalRate() *TravelokaHotelListResponseBodyDataResultsHotelInventoryProviderOriginalRate {
	return s.ProviderOriginalRate
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventory) SetCurrency(v string) *TravelokaHotelListResponseBodyDataResultsHotelInventory {
	s.Currency = &v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventory) SetHotelRoomName(v string) *TravelokaHotelListResponseBodyDataResultsHotelInventory {
	s.HotelRoomName = &v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventory) SetMaxExtraBeds(v int32) *TravelokaHotelListResponseBodyDataResultsHotelInventory {
	s.MaxExtraBeds = &v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventory) SetNumChargedRooms(v int32) *TravelokaHotelListResponseBodyDataResultsHotelInventory {
	s.NumChargedRooms = &v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventory) SetProviderOriginalRate(v *TravelokaHotelListResponseBodyDataResultsHotelInventoryProviderOriginalRate) *TravelokaHotelListResponseBodyDataResultsHotelInventory {
	s.ProviderOriginalRate = v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventory) Validate() error {
	if s.ProviderOriginalRate != nil {
		if err := s.ProviderOriginalRate.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaHotelListResponseBodyDataResultsHotelInventoryProviderOriginalRate struct {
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

func (s TravelokaHotelListResponseBodyDataResultsHotelInventoryProviderOriginalRate) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelListResponseBodyDataResultsHotelInventoryProviderOriginalRate) GoString() string {
	return s.String()
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventoryProviderOriginalRate) GetFees() *float64 {
	return s.Fees
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventoryProviderOriginalRate) GetTaxes() *float64 {
	return s.Taxes
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventoryProviderOriginalRate) GetTotalFare() *float64 {
	return s.TotalFare
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventoryProviderOriginalRate) SetFees(v float64) *TravelokaHotelListResponseBodyDataResultsHotelInventoryProviderOriginalRate {
	s.Fees = &v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventoryProviderOriginalRate) SetTaxes(v float64) *TravelokaHotelListResponseBodyDataResultsHotelInventoryProviderOriginalRate {
	s.Taxes = &v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventoryProviderOriginalRate) SetTotalFare(v float64) *TravelokaHotelListResponseBodyDataResultsHotelInventoryProviderOriginalRate {
	s.TotalFare = &v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResultsHotelInventoryProviderOriginalRate) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelListResponseBodyDataResultsRooms struct {
	Beds            []*TravelokaHotelListResponseBodyDataResultsRoomsBeds          `json:"beds,omitempty" xml:"beds,omitempty" type:"Repeated"`
	OccupancyPolicy *TravelokaHotelListResponseBodyDataResultsRoomsOccupancyPolicy `json:"occupancyPolicy,omitempty" xml:"occupancyPolicy,omitempty" type:"Struct"`
	// example:
	//
	// R001
	ProviderHotelRoomId *string `json:"providerHotelRoomId,omitempty" xml:"providerHotelRoomId,omitempty"`
	// example:
	//
	// PAY_NOW
	RateType *string `json:"rateType,omitempty" xml:"rateType,omitempty"`
}

func (s TravelokaHotelListResponseBodyDataResultsRooms) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelListResponseBodyDataResultsRooms) GoString() string {
	return s.String()
}

func (s *TravelokaHotelListResponseBodyDataResultsRooms) GetBeds() []*TravelokaHotelListResponseBodyDataResultsRoomsBeds {
	return s.Beds
}

func (s *TravelokaHotelListResponseBodyDataResultsRooms) GetOccupancyPolicy() *TravelokaHotelListResponseBodyDataResultsRoomsOccupancyPolicy {
	return s.OccupancyPolicy
}

func (s *TravelokaHotelListResponseBodyDataResultsRooms) GetProviderHotelRoomId() *string {
	return s.ProviderHotelRoomId
}

func (s *TravelokaHotelListResponseBodyDataResultsRooms) GetRateType() *string {
	return s.RateType
}

func (s *TravelokaHotelListResponseBodyDataResultsRooms) SetBeds(v []*TravelokaHotelListResponseBodyDataResultsRoomsBeds) *TravelokaHotelListResponseBodyDataResultsRooms {
	s.Beds = v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResultsRooms) SetOccupancyPolicy(v *TravelokaHotelListResponseBodyDataResultsRoomsOccupancyPolicy) *TravelokaHotelListResponseBodyDataResultsRooms {
	s.OccupancyPolicy = v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResultsRooms) SetProviderHotelRoomId(v string) *TravelokaHotelListResponseBodyDataResultsRooms {
	s.ProviderHotelRoomId = &v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResultsRooms) SetRateType(v string) *TravelokaHotelListResponseBodyDataResultsRooms {
	s.RateType = &v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResultsRooms) Validate() error {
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
	return nil
}

type TravelokaHotelListResponseBodyDataResultsRoomsBeds struct {
	// example:
	//
	// KING
	BedType *string `json:"bedType,omitempty" xml:"bedType,omitempty"`
	// example:
	//
	// 1
	NumBeds *int32 `json:"numBeds,omitempty" xml:"numBeds,omitempty"`
}

func (s TravelokaHotelListResponseBodyDataResultsRoomsBeds) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelListResponseBodyDataResultsRoomsBeds) GoString() string {
	return s.String()
}

func (s *TravelokaHotelListResponseBodyDataResultsRoomsBeds) GetBedType() *string {
	return s.BedType
}

func (s *TravelokaHotelListResponseBodyDataResultsRoomsBeds) GetNumBeds() *int32 {
	return s.NumBeds
}

func (s *TravelokaHotelListResponseBodyDataResultsRoomsBeds) SetBedType(v string) *TravelokaHotelListResponseBodyDataResultsRoomsBeds {
	s.BedType = &v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResultsRoomsBeds) SetNumBeds(v int32) *TravelokaHotelListResponseBodyDataResultsRoomsBeds {
	s.NumBeds = &v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResultsRoomsBeds) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelListResponseBodyDataResultsRoomsOccupancyPolicy struct {
	// example:
	//
	// 1
	MaxChildOccupancy *int32 `json:"maxChildOccupancy,omitempty" xml:"maxChildOccupancy,omitempty"`
	// example:
	//
	// 3
	MaxOccupancy *int32 `json:"maxOccupancy,omitempty" xml:"maxOccupancy,omitempty"`
}

func (s TravelokaHotelListResponseBodyDataResultsRoomsOccupancyPolicy) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelListResponseBodyDataResultsRoomsOccupancyPolicy) GoString() string {
	return s.String()
}

func (s *TravelokaHotelListResponseBodyDataResultsRoomsOccupancyPolicy) GetMaxChildOccupancy() *int32 {
	return s.MaxChildOccupancy
}

func (s *TravelokaHotelListResponseBodyDataResultsRoomsOccupancyPolicy) GetMaxOccupancy() *int32 {
	return s.MaxOccupancy
}

func (s *TravelokaHotelListResponseBodyDataResultsRoomsOccupancyPolicy) SetMaxChildOccupancy(v int32) *TravelokaHotelListResponseBodyDataResultsRoomsOccupancyPolicy {
	s.MaxChildOccupancy = &v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResultsRoomsOccupancyPolicy) SetMaxOccupancy(v int32) *TravelokaHotelListResponseBodyDataResultsRoomsOccupancyPolicy {
	s.MaxOccupancy = &v
	return s
}

func (s *TravelokaHotelListResponseBodyDataResultsRoomsOccupancyPolicy) Validate() error {
	return dara.Validate(s)
}
