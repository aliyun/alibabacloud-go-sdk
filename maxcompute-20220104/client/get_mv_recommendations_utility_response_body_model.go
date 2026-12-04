// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMvRecommendationsUtilityResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetMvRecommendationsUtilityResponseBodyData) *GetMvRecommendationsUtilityResponseBody
	GetData() *GetMvRecommendationsUtilityResponseBodyData
	SetErrorCode(v string) *GetMvRecommendationsUtilityResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetMvRecommendationsUtilityResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetMvRecommendationsUtilityResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetMvRecommendationsUtilityResponseBody
	GetRequestId() *string
}

type GetMvRecommendationsUtilityResponseBody struct {
	// The statistics on jobs and compute volume for materialized view recommendations.
	Data *GetMvRecommendationsUtilityResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique identifier of the API request. Provide this identifier when troubleshooting API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetMvRecommendationsUtilityResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMvRecommendationsUtilityResponseBody) GoString() string {
	return s.String()
}

func (s *GetMvRecommendationsUtilityResponseBody) GetData() *GetMvRecommendationsUtilityResponseBodyData {
	return s.Data
}

func (s *GetMvRecommendationsUtilityResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetMvRecommendationsUtilityResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetMvRecommendationsUtilityResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetMvRecommendationsUtilityResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMvRecommendationsUtilityResponseBody) SetData(v *GetMvRecommendationsUtilityResponseBodyData) *GetMvRecommendationsUtilityResponseBody {
	s.Data = v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBody) SetErrorCode(v string) *GetMvRecommendationsUtilityResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBody) SetErrorMsg(v string) *GetMvRecommendationsUtilityResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBody) SetHttpCode(v int32) *GetMvRecommendationsUtilityResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBody) SetRequestId(v string) *GetMvRecommendationsUtilityResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMvRecommendationsUtilityResponseBodyData struct {
	// The proportion of the compute volume of jobs that may benefit. Valid values: 0 to 1.
	//
	// example:
	//
	// 0.25
	CalculationRate *float64 `json:"calculationRate,omitempty" xml:"calculationRate,omitempty"`
	// The proportion of CU hours consumed by jobs that may benefit. Valid values: 0 to 1.
	//
	// example:
	//
	// 0.25
	CostCuRate *float64 `json:"costCuRate,omitempty" xml:"costCuRate,omitempty"`
	// The estimated compute volume required to create all recommended materialized views. For the unit, see cseTotalCalculationUnit.
	//
	// example:
	//
	// 5
	CseTotalCalculation *float64 `json:"cseTotalCalculation,omitempty" xml:"cseTotalCalculation,omitempty"`
	// The conversion unit for the estimated compute volume required to create all recommended views.
	//
	// example:
	//
	// GB
	CseTotalCalculationUnit *string `json:"cseTotalCalculationUnit,omitempty" xml:"cseTotalCalculationUnit,omitempty"`
	// The date of the recommendation statistics, in the yyyyMMdd format.
	//
	// example:
	//
	// 20261120
	Ds *string `json:"ds,omitempty" xml:"ds,omitempty"`
	// The compute volume of jobs that may benefit. For the unit, see effectedCalculationUnit.
	//
	// example:
	//
	// 50
	EffectedCalculation *float64 `json:"effectedCalculation,omitempty" xml:"effectedCalculation,omitempty"`
	// The conversion unit for the compute volume of jobs that may benefit.
	//
	// example:
	//
	// GB
	EffectedCalculationUnit *string `json:"effectedCalculationUnit,omitempty" xml:"effectedCalculationUnit,omitempty"`
	// The compute resource usage consumed by jobs that may benefit, in CU hours.
	//
	// example:
	//
	// 125
	EffectedCostCu *float64 `json:"effectedCostCu,omitempty" xml:"effectedCostCu,omitempty"`
	// The number of job instances that may benefit from materialized view recommendations.
	//
	// example:
	//
	// 25
	EffectedInstanceCount *int64 `json:"effectedInstanceCount,omitempty" xml:"effectedInstanceCount,omitempty"`
	// **[Deprecated]*	- Do not rely on this field. This field is not populated for tenant-level aggregation.
	//
	// example:
	//
	// null
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The compute volume of jobs within the statistical scope. For the unit, see totalCalculationUnit.
	//
	// example:
	//
	// 200
	TotalCalculation *float64 `json:"totalCalculation,omitempty" xml:"totalCalculation,omitempty"`
	// The conversion unit for the total compute volume.
	//
	// example:
	//
	// GB
	TotalCalculationUnit *string `json:"totalCalculationUnit,omitempty" xml:"totalCalculationUnit,omitempty"`
	// The compute resource usage consumed by jobs, in CU hours.
	//
	// example:
	//
	// 500
	TotalCostCu *float64 `json:"totalCostCu,omitempty" xml:"totalCostCu,omitempty"`
	// The number of job instances within the statistical scope.
	//
	// example:
	//
	// 100
	TotalInstanceCount *int64 `json:"totalInstanceCount,omitempty" xml:"totalInstanceCount,omitempty"`
}

func (s GetMvRecommendationsUtilityResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetMvRecommendationsUtilityResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetMvRecommendationsUtilityResponseBodyData) GetCalculationRate() *float64 {
	return s.CalculationRate
}

func (s *GetMvRecommendationsUtilityResponseBodyData) GetCostCuRate() *float64 {
	return s.CostCuRate
}

func (s *GetMvRecommendationsUtilityResponseBodyData) GetCseTotalCalculation() *float64 {
	return s.CseTotalCalculation
}

func (s *GetMvRecommendationsUtilityResponseBodyData) GetCseTotalCalculationUnit() *string {
	return s.CseTotalCalculationUnit
}

func (s *GetMvRecommendationsUtilityResponseBodyData) GetDs() *string {
	return s.Ds
}

func (s *GetMvRecommendationsUtilityResponseBodyData) GetEffectedCalculation() *float64 {
	return s.EffectedCalculation
}

func (s *GetMvRecommendationsUtilityResponseBodyData) GetEffectedCalculationUnit() *string {
	return s.EffectedCalculationUnit
}

func (s *GetMvRecommendationsUtilityResponseBodyData) GetEffectedCostCu() *float64 {
	return s.EffectedCostCu
}

func (s *GetMvRecommendationsUtilityResponseBodyData) GetEffectedInstanceCount() *int64 {
	return s.EffectedInstanceCount
}

func (s *GetMvRecommendationsUtilityResponseBodyData) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetMvRecommendationsUtilityResponseBodyData) GetTotalCalculation() *float64 {
	return s.TotalCalculation
}

func (s *GetMvRecommendationsUtilityResponseBodyData) GetTotalCalculationUnit() *string {
	return s.TotalCalculationUnit
}

func (s *GetMvRecommendationsUtilityResponseBodyData) GetTotalCostCu() *float64 {
	return s.TotalCostCu
}

func (s *GetMvRecommendationsUtilityResponseBodyData) GetTotalInstanceCount() *int64 {
	return s.TotalInstanceCount
}

func (s *GetMvRecommendationsUtilityResponseBodyData) SetCalculationRate(v float64) *GetMvRecommendationsUtilityResponseBodyData {
	s.CalculationRate = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBodyData) SetCostCuRate(v float64) *GetMvRecommendationsUtilityResponseBodyData {
	s.CostCuRate = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBodyData) SetCseTotalCalculation(v float64) *GetMvRecommendationsUtilityResponseBodyData {
	s.CseTotalCalculation = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBodyData) SetCseTotalCalculationUnit(v string) *GetMvRecommendationsUtilityResponseBodyData {
	s.CseTotalCalculationUnit = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBodyData) SetDs(v string) *GetMvRecommendationsUtilityResponseBodyData {
	s.Ds = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBodyData) SetEffectedCalculation(v float64) *GetMvRecommendationsUtilityResponseBodyData {
	s.EffectedCalculation = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBodyData) SetEffectedCalculationUnit(v string) *GetMvRecommendationsUtilityResponseBodyData {
	s.EffectedCalculationUnit = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBodyData) SetEffectedCostCu(v float64) *GetMvRecommendationsUtilityResponseBodyData {
	s.EffectedCostCu = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBodyData) SetEffectedInstanceCount(v int64) *GetMvRecommendationsUtilityResponseBodyData {
	s.EffectedInstanceCount = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBodyData) SetProjectName(v string) *GetMvRecommendationsUtilityResponseBodyData {
	s.ProjectName = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBodyData) SetTotalCalculation(v float64) *GetMvRecommendationsUtilityResponseBodyData {
	s.TotalCalculation = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBodyData) SetTotalCalculationUnit(v string) *GetMvRecommendationsUtilityResponseBodyData {
	s.TotalCalculationUnit = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBodyData) SetTotalCostCu(v float64) *GetMvRecommendationsUtilityResponseBodyData {
	s.TotalCostCu = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBodyData) SetTotalInstanceCount(v int64) *GetMvRecommendationsUtilityResponseBodyData {
	s.TotalInstanceCount = &v
	return s
}

func (s *GetMvRecommendationsUtilityResponseBodyData) Validate() error {
	return dara.Validate(s)
}
