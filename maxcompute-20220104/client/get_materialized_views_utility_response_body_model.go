// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMaterializedViewsUtilityResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetMaterializedViewsUtilityResponseBodyData) *GetMaterializedViewsUtilityResponseBody
	GetData() *GetMaterializedViewsUtilityResponseBodyData
	SetErrorCode(v string) *GetMaterializedViewsUtilityResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetMaterializedViewsUtilityResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetMaterializedViewsUtilityResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetMaterializedViewsUtilityResponseBody
	GetRequestId() *string
}

type GetMaterializedViewsUtilityResponseBody struct {
	// The summary results of materialized view benefits.
	Data *GetMaterializedViewsUtilityResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique identifier of the API request. Provide this identifier when you troubleshoot API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetMaterializedViewsUtilityResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMaterializedViewsUtilityResponseBody) GoString() string {
	return s.String()
}

func (s *GetMaterializedViewsUtilityResponseBody) GetData() *GetMaterializedViewsUtilityResponseBodyData {
	return s.Data
}

func (s *GetMaterializedViewsUtilityResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetMaterializedViewsUtilityResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetMaterializedViewsUtilityResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetMaterializedViewsUtilityResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMaterializedViewsUtilityResponseBody) SetData(v *GetMaterializedViewsUtilityResponseBodyData) *GetMaterializedViewsUtilityResponseBody {
	s.Data = v
	return s
}

func (s *GetMaterializedViewsUtilityResponseBody) SetErrorCode(v string) *GetMaterializedViewsUtilityResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetMaterializedViewsUtilityResponseBody) SetErrorMsg(v string) *GetMaterializedViewsUtilityResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetMaterializedViewsUtilityResponseBody) SetHttpCode(v int32) *GetMaterializedViewsUtilityResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetMaterializedViewsUtilityResponseBody) SetRequestId(v string) *GetMaterializedViewsUtilityResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMaterializedViewsUtilityResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMaterializedViewsUtilityResponseBodyData struct {
	// The benefit statistics date in the yyyyMMdd format.
	//
	// example:
	//
	// 20261124
	Ds *string `json:"ds,omitempty" xml:"ds,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- A single project name is not populated during summarization.
	//
	// example:
	//
	// null
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The saved computing volume. The unit is specified by savedCalculationUnit.
	//
	// example:
	//
	// 5
	SavedCalculation *float64 `json:"savedCalculation,omitempty" xml:"savedCalculation,omitempty"`
	// The estimated computing costs based on the saved computing volume. The currency is specified by savedCalculationPriceUnit.
	//
	// example:
	//
	// 1.5
	SavedCalculationPrice *float64 `json:"savedCalculationPrice,omitempty" xml:"savedCalculationPrice,omitempty"`
	// The currency of the estimated computing cost savings. Valid values: RMB (Chinese yuan) and DOLLAR (US dollar).
	//
	// example:
	//
	// RMB
	SavedCalculationPriceUnit *string `json:"savedCalculationPriceUnit,omitempty" xml:"savedCalculationPriceUnit,omitempty"`
	// The computing volume unit. Valid values: B, KB, MB, GB, TB, and PB.
	//
	// example:
	//
	// GB
	SavedCalculationUnit *string `json:"savedCalculationUnit,omitempty" xml:"savedCalculationUnit,omitempty"`
	// The saved compute resource usage in CU hours.
	//
	// example:
	//
	// 14.5
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- The backend does not populate this field. For the estimated computing cost savings, see savedCalculationPrice.
	//
	// example:
	//
	// 0
	SavedPrice *float64 `json:"savedPrice,omitempty" xml:"savedPrice,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- The backend does not populate this field. For the currency, see savedCalculationPriceUnit.
	//
	// example:
	//
	// null
	SavedPriceUnit *string `json:"savedPriceUnit,omitempty" xml:"savedPriceUnit,omitempty"`
	// The saved computing duration for jobs. The unit is specified by savedTimeUnit.
	//
	// example:
	//
	// 35
	SavedTime *float64 `json:"savedTime,omitempty" xml:"savedTime,omitempty"`
	// The duration unit. Valid values: s (seconds), m (minutes), h (hours), and d (days).
	//
	// example:
	//
	// m
	SavedTimeUnit *string `json:"savedTimeUnit,omitempty" xml:"savedTimeUnit,omitempty"`
	// The number of times the materialized view is used by jobs.
	//
	// example:
	//
	// 36
	UsageNum *int64 `json:"usageNum,omitempty" xml:"usageNum,omitempty"`
}

func (s GetMaterializedViewsUtilityResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetMaterializedViewsUtilityResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetMaterializedViewsUtilityResponseBodyData) GetDs() *string {
	return s.Ds
}

func (s *GetMaterializedViewsUtilityResponseBodyData) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetMaterializedViewsUtilityResponseBodyData) GetSavedCalculation() *float64 {
	return s.SavedCalculation
}

func (s *GetMaterializedViewsUtilityResponseBodyData) GetSavedCalculationPrice() *float64 {
	return s.SavedCalculationPrice
}

func (s *GetMaterializedViewsUtilityResponseBodyData) GetSavedCalculationPriceUnit() *string {
	return s.SavedCalculationPriceUnit
}

func (s *GetMaterializedViewsUtilityResponseBodyData) GetSavedCalculationUnit() *string {
	return s.SavedCalculationUnit
}

func (s *GetMaterializedViewsUtilityResponseBodyData) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *GetMaterializedViewsUtilityResponseBodyData) GetSavedPrice() *float64 {
	return s.SavedPrice
}

func (s *GetMaterializedViewsUtilityResponseBodyData) GetSavedPriceUnit() *string {
	return s.SavedPriceUnit
}

func (s *GetMaterializedViewsUtilityResponseBodyData) GetSavedTime() *float64 {
	return s.SavedTime
}

func (s *GetMaterializedViewsUtilityResponseBodyData) GetSavedTimeUnit() *string {
	return s.SavedTimeUnit
}

func (s *GetMaterializedViewsUtilityResponseBodyData) GetUsageNum() *int64 {
	return s.UsageNum
}

func (s *GetMaterializedViewsUtilityResponseBodyData) SetDs(v string) *GetMaterializedViewsUtilityResponseBodyData {
	s.Ds = &v
	return s
}

func (s *GetMaterializedViewsUtilityResponseBodyData) SetProjectName(v string) *GetMaterializedViewsUtilityResponseBodyData {
	s.ProjectName = &v
	return s
}

func (s *GetMaterializedViewsUtilityResponseBodyData) SetSavedCalculation(v float64) *GetMaterializedViewsUtilityResponseBodyData {
	s.SavedCalculation = &v
	return s
}

func (s *GetMaterializedViewsUtilityResponseBodyData) SetSavedCalculationPrice(v float64) *GetMaterializedViewsUtilityResponseBodyData {
	s.SavedCalculationPrice = &v
	return s
}

func (s *GetMaterializedViewsUtilityResponseBodyData) SetSavedCalculationPriceUnit(v string) *GetMaterializedViewsUtilityResponseBodyData {
	s.SavedCalculationPriceUnit = &v
	return s
}

func (s *GetMaterializedViewsUtilityResponseBodyData) SetSavedCalculationUnit(v string) *GetMaterializedViewsUtilityResponseBodyData {
	s.SavedCalculationUnit = &v
	return s
}

func (s *GetMaterializedViewsUtilityResponseBodyData) SetSavedCu(v float64) *GetMaterializedViewsUtilityResponseBodyData {
	s.SavedCu = &v
	return s
}

func (s *GetMaterializedViewsUtilityResponseBodyData) SetSavedPrice(v float64) *GetMaterializedViewsUtilityResponseBodyData {
	s.SavedPrice = &v
	return s
}

func (s *GetMaterializedViewsUtilityResponseBodyData) SetSavedPriceUnit(v string) *GetMaterializedViewsUtilityResponseBodyData {
	s.SavedPriceUnit = &v
	return s
}

func (s *GetMaterializedViewsUtilityResponseBodyData) SetSavedTime(v float64) *GetMaterializedViewsUtilityResponseBodyData {
	s.SavedTime = &v
	return s
}

func (s *GetMaterializedViewsUtilityResponseBodyData) SetSavedTimeUnit(v string) *GetMaterializedViewsUtilityResponseBodyData {
	s.SavedTimeUnit = &v
	return s
}

func (s *GetMaterializedViewsUtilityResponseBodyData) SetUsageNum(v int64) *GetMaterializedViewsUtilityResponseBodyData {
	s.UsageNum = &v
	return s
}

func (s *GetMaterializedViewsUtilityResponseBodyData) Validate() error {
	return dara.Validate(s)
}
