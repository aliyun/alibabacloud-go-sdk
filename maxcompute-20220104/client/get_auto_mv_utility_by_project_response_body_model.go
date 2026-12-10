// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoMvUtilityByProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetAutoMvUtilityByProjectResponseBodyData) *GetAutoMvUtilityByProjectResponseBody
	GetData() *GetAutoMvUtilityByProjectResponseBodyData
	SetErrorCode(v string) *GetAutoMvUtilityByProjectResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetAutoMvUtilityByProjectResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetAutoMvUtilityByProjectResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetAutoMvUtilityByProjectResponseBody
	GetRequestId() *string
}

type GetAutoMvUtilityByProjectResponseBody struct {
	// The benefit summary of automatic materialized views within the specified range.
	Data *GetAutoMvUtilityByProjectResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned when the request fails.
	//
	// example:
	//
	// InvalidArgument
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code of the request.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the API request. Provide this identifier when troubleshooting call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetAutoMvUtilityByProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvUtilityByProjectResponseBody) GoString() string {
	return s.String()
}

func (s *GetAutoMvUtilityByProjectResponseBody) GetData() *GetAutoMvUtilityByProjectResponseBodyData {
	return s.Data
}

func (s *GetAutoMvUtilityByProjectResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetAutoMvUtilityByProjectResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetAutoMvUtilityByProjectResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetAutoMvUtilityByProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAutoMvUtilityByProjectResponseBody) SetData(v *GetAutoMvUtilityByProjectResponseBodyData) *GetAutoMvUtilityByProjectResponseBody {
	s.Data = v
	return s
}

func (s *GetAutoMvUtilityByProjectResponseBody) SetErrorCode(v string) *GetAutoMvUtilityByProjectResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetAutoMvUtilityByProjectResponseBody) SetErrorMsg(v string) *GetAutoMvUtilityByProjectResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetAutoMvUtilityByProjectResponseBody) SetHttpCode(v int32) *GetAutoMvUtilityByProjectResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetAutoMvUtilityByProjectResponseBody) SetRequestId(v string) *GetAutoMvUtilityByProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAutoMvUtilityByProjectResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAutoMvUtilityByProjectResponseBodyData struct {
	// The number of times automatic materialized views are used to accelerate jobs.
	//
	// example:
	//
	// 12
	Count *int64 `json:"count,omitempty" xml:"count,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This field is not populated for range summaries.
	//
	// example:
	//
	// null
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// The amount of compute data saved. The unit is specified by savedCalculationUnit.
	//
	// example:
	//
	// 180
	SavedCalculation *float64 `json:"savedCalculation,omitempty" xml:"savedCalculation,omitempty"`
	// The compute costs saved. The currency is specified by savedCalculationPriceUnit.
	//
	// example:
	//
	// 120
	SavedCalculationPrice *float64 `json:"savedCalculationPrice,omitempty" xml:"savedCalculationPrice,omitempty"`
	// The currency of the saved compute costs.
	//
	// example:
	//
	// RMB
	SavedCalculationPriceUnit *string `json:"savedCalculationPriceUnit,omitempty" xml:"savedCalculationPriceUnit,omitempty"`
	// The unit of the saved compute data.
	//
	// example:
	//
	// GB
	SavedCalculationUnit *string `json:"savedCalculationUnit,omitempty" xml:"savedCalculationUnit,omitempty"`
	// The amount of compute resources saved by automatic materialized views, in CU hours.
	//
	// example:
	//
	// 23.5
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// The job compute time saved, in seconds.
	//
	// example:
	//
	// 4800
	SavedTime *float64 `json:"savedTime,omitempty" xml:"savedTime,omitempty"`
	// The average storage occupied during the statistical period. The unit is specified by usedStorageUnit.
	//
	// example:
	//
	// 50
	UsedStorage *float64 `json:"usedStorage,omitempty" xml:"usedStorage,omitempty"`
	// The unit of the average storage usage.
	//
	// example:
	//
	// GB
	UsedStorageUnit *string `json:"usedStorageUnit,omitempty" xml:"usedStorageUnit,omitempty"`
}

func (s GetAutoMvUtilityByProjectResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvUtilityByProjectResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) GetCount() *int64 {
	return s.Count
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) GetDate() *string {
	return s.Date
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) GetSavedCalculation() *float64 {
	return s.SavedCalculation
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) GetSavedCalculationPrice() *float64 {
	return s.SavedCalculationPrice
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) GetSavedCalculationPriceUnit() *string {
	return s.SavedCalculationPriceUnit
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) GetSavedCalculationUnit() *string {
	return s.SavedCalculationUnit
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) GetSavedTime() *float64 {
	return s.SavedTime
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) GetUsedStorage() *float64 {
	return s.UsedStorage
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) GetUsedStorageUnit() *string {
	return s.UsedStorageUnit
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) SetCount(v int64) *GetAutoMvUtilityByProjectResponseBodyData {
	s.Count = &v
	return s
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) SetDate(v string) *GetAutoMvUtilityByProjectResponseBodyData {
	s.Date = &v
	return s
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) SetSavedCalculation(v float64) *GetAutoMvUtilityByProjectResponseBodyData {
	s.SavedCalculation = &v
	return s
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) SetSavedCalculationPrice(v float64) *GetAutoMvUtilityByProjectResponseBodyData {
	s.SavedCalculationPrice = &v
	return s
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) SetSavedCalculationPriceUnit(v string) *GetAutoMvUtilityByProjectResponseBodyData {
	s.SavedCalculationPriceUnit = &v
	return s
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) SetSavedCalculationUnit(v string) *GetAutoMvUtilityByProjectResponseBodyData {
	s.SavedCalculationUnit = &v
	return s
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) SetSavedCu(v float64) *GetAutoMvUtilityByProjectResponseBodyData {
	s.SavedCu = &v
	return s
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) SetSavedTime(v float64) *GetAutoMvUtilityByProjectResponseBodyData {
	s.SavedTime = &v
	return s
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) SetUsedStorage(v float64) *GetAutoMvUtilityByProjectResponseBodyData {
	s.UsedStorage = &v
	return s
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) SetUsedStorageUnit(v string) *GetAutoMvUtilityByProjectResponseBodyData {
	s.UsedStorageUnit = &v
	return s
}

func (s *GetAutoMvUtilityByProjectResponseBodyData) Validate() error {
	return dara.Validate(s)
}
