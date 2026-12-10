// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMaterializedViewJobInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListMaterializedViewJobInfoResponseBodyData) *ListMaterializedViewJobInfoResponseBody
	GetData() *ListMaterializedViewJobInfoResponseBodyData
	SetErrorCode(v string) *ListMaterializedViewJobInfoResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListMaterializedViewJobInfoResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListMaterializedViewJobInfoResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListMaterializedViewJobInfoResponseBody
	GetRequestId() *string
}

type ListMaterializedViewJobInfoResponseBody struct {
	// The details and pagination information of materialized view jobs.
	Data *ListMaterializedViewJobInfoResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s ListMaterializedViewJobInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListMaterializedViewJobInfoResponseBody) GoString() string {
	return s.String()
}

func (s *ListMaterializedViewJobInfoResponseBody) GetData() *ListMaterializedViewJobInfoResponseBodyData {
	return s.Data
}

func (s *ListMaterializedViewJobInfoResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListMaterializedViewJobInfoResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListMaterializedViewJobInfoResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListMaterializedViewJobInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListMaterializedViewJobInfoResponseBody) SetData(v *ListMaterializedViewJobInfoResponseBodyData) *ListMaterializedViewJobInfoResponseBody {
	s.Data = v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBody) SetErrorCode(v string) *ListMaterializedViewJobInfoResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBody) SetErrorMsg(v string) *ListMaterializedViewJobInfoResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBody) SetHttpCode(v int32) *ListMaterializedViewJobInfoResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBody) SetRequestId(v string) *ListMaterializedViewJobInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListMaterializedViewJobInfoResponseBodyData struct {
	// The jobs that use the materialized view and the associated benefits.
	MaterializedViewJobInfoList []*ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList `json:"materializedViewJobInfoList,omitempty" xml:"materializedViewJobInfoList,omitempty" type:"Repeated"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The current number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The total number of records that meet the specified conditions.
	//
	// example:
	//
	// 12
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListMaterializedViewJobInfoResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListMaterializedViewJobInfoResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListMaterializedViewJobInfoResponseBodyData) GetMaterializedViewJobInfoList() []*ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList {
	return s.MaterializedViewJobInfoList
}

func (s *ListMaterializedViewJobInfoResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListMaterializedViewJobInfoResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListMaterializedViewJobInfoResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListMaterializedViewJobInfoResponseBodyData) SetMaterializedViewJobInfoList(v []*ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) *ListMaterializedViewJobInfoResponseBodyData {
	s.MaterializedViewJobInfoList = v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyData) SetPageNumber(v int64) *ListMaterializedViewJobInfoResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyData) SetPageSize(v int64) *ListMaterializedViewJobInfoResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyData) SetTotalCount(v int64) *ListMaterializedViewJobInfoResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyData) Validate() error {
	if s.MaterializedViewJobInfoList != nil {
		for _, item := range s.MaterializedViewJobInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList struct {
	// The computation volume consumed by the job, which is calculated by multiplying the scanned data volume by the complexity.
	//
	// example:
	//
	// 5368709120
	CostCalculation *int64 `json:"costCalculation,omitempty" xml:"costCalculation,omitempty"`
	// The amount of compute resources consumed by the job, in CU hours.
	//
	// example:
	//
	// 30
	CostCu *float64 `json:"costCu,omitempty" xml:"costCu,omitempty"`
	// The running duration of the job, in seconds.
	//
	// example:
	//
	// 420
	CostTime *int64 `json:"costTime,omitempty" xml:"costTime,omitempty"`
	// The node ID in the external scheduling system. This field can be omitted if no scheduling node is associated.
	//
	// example:
	//
	// 12345678
	ExtNodeId *string `json:"extNodeId,omitempty" xml:"extNodeId,omitempty"`
	// The project ID in the external scheduling system. This field can be omitted if no scheduling project is associated.
	//
	// example:
	//
	// 12345
	ExtProjectId *string `json:"extProjectId,omitempty" xml:"extProjectId,omitempty"`
	// The task ID in the external scheduling system. This field can be omitted if no scheduling task is associated.
	//
	// example:
	//
	// 87654321
	ExtTaskId *string `json:"extTaskId,omitempty" xml:"extTaskId,omitempty"`
	// The ID of the job instance that uses the materialized view.
	//
	// example:
	//
	// 20261120000000000g1a2b3c4
	InstId *string `json:"instId,omitempty" xml:"instId,omitempty"`
	// The name of the materialized view.
	//
	// example:
	//
	// mv_sales_daily
	MvName *string `json:"mvName,omitempty" xml:"mvName,omitempty"`
	// The name of the MaxCompute project.
	//
	// example:
	//
	// example_project
	MvProject *string `json:"mvProject,omitempty" xml:"mvProject,omitempty"`
	// The name of the schema to which the materialized view belongs.
	//
	// example:
	//
	// default
	MvSchema *string `json:"mvSchema,omitempty" xml:"mvSchema,omitempty"`
	// The project to which the job instance belongs.
	//
	// example:
	//
	// example_project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The computation volume saved by using the materialized view, which is calculated by multiplying the scanned data volume by the complexity.
	//
	// example:
	//
	// 1073741824
	SavedCalculation *int64 `json:"savedCalculation,omitempty" xml:"savedCalculation,omitempty"`
	// The amount of compute resources saved by using the view, in CU hours.
	//
	// example:
	//
	// 12
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// The job running duration saved by using the materialized view, in seconds.
	//
	// example:
	//
	// 120
	SavedTime *int64 `json:"savedTime,omitempty" xml:"savedTime,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) String() string {
	return dara.Prettify(s)
}

func (s ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) GoString() string {
	return s.String()
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) GetCostCalculation() *int64 {
	return s.CostCalculation
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) GetCostCu() *float64 {
	return s.CostCu
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) GetCostTime() *int64 {
	return s.CostTime
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) GetExtNodeId() *string {
	return s.ExtNodeId
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) GetExtProjectId() *string {
	return s.ExtProjectId
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) GetExtTaskId() *string {
	return s.ExtTaskId
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) GetInstId() *string {
	return s.InstId
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) GetMvName() *string {
	return s.MvName
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) GetMvProject() *string {
	return s.MvProject
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) GetMvSchema() *string {
	return s.MvSchema
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) GetProject() *string {
	return s.Project
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) GetSavedCalculation() *int64 {
	return s.SavedCalculation
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) GetSavedTime() *int64 {
	return s.SavedTime
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) GetTenantId() *string {
	return s.TenantId
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) SetCostCalculation(v int64) *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList {
	s.CostCalculation = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) SetCostCu(v float64) *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList {
	s.CostCu = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) SetCostTime(v int64) *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList {
	s.CostTime = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) SetExtNodeId(v string) *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList {
	s.ExtNodeId = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) SetExtProjectId(v string) *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList {
	s.ExtProjectId = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) SetExtTaskId(v string) *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList {
	s.ExtTaskId = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) SetInstId(v string) *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList {
	s.InstId = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) SetMvName(v string) *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList {
	s.MvName = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) SetMvProject(v string) *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList {
	s.MvProject = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) SetMvSchema(v string) *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList {
	s.MvSchema = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) SetProject(v string) *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList {
	s.Project = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) SetSavedCalculation(v int64) *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList {
	s.SavedCalculation = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) SetSavedCu(v float64) *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList {
	s.SavedCu = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) SetSavedTime(v int64) *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList {
	s.SavedTime = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) SetTenantId(v string) *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList {
	s.TenantId = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponseBodyDataMaterializedViewJobInfoList) Validate() error {
	return dara.Validate(s)
}
