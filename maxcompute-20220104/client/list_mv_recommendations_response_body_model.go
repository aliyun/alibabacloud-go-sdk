// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMvRecommendationsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListMvRecommendationsResponseBodyData) *ListMvRecommendationsResponseBody
	GetData() *ListMvRecommendationsResponseBodyData
	SetErrorCode(v string) *ListMvRecommendationsResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListMvRecommendationsResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListMvRecommendationsResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListMvRecommendationsResponseBody
	GetRequestId() *string
}

type ListMvRecommendationsResponseBody struct {
	// The list of recommendations for the tenant and the pagination information.
	Data *ListMvRecommendationsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique identifier of the API request. You can provide this identifier when troubleshooting call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListMvRecommendationsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListMvRecommendationsResponseBody) GoString() string {
	return s.String()
}

func (s *ListMvRecommendationsResponseBody) GetData() *ListMvRecommendationsResponseBodyData {
	return s.Data
}

func (s *ListMvRecommendationsResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListMvRecommendationsResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListMvRecommendationsResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListMvRecommendationsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListMvRecommendationsResponseBody) SetData(v *ListMvRecommendationsResponseBodyData) *ListMvRecommendationsResponseBody {
	s.Data = v
	return s
}

func (s *ListMvRecommendationsResponseBody) SetErrorCode(v string) *ListMvRecommendationsResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListMvRecommendationsResponseBody) SetErrorMsg(v string) *ListMvRecommendationsResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListMvRecommendationsResponseBody) SetHttpCode(v int32) *ListMvRecommendationsResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListMvRecommendationsResponseBody) SetRequestId(v string) *ListMvRecommendationsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListMvRecommendationsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListMvRecommendationsResponseBodyData struct {
	// The materialized view recommendations that meet the query conditions.
	MvRecommendationList []*ListMvRecommendationsResponseBodyDataMvRecommendationList `json:"mvRecommendationList,omitempty" xml:"mvRecommendationList,omitempty" type:"Repeated"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The total number of records that meet the conditions.
	//
	// example:
	//
	// 12
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListMvRecommendationsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListMvRecommendationsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListMvRecommendationsResponseBodyData) GetMvRecommendationList() []*ListMvRecommendationsResponseBodyDataMvRecommendationList {
	return s.MvRecommendationList
}

func (s *ListMvRecommendationsResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListMvRecommendationsResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListMvRecommendationsResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListMvRecommendationsResponseBodyData) SetMvRecommendationList(v []*ListMvRecommendationsResponseBodyDataMvRecommendationList) *ListMvRecommendationsResponseBodyData {
	s.MvRecommendationList = v
	return s
}

func (s *ListMvRecommendationsResponseBodyData) SetPageNumber(v int64) *ListMvRecommendationsResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListMvRecommendationsResponseBodyData) SetPageSize(v int64) *ListMvRecommendationsResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListMvRecommendationsResponseBodyData) SetTotalCount(v int64) *ListMvRecommendationsResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListMvRecommendationsResponseBodyData) Validate() error {
	if s.MvRecommendationList != nil {
		for _, item := range s.MvRecommendationList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMvRecommendationsResponseBodyDataMvRecommendationList struct {
	// The summary of the recommended query.
	//
	// example:
	//
	// Summarize sales amount by sales date
	AbstractInfo *string `json:"abstractInfo,omitempty" xml:"abstractInfo,omitempty"`
	// The estimated amount of computation required to create the materialized view. It is calculated by multiplying the scan size by the complexity.
	//
	// example:
	//
	// 1610612736
	Calculations *int64 `json:"calculations,omitempty" xml:"calculations,omitempty"`
	// The computational complexity coefficient of the recommended query.
	//
	// example:
	//
	// 1.5
	Complexity *float64 `json:"complexity,omitempty" xml:"complexity,omitempty"`
	// The identifier of the materialized view recommendation. You can obtain it from the recommendation list.
	//
	// example:
	//
	// a7b1d9e0f43c25a8
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// Indicates whether the materialized view corresponding to the recommendation has been created. This parameter is returned only when a creation record exists.
	IsCreated *bool `json:"isCreated,omitempty" xml:"isCreated,omitempty"`
	// The recommendation level. You can use this level for sorting.
	//
	// example:
	//
	// 3
	Level *int32 `json:"level,omitempty" xml:"level,omitempty"`
	// The project where the created materialized view is located. This parameter is returned only when a creation record exists.
	//
	// example:
	//
	// example_project
	ProjectLocated *string `json:"projectLocated,omitempty" xml:"projectLocated,omitempty"`
	// The list of projects involved in the recommendation.
	Projects []*string `json:"projects,omitempty" xml:"projects,omitempty" type:"Repeated"`
	// The query statement recommended for creating the materialized view.
	//
	// example:
	//
	// SELECT sales_date, SUM(amount) AS amount FROM sales GROUP BY sales_date
	Query *string `json:"query,omitempty" xml:"query,omitempty"`
	// The date of the recommendation analysis. Format: yyyyMMdd.
	//
	// example:
	//
	// 20261120
	RecommendDate *string `json:"recommendDate,omitempty" xml:"recommendDate,omitempty"`
	// The estimated amount of data to be scanned when creating the recommended materialized view. Unit: bytes.
	//
	// example:
	//
	// 1073741824
	ScanSize *int64 `json:"scanSize,omitempty" xml:"scanSize,omitempty"`
	// The recommendation score. You can use this score for sorting.
	//
	// example:
	//
	// 80
	Score *int64 `json:"score,omitempty" xml:"score,omitempty"`
	// The list of source tables involved in the recommended query.
	Tables []*string `json:"tables,omitempty" xml:"tables,omitempty" type:"Repeated"`
	// The ID of the MaxCompute tenant to which the recommendation belongs.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The list of operation types included in the recommended query.
	Types []*string `json:"types,omitempty" xml:"types,omitempty" type:"Repeated"`
	// The estimated number of job instances that can benefit from the materialized view.
	//
	// example:
	//
	// 12
	UsedInstanceCount *int64 `json:"usedInstanceCount,omitempty" xml:"usedInstanceCount,omitempty"`
}

func (s ListMvRecommendationsResponseBodyDataMvRecommendationList) String() string {
	return dara.Prettify(s)
}

func (s ListMvRecommendationsResponseBodyDataMvRecommendationList) GoString() string {
	return s.String()
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) GetAbstractInfo() *string {
	return s.AbstractInfo
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) GetCalculations() *int64 {
	return s.Calculations
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) GetComplexity() *float64 {
	return s.Complexity
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) GetId() *string {
	return s.Id
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) GetIsCreated() *bool {
	return s.IsCreated
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) GetLevel() *int32 {
	return s.Level
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) GetProjectLocated() *string {
	return s.ProjectLocated
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) GetProjects() []*string {
	return s.Projects
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) GetQuery() *string {
	return s.Query
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) GetRecommendDate() *string {
	return s.RecommendDate
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) GetScanSize() *int64 {
	return s.ScanSize
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) GetScore() *int64 {
	return s.Score
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) GetTables() []*string {
	return s.Tables
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) GetTenantId() *string {
	return s.TenantId
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) GetTypes() []*string {
	return s.Types
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) GetUsedInstanceCount() *int64 {
	return s.UsedInstanceCount
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) SetAbstractInfo(v string) *ListMvRecommendationsResponseBodyDataMvRecommendationList {
	s.AbstractInfo = &v
	return s
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) SetCalculations(v int64) *ListMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Calculations = &v
	return s
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) SetComplexity(v float64) *ListMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Complexity = &v
	return s
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) SetId(v string) *ListMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Id = &v
	return s
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) SetIsCreated(v bool) *ListMvRecommendationsResponseBodyDataMvRecommendationList {
	s.IsCreated = &v
	return s
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) SetLevel(v int32) *ListMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Level = &v
	return s
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) SetProjectLocated(v string) *ListMvRecommendationsResponseBodyDataMvRecommendationList {
	s.ProjectLocated = &v
	return s
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) SetProjects(v []*string) *ListMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Projects = v
	return s
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) SetQuery(v string) *ListMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Query = &v
	return s
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) SetRecommendDate(v string) *ListMvRecommendationsResponseBodyDataMvRecommendationList {
	s.RecommendDate = &v
	return s
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) SetScanSize(v int64) *ListMvRecommendationsResponseBodyDataMvRecommendationList {
	s.ScanSize = &v
	return s
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) SetScore(v int64) *ListMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Score = &v
	return s
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) SetTables(v []*string) *ListMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Tables = v
	return s
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) SetTenantId(v string) *ListMvRecommendationsResponseBodyDataMvRecommendationList {
	s.TenantId = &v
	return s
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) SetTypes(v []*string) *ListMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Types = v
	return s
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) SetUsedInstanceCount(v int64) *ListMvRecommendationsResponseBodyDataMvRecommendationList {
	s.UsedInstanceCount = &v
	return s
}

func (s *ListMvRecommendationsResponseBodyDataMvRecommendationList) Validate() error {
	return dara.Validate(s)
}
