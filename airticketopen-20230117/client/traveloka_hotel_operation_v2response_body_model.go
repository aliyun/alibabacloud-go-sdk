// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaHotelOperationV2ResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *TravelokaHotelOperationV2ResponseBodyData) *TravelokaHotelOperationV2ResponseBody
	GetData() *TravelokaHotelOperationV2ResponseBodyData
	SetErrorCode(v string) *TravelokaHotelOperationV2ResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *TravelokaHotelOperationV2ResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *TravelokaHotelOperationV2ResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TravelokaHotelOperationV2ResponseBody
	GetSuccess() *bool
	SetTracerId(v string) *TravelokaHotelOperationV2ResponseBody
	GetTracerId() *string
}

type TravelokaHotelOperationV2ResponseBody struct {
	Data *TravelokaHotelOperationV2ResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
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

func (s TravelokaHotelOperationV2ResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBody) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBody) GetData() *TravelokaHotelOperationV2ResponseBodyData {
	return s.Data
}

func (s *TravelokaHotelOperationV2ResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *TravelokaHotelOperationV2ResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *TravelokaHotelOperationV2ResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TravelokaHotelOperationV2ResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TravelokaHotelOperationV2ResponseBody) GetTracerId() *string {
	return s.TracerId
}

func (s *TravelokaHotelOperationV2ResponseBody) SetData(v *TravelokaHotelOperationV2ResponseBodyData) *TravelokaHotelOperationV2ResponseBody {
	s.Data = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBody) SetErrorCode(v string) *TravelokaHotelOperationV2ResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBody) SetErrorMsg(v string) *TravelokaHotelOperationV2ResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBody) SetRequestId(v string) *TravelokaHotelOperationV2ResponseBody {
	s.RequestId = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBody) SetSuccess(v bool) *TravelokaHotelOperationV2ResponseBody {
	s.Success = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBody) SetTracerId(v string) *TravelokaHotelOperationV2ResponseBody {
	s.TracerId = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaHotelOperationV2ResponseBodyData struct {
	Errors []*TravelokaHotelOperationV2ResponseBodyDataErrors `json:"errors,omitempty" xml:"errors,omitempty" type:"Repeated"`
	Hotels []*TravelokaHotelOperationV2ResponseBodyDataHotels `json:"hotels,omitempty" xml:"hotels,omitempty" type:"Repeated"`
}

func (s TravelokaHotelOperationV2ResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyData) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyData) GetErrors() []*TravelokaHotelOperationV2ResponseBodyDataErrors {
	return s.Errors
}

func (s *TravelokaHotelOperationV2ResponseBodyData) GetHotels() []*TravelokaHotelOperationV2ResponseBodyDataHotels {
	return s.Hotels
}

