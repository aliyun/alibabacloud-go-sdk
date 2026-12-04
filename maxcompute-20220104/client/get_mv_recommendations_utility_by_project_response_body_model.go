// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMvRecommendationsUtilityByProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetMvRecommendationsUtilityByProjectResponseBodyData) *GetMvRecommendationsUtilityByProjectResponseBody
	GetData() *GetMvRecommendationsUtilityByProjectResponseBodyData
	SetErrorCode(v string) *GetMvRecommendationsUtilityByProjectResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetMvRecommendationsUtilityByProjectResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetMvRecommendationsUtilityByProjectResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetMvRecommendationsUtilityByProjectResponseBody
	GetRequestId() *string
}

type GetMvRecommendationsUtilityByProjectResponseBody struct {
	// The job and compute volume statistics for materialized view recommendations.
	Data *GetMvRecommendationsUtilityByProjectResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s GetMvRecommendationsUtilityByProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMvRecommendationsUtilityByProjectResponseBody) GoString() string {
	return s.String()
}

func (s *GetMvRecommendationsUtilityByProjectResponseBody) GetData() *GetMvRecommendationsUtilityByProjectResponseBodyData {
	return s.Data
}

func (s *GetMvRecommendationsUtilityByProjectResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetMvRecommendationsUtilityByProjectResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetMvRecommendationsUtilityByProjectResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetMvRecommendationsUtilityByProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMvRecommendationsUtilityByProjectResponseBody) SetData(v *GetMvRecommendationsUtilityByProjectResponseBodyData) *GetMvRecommendationsUtilityByProjectResponseBody {
	s.Data = v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBody) SetErrorCode(v string) *GetMvRecommendationsUtilityByProjectResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBody) SetErrorMsg(v string) *GetMvRecommendationsUtilityByProjectResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBody) SetHttpCode(v int32) *GetMvRecommendationsUtilityByProjectResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBody) SetRequestId(v string) *GetMvRecommendationsUtilityByProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMvRecommendationsUtilityByProjectResponseBodyData struct {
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
	// The unit of the estimated compute volume for creating all recommended views.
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
	// The unit of the compute volume for jobs that may benefit.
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
	// The name of the MaxCompute project.
	//
	// example:
	//
	// example_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The compute volume of jobs within the statistics scope. For the unit, see totalCalculationUnit.
	//
	// example:
	//
	// 200
	TotalCalculation *float64 `json:"totalCalculation,omitempty" xml:"totalCalculation,omitempty"`
	// The unit of the total compute volume.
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
	// The number of job instances within the statistics scope.
	//
	// example:
	//
	// 100
	TotalInstanceCount *int64 `json:"totalInstanceCount,omitempty" xml:"totalInstanceCount,omitempty"`
}

func (s GetMvRecommendationsUtilityByProjectResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetMvRecommendationsUtilityByProjectResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) GetCalculationRate() *float64 {
	return s.CalculationRate
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) GetCostCuRate() *float64 {
	return s.CostCuRate
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) GetCseTotalCalculation() *float64 {
	return s.CseTotalCalculation
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) GetCseTotalCalculationUnit() *string {
	return s.CseTotalCalculationUnit
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) GetDs() *string {
	return s.Ds
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) GetEffectedCalculation() *float64 {
	return s.EffectedCalculation
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) GetEffectedCalculationUnit() *string {
	return s.EffectedCalculationUnit
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) GetEffectedCostCu() *float64 {
	return s.EffectedCostCu
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) GetEffectedInstanceCount() *int64 {
	return s.EffectedInstanceCount
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) GetTotalCalculation() *float64 {
	return s.TotalCalculation
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) GetTotalCalculationUnit() *string {
	return s.TotalCalculationUnit
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) GetTotalCostCu() *float64 {
	return s.TotalCostCu
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) GetTotalInstanceCount() *int64 {
	return s.TotalInstanceCount
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) SetCalculationRate(v float64) *GetMvRecommendationsUtilityByProjectResponseBodyData {
	s.CalculationRate = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) SetCostCuRate(v float64) *GetMvRecommendationsUtilityByProjectResponseBodyData {
	s.CostCuRate = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) SetCseTotalCalculation(v float64) *GetMvRecommendationsUtilityByProjectResponseBodyData {
	s.CseTotalCalculation = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) SetCseTotalCalculationUnit(v string) *GetMvRecommendationsUtilityByProjectResponseBodyData {
	s.CseTotalCalculationUnit = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) SetDs(v string) *GetMvRecommendationsUtilityByProjectResponseBodyData {
	s.Ds = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) SetEffectedCalculation(v float64) *GetMvRecommendationsUtilityByProjectResponseBodyData {
	s.EffectedCalculation = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) SetEffectedCalculationUnit(v string) *GetMvRecommendationsUtilityByProjectResponseBodyData {
	s.EffectedCalculationUnit = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) SetEffectedCostCu(v float64) *GetMvRecommendationsUtilityByProjectResponseBodyData {
	s.EffectedCostCu = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) SetEffectedInstanceCount(v int64) *GetMvRecommendationsUtilityByProjectResponseBodyData {
	s.EffectedInstanceCount = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) SetProjectName(v string) *GetMvRecommendationsUtilityByProjectResponseBodyData {
	s.ProjectName = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) SetTotalCalculation(v float64) *GetMvRecommendationsUtilityByProjectResponseBodyData {
	s.TotalCalculation = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) SetTotalCalculationUnit(v string) *GetMvRecommendationsUtilityByProjectResponseBodyData {
	s.TotalCalculationUnit = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) SetTotalCostCu(v float64) *GetMvRecommendationsUtilityByProjectResponseBodyData {
	s.TotalCostCu = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) SetTotalInstanceCount(v int64) *GetMvRecommendationsUtilityByProjectResponseBodyData {
	s.TotalInstanceCount = &v
	return s
}

func (s *GetMvRecommendationsUtilityByProjectResponseBodyData) Validate() error {
	return dara.Validate(s)
}
