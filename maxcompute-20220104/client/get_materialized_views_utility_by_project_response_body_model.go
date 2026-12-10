// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMaterializedViewsUtilityByProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetMaterializedViewsUtilityByProjectResponseBodyData) *GetMaterializedViewsUtilityByProjectResponseBody
	GetData() *GetMaterializedViewsUtilityByProjectResponseBodyData
	SetErrorCode(v string) *GetMaterializedViewsUtilityByProjectResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetMaterializedViewsUtilityByProjectResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetMaterializedViewsUtilityByProjectResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetMaterializedViewsUtilityByProjectResponseBody
	GetRequestId() *string
}

type GetMaterializedViewsUtilityByProjectResponseBody struct {
	// The summary of the actual usage benefits of materialized views.
	Data *GetMaterializedViewsUtilityByProjectResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique identifier of the API request. You can provide this identifier to troubleshoot API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetMaterializedViewsUtilityByProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMaterializedViewsUtilityByProjectResponseBody) GoString() string {
	return s.String()
}

func (s *GetMaterializedViewsUtilityByProjectResponseBody) GetData() *GetMaterializedViewsUtilityByProjectResponseBodyData {
	return s.Data
}

func (s *GetMaterializedViewsUtilityByProjectResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetMaterializedViewsUtilityByProjectResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetMaterializedViewsUtilityByProjectResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetMaterializedViewsUtilityByProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMaterializedViewsUtilityByProjectResponseBody) SetData(v *GetMaterializedViewsUtilityByProjectResponseBodyData) *GetMaterializedViewsUtilityByProjectResponseBody {
	s.Data = v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponseBody) SetErrorCode(v string) *GetMaterializedViewsUtilityByProjectResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponseBody) SetErrorMsg(v string) *GetMaterializedViewsUtilityByProjectResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponseBody) SetHttpCode(v int32) *GetMaterializedViewsUtilityByProjectResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponseBody) SetRequestId(v string) *GetMaterializedViewsUtilityByProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMaterializedViewsUtilityByProjectResponseBodyData struct {
	// The date when the benefits are calculated, in the yyyyMMdd format.
	//
	// example:
	//
	// 20261120
	Ds *string `json:"ds,omitempty" xml:"ds,omitempty"`
	// The name of the MaxCompute project.
	//
	// example:
	//
	// example_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The saved computing volume. For the unit, see savedCalculationUnit.
	//
	// example:
	//
	// 5
	SavedCalculation *float64 `json:"savedCalculation,omitempty" xml:"savedCalculation,omitempty"`
	// The estimated computing cost based on the saved computing volume. For the currency, see savedCalculationPriceUnit.
	//
	// example:
	//
	// 1.5
	SavedCalculationPrice *float64 `json:"savedCalculationPrice,omitempty" xml:"savedCalculationPrice,omitempty"`
	// The currency of the saved computing cost. The server returns RMB or DOLLAR.
	//
	// example:
	//
	// RMB
	SavedCalculationPriceUnit *string `json:"savedCalculationPriceUnit,omitempty" xml:"savedCalculationPriceUnit,omitempty"`
	// The unit of the saved computing volume.
	//
	// example:
	//
	// GB
	SavedCalculationUnit *string `json:"savedCalculationUnit,omitempty" xml:"savedCalculationUnit,omitempty"`
	// The saved compute resource usage, in CU hours.
	//
	// example:
	//
	// 14.5
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// 0
	SavedPrice *float64 `json:"savedPrice,omitempty" xml:"savedPrice,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	SavedPriceUnit *string `json:"savedPriceUnit,omitempty" xml:"savedPriceUnit,omitempty"`
	// The saved computing duration of jobs. For the unit, see savedTimeUnit.
	//
	// example:
	//
	// 80
	SavedTime *float64 `json:"savedTime,omitempty" xml:"savedTime,omitempty"`
	// The unit of the saved computing duration. Valid values: s (seconds), m (minutes), h (hours), and d (days).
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

func (s GetMaterializedViewsUtilityByProjectResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetMaterializedViewsUtilityByProjectResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) GetDs() *string {
	return s.Ds
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) GetSavedCalculation() *float64 {
	return s.SavedCalculation
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) GetSavedCalculationPrice() *float64 {
	return s.SavedCalculationPrice
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) GetSavedCalculationPriceUnit() *string {
	return s.SavedCalculationPriceUnit
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) GetSavedCalculationUnit() *string {
	return s.SavedCalculationUnit
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) GetSavedPrice() *float64 {
	return s.SavedPrice
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) GetSavedPriceUnit() *string {
	return s.SavedPriceUnit
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) GetSavedTime() *float64 {
	return s.SavedTime
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) GetSavedTimeUnit() *string {
	return s.SavedTimeUnit
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) GetUsageNum() *int64 {
	return s.UsageNum
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) SetDs(v string) *GetMaterializedViewsUtilityByProjectResponseBodyData {
	s.Ds = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) SetProjectName(v string) *GetMaterializedViewsUtilityByProjectResponseBodyData {
	s.ProjectName = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) SetSavedCalculation(v float64) *GetMaterializedViewsUtilityByProjectResponseBodyData {
	s.SavedCalculation = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) SetSavedCalculationPrice(v float64) *GetMaterializedViewsUtilityByProjectResponseBodyData {
	s.SavedCalculationPrice = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) SetSavedCalculationPriceUnit(v string) *GetMaterializedViewsUtilityByProjectResponseBodyData {
	s.SavedCalculationPriceUnit = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) SetSavedCalculationUnit(v string) *GetMaterializedViewsUtilityByProjectResponseBodyData {
	s.SavedCalculationUnit = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) SetSavedCu(v float64) *GetMaterializedViewsUtilityByProjectResponseBodyData {
	s.SavedCu = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) SetSavedPrice(v float64) *GetMaterializedViewsUtilityByProjectResponseBodyData {
	s.SavedPrice = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) SetSavedPriceUnit(v string) *GetMaterializedViewsUtilityByProjectResponseBodyData {
	s.SavedPriceUnit = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) SetSavedTime(v float64) *GetMaterializedViewsUtilityByProjectResponseBodyData {
	s.SavedTime = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) SetSavedTimeUnit(v string) *GetMaterializedViewsUtilityByProjectResponseBodyData {
	s.SavedTimeUnit = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) SetUsageNum(v int64) *GetMaterializedViewsUtilityByProjectResponseBodyData {
	s.UsageNum = &v
	return s
}

func (s *GetMaterializedViewsUtilityByProjectResponseBodyData) Validate() error {
	return dara.Validate(s)
}