func (s *TravelokaHotelOperationV2ResponseBodyData) SetErrors(v []*TravelokaHotelOperationV2ResponseBodyDataErrors) *TravelokaHotelOperationV2ResponseBodyData {
	s.Errors = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyData) SetHotels(v []*TravelokaHotelOperationV2ResponseBodyDataHotels) *TravelokaHotelOperationV2ResponseBodyData {
	s.Hotels = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyData) Validate() error {
	if s.Errors != nil {
		for _, item := range s.Errors {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Hotels != nil {
		for _, item := range s.Hotels {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type TravelokaHotelOperationV2ResponseBodyDataErrors struct {
	// example:
	//
	// H001
	ErrorId *string `json:"errorId,omitempty" xml:"errorId,omitempty"`
	// example:
	//
	// 酒店 NOT_EXIST 不存在或无静态数据
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// example:
	//
	// NOT_FOUND
	ErrorStatus *string `json:"errorStatus,omitempty" xml:"errorStatus,omitempty"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataErrors) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataErrors) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataErrors) GetErrorId() *string {
	return s.ErrorId
}

func (s *TravelokaHotelOperationV2ResponseBodyDataErrors) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *TravelokaHotelOperationV2ResponseBodyDataErrors) GetErrorStatus() *string {
	return s.ErrorStatus
}

func (s *TravelokaHotelOperationV2ResponseBodyDataErrors) SetErrorId(v string) *TravelokaHotelOperationV2ResponseBodyDataErrors {
	s.ErrorId = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataErrors) SetErrorMessage(v string) *TravelokaHotelOperationV2ResponseBodyDataErrors {
	s.ErrorMessage = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataErrors) SetErrorStatus(v string) *TravelokaHotelOperationV2ResponseBodyDataErrors {
	s.ErrorStatus = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataErrors) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelOperationV2ResponseBodyDataHotels struct {
	Property *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty `json:"property,omitempty" xml:"property,omitempty" type:"Struct"`
	// example:
	//
	// FLIGGY_GLOBAL_HOTEL
	ProviderId *string                                                 `json:"providerId,omitempty" xml:"providerId,omitempty"`
	Rooms      []*TravelokaHotelOperationV2ResponseBodyDataHotelsRooms `json:"rooms,omitempty" xml:"rooms,omitempty" type:"Repeated"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotels) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotels) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotels) GetProperty() *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty {
	return s.Property
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotels) GetProviderId() *string {
	return s.ProviderId
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotels) GetRooms() []*TravelokaHotelOperationV2ResponseBodyDataHotelsRooms {
	return s.Rooms
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotels) SetProperty(v *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) *TravelokaHotelOperationV2ResponseBodyDataHotels {
	s.Property = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotels) SetProviderId(v string) *TravelokaHotelOperationV2ResponseBodyDataHotels {
	s.ProviderId = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotels) SetRooms(v []*TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) *TravelokaHotelOperationV2ResponseBodyDataHotels {
	s.Rooms = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotels) Validate() error {
	if s.Property != nil {
		if err := s.Property.Validate(); err != nil {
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

type TravelokaHotelOperationV2ResponseBodyDataHotelsProperty struct {
	PropertyCategorization *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCategorization `json:"propertyCategorization,omitempty" xml:"propertyCategorization,omitempty" type:"Struct"`
	PropertyCheckInOut     *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCheckInOut     `json:"propertyCheckInOut,omitempty" xml:"propertyCheckInOut,omitempty" type:"Struct"`
	PropertyDescription    *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyDescription    `json:"propertyDescription,omitempty" xml:"propertyDescription,omitempty" type:"Struct"`
	PropertyFacilities     *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilities     `json:"propertyFacilities,omitempty" xml:"propertyFacilities,omitempty" type:"Struct"`
	PropertyImages         []*TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages       `json:"propertyImages,omitempty" xml:"propertyImages,omitempty" type:"Repeated"`
	PropertyLocation       *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocation       `json:"propertyLocation,omitempty" xml:"propertyLocation,omitempty" type:"Struct"`
	PropertyName           *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyName           `json:"propertyName,omitempty" xml:"propertyName,omitempty" type:"Struct"`
	PropertyPaymentMethod  *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyPaymentMethod  `json:"propertyPaymentMethod,omitempty" xml:"propertyPaymentMethod,omitempty" type:"Struct"`
	PropertyStatistics     *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics     `json:"propertyStatistics,omitempty" xml:"propertyStatistics,omitempty" type:"Struct"`
	// example:
	//
	// H001
	ProviderPropertyId *string `json:"providerPropertyId,omitempty" xml:"providerPropertyId,omitempty"`
	// example:
	//
	// ACTIVE
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) GetPropertyCategorization() *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCategorization {
	return s.PropertyCategorization
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) GetPropertyCheckInOut() *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCheckInOut {
	return s.PropertyCheckInOut
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) GetPropertyDescription() *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyDescription {
	return s.PropertyDescription
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) GetPropertyFacilities() *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilities {
	return s.PropertyFacilities
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) GetPropertyImages() []*TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages {
	return s.PropertyImages
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) GetPropertyLocation() *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocation {
	return s.PropertyLocation
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) GetPropertyName() *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyName {
	return s.PropertyName
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) GetPropertyPaymentMethod() *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyPaymentMethod {
	return s.PropertyPaymentMethod
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) GetPropertyStatistics() *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics {
	return s.PropertyStatistics
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) GetProviderPropertyId() *string {
	return s.ProviderPropertyId
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) GetStatus() *string {
	return s.Status
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) SetPropertyCategorization(v *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCategorization) *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty {
	s.PropertyCategorization = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) SetPropertyCheckInOut(v *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCheckInOut) *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty {
	s.PropertyCheckInOut = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) SetPropertyDescription(v *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyDescription) *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty {
	s.PropertyDescription = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) SetPropertyFacilities(v *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilities) *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty {
	s.PropertyFacilities = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) SetPropertyImages(v []*TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty {
	s.PropertyImages = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) SetPropertyLocation(v *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocation) *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty {
	s.PropertyLocation = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) SetPropertyName(v *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyName) *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty {
	s.PropertyName = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) SetPropertyPaymentMethod(v *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyPaymentMethod) *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty {
	s.PropertyPaymentMethod = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) SetPropertyStatistics(v *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics) *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty {
	s.PropertyStatistics = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) SetProviderPropertyId(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty {
	s.ProviderPropertyId = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) SetStatus(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty {
	s.Status = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsProperty) Validate() error {
	if s.PropertyCategorization != nil {
		if err := s.PropertyCategorization.Validate(); err != nil {
			return err
		}
	}
	if s.PropertyCheckInOut != nil {
		if err := s.PropertyCheckInOut.Validate(); err != nil {
			return err
		}
	}
	if s.PropertyDescription != nil {
		if err := s.PropertyDescription.Validate(); err != nil {
			return err
		}
	}
	if s.PropertyFacilities != nil {
		if err := s.PropertyFacilities.Validate(); err != nil {
			return err
		}
	}
	if s.PropertyImages != nil {
		for _, item := range s.PropertyImages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PropertyLocation != nil {
		if err := s.PropertyLocation.Validate(); err != nil {
			return err
		}
	}
	if s.PropertyName != nil {
		if err := s.PropertyName.Validate(); err != nil {
			return err
		}
	}
	if s.PropertyPaymentMethod != nil {
		if err := s.PropertyPaymentMethod.Validate(); err != nil {
			return err
		}
	}
	if s.PropertyStatistics != nil {
		if err := s.PropertyStatistics.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCategorization struct {
	// example:
	//
	// HOTEL
	PropertyType *string `json:"propertyType,omitempty" xml:"propertyType,omitempty"`
	// example:
	//
	// 4.5
	StarRating *float64 `json:"starRating,omitempty" xml:"starRating,omitempty"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCategorization) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCategorization) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCategorization) GetPropertyType() *string {
	return s.PropertyType
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCategorization) GetStarRating() *float64 {
	return s.StarRating
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCategorization) SetPropertyType(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCategorization {
	s.PropertyType = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCategorization) SetStarRating(v float64) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCategorization {
	s.StarRating = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCategorization) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCheckInOut struct {
	// example:
	//
	// 14:00
	CheckInTime *string `json:"checkInTime,omitempty" xml:"checkInTime,omitempty"`
	// example:
	//
	// 12:00
	CheckOutTime *string `json:"checkOutTime,omitempty" xml:"checkOutTime,omitempty"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCheckInOut) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCheckInOut) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCheckInOut) GetCheckInTime() *string {
	return s.CheckInTime
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCheckInOut) GetCheckOutTime() *string {
	return s.CheckOutTime
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCheckInOut) SetCheckInTime(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCheckInOut {
	s.CheckInTime = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCheckInOut) SetCheckOutTime(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCheckInOut {
	s.CheckOutTime = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyCheckInOut) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyDescription struct {
	General *string `json:"general,omitempty" xml:"general,omitempty"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyDescription) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyDescription) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyDescription) GetGeneral() *string {
	return s.General
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyDescription) SetGeneral(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyDescription {
	s.General = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyDescription) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilities struct {
	Facilities []*TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilities `json:"facilities,omitempty" xml:"facilities,omitempty" type:"Repeated"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilities) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilities) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilities) GetFacilities() []*TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilities {
	return s.Facilities
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilities) SetFacilities(v []*TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilities) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilities {
	s.Facilities = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilities) Validate() error {
	if s.Facilities != nil {
		for _, item := range s.Facilities {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilities struct {
	// example:
	//
	// WIFI_ACCESS
	FacilityType *string                                                                                     `json:"facilityType,omitempty" xml:"facilityType,omitempty"`
	FeeInfo      *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilitiesFeeInfo `json:"feeInfo,omitempty" xml:"feeInfo,omitempty" type:"Struct"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilities) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilities) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilities) GetFacilityType() *string {
	return s.FacilityType
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilities) GetFeeInfo() *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilitiesFeeInfo {
	return s.FeeInfo
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilities) SetFacilityType(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilities {
	s.FacilityType = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilities) SetFeeInfo(v *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilitiesFeeInfo) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilities {
	s.FeeInfo = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilities) Validate() error {
	if s.FeeInfo != nil {
		if err := s.FeeInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilitiesFeeInfo struct {
	// example:
	//
	// true
	IsFree *bool `json:"isFree,omitempty" xml:"isFree,omitempty"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilitiesFeeInfo) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilitiesFeeInfo) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilitiesFeeInfo) GetIsFree() *bool {
	return s.IsFree
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilitiesFeeInfo) SetIsFree(v bool) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilitiesFeeInfo {
	s.IsFree = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyFacilitiesFacilitiesFeeInfo) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages struct {
	// example:
	//
	// PRIMARY_IMAGE
	Caption *string `json:"caption,omitempty" xml:"caption,omitempty"`
	// example:
	//
	// 600
	Height *int32 `json:"height,omitempty" xml:"height,omitempty"`
	// example:
	//
	// true
	IsActive *bool `json:"isActive,omitempty" xml:"isActive,omitempty"`
	// example:
	//
	// true
	IsMain *bool `json:"isMain,omitempty" xml:"isMain,omitempty"`
	// example:
	//
	// 1
	Sort *int32 `json:"sort,omitempty" xml:"sort,omitempty"`
	// example:
	//
	// https://img.alicdn.com/x.jpg
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
	// example:
	//
	// 800
	Width *int32 `json:"width,omitempty" xml:"width,omitempty"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) GetCaption() *string {
	return s.Caption
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) GetHeight() *int32 {
	return s.Height
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) GetIsActive() *bool {
	return s.IsActive
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) GetIsMain() *bool {
	return s.IsMain
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) GetSort() *int32 {
	return s.Sort
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) GetUrl() *string {
	return s.Url
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) GetWidth() *int32 {
	return s.Width
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) SetCaption(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages {
	s.Caption = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) SetHeight(v int32) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages {
	s.Height = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) SetIsActive(v bool) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages {
	s.IsActive = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) SetIsMain(v bool) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages {
	s.IsMain = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) SetSort(v int32) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages {
	s.Sort = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) SetUrl(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages {
	s.Url = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) SetWidth(v int32) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages {
	s.Width = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyImages) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocation struct {
	Address *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress `json:"address,omitempty" xml:"address,omitempty" type:"Struct"`
	// example:
	//
	// CN
	CountryIso  *string                                                                             `json:"countryIso,omitempty" xml:"countryIso,omitempty"`
	GeoLocation *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationGeoLocation `json:"geoLocation,omitempty" xml:"geoLocation,omitempty" type:"Struct"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocation) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocation) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocation) GetAddress() *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress {
	return s.Address
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocation) GetCountryIso() *string {
	return s.CountryIso
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocation) GetGeoLocation() *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationGeoLocation {
	return s.GeoLocation
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocation) SetAddress(v *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocation {
	s.Address = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocation) SetCountryIso(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocation {
	s.CountryIso = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocation) SetGeoLocation(v *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationGeoLocation) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocation {
	s.GeoLocation = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocation) Validate() error {
	if s.Address != nil {
		if err := s.Address.Validate(); err != nil {
			return err
		}
	}
	if s.GeoLocation != nil {
		if err := s.GeoLocation.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress struct {
	// example:
	//
	// Jakarta
	City *string `json:"city,omitempty" xml:"city,omitempty"`
	// example:
	//
	// Indonesia
	Country *string   `json:"country,omitempty" xml:"country,omitempty"`
	Line    []*string `json:"line,omitempty" xml:"line,omitempty" type:"Repeated"`
	// example:
	//
	// 12345
	PostalCode *string `json:"postalCode,omitempty" xml:"postalCode,omitempty"`
	// example:
	//
	// Jakarta
	Province *string `json:"province,omitempty" xml:"province,omitempty"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress) GetCity() *string {
	return s.City
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress) GetCountry() *string {
	return s.Country
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress) GetLine() []*string {
	return s.Line
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress) GetPostalCode() *string {
	return s.PostalCode
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress) GetProvince() *string {
	return s.Province
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress) SetCity(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress {
	s.City = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress) SetCountry(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress {
	s.Country = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress) SetLine(v []*string) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress {
	s.Line = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress) SetPostalCode(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress {
	s.PostalCode = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress) SetProvince(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress {
	s.Province = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationAddress) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationGeoLocation struct {
	// example:
	//
	// -6.2
	Latitude *float64 `json:"latitude,omitempty" xml:"latitude,omitempty"`
	// example:
	//
	// 106.8
	Longitude *float64 `json:"longitude,omitempty" xml:"longitude,omitempty"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationGeoLocation) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationGeoLocation) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationGeoLocation) GetLatitude() *float64 {
	return s.Latitude
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationGeoLocation) GetLongitude() *float64 {
	return s.Longitude
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationGeoLocation) SetLatitude(v float64) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationGeoLocation {
	s.Latitude = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationGeoLocation) SetLongitude(v float64) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationGeoLocation {
	s.Longitude = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyLocationGeoLocation) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyName struct {
	// example:
	//
	// Hilton Old Name
	FormerName *string `json:"formerName,omitempty" xml:"formerName,omitempty"`
	// example:
	//
	// Hilton
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyName) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyName) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyName) GetFormerName() *string {
	return s.FormerName
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyName) GetName() *string {
	return s.Name
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyName) SetFormerName(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyName {
	s.FormerName = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyName) SetName(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyName {
	s.Name = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyName) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyPaymentMethod struct {
	// example:
	//
	// ["PAY_NOW"]
	RateTypes []*string `json:"rateTypes,omitempty" xml:"rateTypes,omitempty" type:"Repeated"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyPaymentMethod) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyPaymentMethod) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyPaymentMethod) GetRateTypes() []*string {
	return s.RateTypes
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyPaymentMethod) SetRateTypes(v []*string) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyPaymentMethod {
	s.RateTypes = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyPaymentMethod) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics struct {
	// example:
	//
	// 2020
	BuiltYear *int32 `json:"builtYear,omitempty" xml:"builtYear,omitempty"`
	// example:
	//
	// 2023
	LastRenovatedYear *int32 `json:"lastRenovatedYear,omitempty" xml:"lastRenovatedYear,omitempty"`
	// example:
	//
	// 10
	NumFloors *int32 `json:"numFloors,omitempty" xml:"numFloors,omitempty"`
	// example:
	//
	// 200
	NumRooms *int32 `json:"numRooms,omitempty" xml:"numRooms,omitempty"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics) GetBuiltYear() *int32 {
	return s.BuiltYear
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics) GetLastRenovatedYear() *int32 {
	return s.LastRenovatedYear
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics) GetNumFloors() *int32 {
	return s.NumFloors
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics) GetNumRooms() *int32 {
	return s.NumRooms
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics) SetBuiltYear(v int32) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics {
	s.BuiltYear = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics) SetLastRenovatedYear(v int32) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics {
	s.LastRenovatedYear = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics) SetNumFloors(v int32) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics {
	s.NumFloors = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics) SetNumRooms(v int32) *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics {
	s.NumRooms = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsPropertyPropertyStatistics) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsRooms struct {
	// example:
	//
	// H001
	ProviderPropertyId *string `json:"providerPropertyId,omitempty" xml:"providerPropertyId,omitempty"`
	// example:
	//
	// R001
	ProviderRoomId  *string                                                               `json:"providerRoomId,omitempty" xml:"providerRoomId,omitempty"`
	RoomDescription *string                                                               `json:"roomDescription,omitempty" xml:"roomDescription,omitempty"`
	RoomFacilities  []*TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilities `json:"roomFacilities,omitempty" xml:"roomFacilities,omitempty" type:"Repeated"`
	RoomImages      []*TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages     `json:"roomImages,omitempty" xml:"roomImages,omitempty" type:"Repeated"`
	RoomLayouts     []*TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayouts    `json:"roomLayouts,omitempty" xml:"roomLayouts,omitempty" type:"Repeated"`
	// example:
	//
	// Deluxe King
	RoomName        *string                                                              `json:"roomName,omitempty" xml:"roomName,omitempty"`
	RoomOccupancies *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomOccupancies `json:"roomOccupancies,omitempty" xml:"roomOccupancies,omitempty" type:"Struct"`
	RoomSize        *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomSize        `json:"roomSize,omitempty" xml:"roomSize,omitempty" type:"Struct"`
	RoomView        *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomView        `json:"roomView,omitempty" xml:"roomView,omitempty" type:"Struct"`
	// example:
	//
	// ACTIVE
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) GetProviderPropertyId() *string {
	return s.ProviderPropertyId
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) GetProviderRoomId() *string {
	return s.ProviderRoomId
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) GetRoomDescription() *string {
	return s.RoomDescription
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) GetRoomFacilities() []*TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilities {
	return s.RoomFacilities
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) GetRoomImages() []*TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages {
	return s.RoomImages
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) GetRoomLayouts() []*TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayouts {
	return s.RoomLayouts
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) GetRoomName() *string {
	return s.RoomName
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) GetRoomOccupancies() *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomOccupancies {
	return s.RoomOccupancies
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) GetRoomSize() *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomSize {
	return s.RoomSize
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) GetRoomView() *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomView {
	return s.RoomView
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) GetStatus() *string {
	return s.Status
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) SetProviderPropertyId(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms {
	s.ProviderPropertyId = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) SetProviderRoomId(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms {
	s.ProviderRoomId = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) SetRoomDescription(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms {
	s.RoomDescription = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) SetRoomFacilities(v []*TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilities) *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms {
	s.RoomFacilities = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) SetRoomImages(v []*TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages) *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms {
	s.RoomImages = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) SetRoomLayouts(v []*TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayouts) *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms {
	s.RoomLayouts = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) SetRoomName(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms {
	s.RoomName = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) SetRoomOccupancies(v *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomOccupancies) *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms {
	s.RoomOccupancies = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) SetRoomSize(v *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomSize) *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms {
	s.RoomSize = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) SetRoomView(v *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomView) *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms {
	s.RoomView = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) SetStatus(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms {
	s.Status = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRooms) Validate() error {
	if s.RoomFacilities != nil {
		for _, item := range s.RoomFacilities {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RoomImages != nil {
		for _, item := range s.RoomImages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RoomLayouts != nil {
		for _, item := range s.RoomLayouts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RoomOccupancies != nil {
		if err := s.RoomOccupancies.Validate(); err != nil {
			return err
		}
	}
	if s.RoomSize != nil {
		if err := s.RoomSize.Validate(); err != nil {
			return err
		}
	}
	if s.RoomView != nil {
		if err := s.RoomView.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilities struct {
	// example:
	//
	// AIR_CONDITIONING
	FacilityType *string                                                                    `json:"facilityType,omitempty" xml:"facilityType,omitempty"`
	FeeInfo      *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilitiesFeeInfo `json:"feeInfo,omitempty" xml:"feeInfo,omitempty" type:"Struct"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilities) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilities) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilities) GetFacilityType() *string {
	return s.FacilityType
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilities) GetFeeInfo() *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilitiesFeeInfo {
	return s.FeeInfo
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilities) SetFacilityType(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilities {
	s.FacilityType = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilities) SetFeeInfo(v *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilitiesFeeInfo) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilities {
	s.FeeInfo = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilities) Validate() error {
	if s.FeeInfo != nil {
		if err := s.FeeInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilitiesFeeInfo struct {
	// example:
	//
	// true
	IsFree *bool `json:"isFree,omitempty" xml:"isFree,omitempty"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilitiesFeeInfo) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilitiesFeeInfo) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilitiesFeeInfo) GetIsFree() *bool {
	return s.IsFree
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilitiesFeeInfo) SetIsFree(v bool) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilitiesFeeInfo {
	s.IsFree = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomFacilitiesFeeInfo) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages struct {
	// example:
	//
	// GUEST_ROOM
	Caption *string `json:"caption,omitempty" xml:"caption,omitempty"`
	// example:
	//
	// true
	IsActive *bool `json:"isActive,omitempty" xml:"isActive,omitempty"`
	// example:
	//
	// true
	IsMain *bool `json:"isMain,omitempty" xml:"isMain,omitempty"`
	// example:
	//
	// 1
	Sort *int32 `json:"sort,omitempty" xml:"sort,omitempty"`
	// example:
	//
	// https://img.alicdn.com/r.jpg
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages) GetCaption() *string {
	return s.Caption
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages) GetIsActive() *bool {
	return s.IsActive
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages) GetIsMain() *bool {
	return s.IsMain
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages) GetSort() *int32 {
	return s.Sort
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages) GetUrl() *string {
	return s.Url
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages) SetCaption(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages {
	s.Caption = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages) SetIsActive(v bool) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages {
	s.IsActive = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages) SetIsMain(v bool) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages {
	s.IsMain = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages) SetSort(v int32) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages {
	s.Sort = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages) SetUrl(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages {
	s.Url = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomImages) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayouts struct {
	Arrangements []*TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangements `json:"arrangements,omitempty" xml:"arrangements,omitempty" type:"Repeated"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayouts) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayouts) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayouts) GetArrangements() []*TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangements {
	return s.Arrangements
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayouts) SetArrangements(v []*TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangements) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayouts {
	s.Arrangements = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayouts) Validate() error {
	if s.Arrangements != nil {
		for _, item := range s.Arrangements {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangements struct {
	Beds []*TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangementsBeds `json:"beds,omitempty" xml:"beds,omitempty" type:"Repeated"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangements) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangements) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangements) GetBeds() []*TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangementsBeds {
	return s.Beds
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangements) SetBeds(v []*TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangementsBeds) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangements {
	s.Beds = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangements) Validate() error {
	if s.Beds != nil {
		for _, item := range s.Beds {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangementsBeds struct {
	// example:
	//
	// KING
	BedType *string `json:"bedType,omitempty" xml:"bedType,omitempty"`
	// example:
	//
	// 1
	NumBeds *int32 `json:"numBeds,omitempty" xml:"numBeds,omitempty"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangementsBeds) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangementsBeds) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangementsBeds) GetBedType() *string {
	return s.BedType
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangementsBeds) GetNumBeds() *int32 {
	return s.NumBeds
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangementsBeds) SetBedType(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangementsBeds {
	s.BedType = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangementsBeds) SetNumBeds(v int32) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangementsBeds {
	s.NumBeds = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomLayoutsArrangementsBeds) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomOccupancies struct {
	// example:
	//
	// 2
	MaxAdultOccupancy *int32 `json:"maxAdultOccupancy,omitempty" xml:"maxAdultOccupancy,omitempty"`
	// example:
	//
	// 1
	MaxChildOccupancy *int32 `json:"maxChildOccupancy,omitempty" xml:"maxChildOccupancy,omitempty"`
	// example:
	//
	// 3
	MaxOccupancy *int32 `json:"maxOccupancy,omitempty" xml:"maxOccupancy,omitempty"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomOccupancies) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomOccupancies) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomOccupancies) GetMaxAdultOccupancy() *int32 {
	return s.MaxAdultOccupancy
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomOccupancies) GetMaxChildOccupancy() *int32 {
	return s.MaxChildOccupancy
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomOccupancies) GetMaxOccupancy() *int32 {
	return s.MaxOccupancy
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomOccupancies) SetMaxAdultOccupancy(v int32) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomOccupancies {
	s.MaxAdultOccupancy = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomOccupancies) SetMaxChildOccupancy(v int32) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomOccupancies {
	s.MaxChildOccupancy = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomOccupancies) SetMaxOccupancy(v int32) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomOccupancies {
	s.MaxOccupancy = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomOccupancies) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomSize struct {
	// example:
	//
	// 22
	Size *float64 `json:"size,omitempty" xml:"size,omitempty"`
	// example:
	//
	// SQUARE_METER
	UnitOfMeasurement *string `json:"unitOfMeasurement,omitempty" xml:"unitOfMeasurement,omitempty"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomSize) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomSize) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomSize) GetSize() *float64 {
	return s.Size
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomSize) GetUnitOfMeasurement() *string {
	return s.UnitOfMeasurement
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomSize) SetSize(v float64) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomSize {
	s.Size = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomSize) SetUnitOfMeasurement(v string) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomSize {
	s.UnitOfMeasurement = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomSize) Validate() error {
	return dara.Validate(s)
}

type TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomView struct {
	// example:
	//
	// true
	HasWindow *bool     `json:"hasWindow,omitempty" xml:"hasWindow,omitempty"`
	RoomViews []*string `json:"roomViews,omitempty" xml:"roomViews,omitempty" type:"Repeated"`
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomView) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomView) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomView) GetHasWindow() *bool {
	return s.HasWindow
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomView) GetRoomViews() []*string {
	return s.RoomViews
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomView) SetHasWindow(v bool) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomView {
	s.HasWindow = &v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomView) SetRoomViews(v []*string) *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomView {
	s.RoomViews = v
	return s
}

func (s *TravelokaHotelOperationV2ResponseBodyDataHotelsRoomsRoomView) Validate() error {
	return dara.Validate(s)
}
