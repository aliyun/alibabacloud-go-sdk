// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListProjectMvRecommendationsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListProjectMvRecommendationsResponseBodyData) *ListProjectMvRecommendationsResponseBody
	GetData() *ListProjectMvRecommendationsResponseBodyData
	SetErrorCode(v string) *ListProjectMvRecommendationsResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListProjectMvRecommendationsResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListProjectMvRecommendationsResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListProjectMvRecommendationsResponseBody
	GetRequestId() *string
}

type ListProjectMvRecommendationsResponseBody struct {
	// The recommendation list and pagination information for the specified project.
	Data *ListProjectMvRecommendationsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique identifier of the API request. Provide this identifier when you troubleshoot call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListProjectMvRecommendationsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListProjectMvRecommendationsResponseBody) GoString() string {
	return s.String()
}

func (s *ListProjectMvRecommendationsResponseBody) GetData() *ListProjectMvRecommendationsResponseBodyData {
	return s.Data
}

func (s *ListProjectMvRecommendationsResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListProjectMvRecommendationsResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListProjectMvRecommendationsResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListProjectMvRecommendationsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListProjectMvRecommendationsResponseBody) SetData(v *ListProjectMvRecommendationsResponseBodyData) *ListProjectMvRecommendationsResponseBody {
	s.Data = v
	return s
}

func (s *ListProjectMvRecommendationsResponseBody) SetErrorCode(v string) *ListProjectMvRecommendationsResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBody) SetErrorMsg(v string) *ListProjectMvRecommendationsResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBody) SetHttpCode(v int32) *ListProjectMvRecommendationsResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBody) SetRequestId(v string) *ListProjectMvRecommendationsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListProjectMvRecommendationsResponseBodyData struct {
	// The materialized view recommendations that meet the query conditions.
	MvRecommendationList []*ListProjectMvRecommendationsResponseBodyDataMvRecommendationList `json:"mvRecommendationList,omitempty" xml:"mvRecommendationList,omitempty" type:"Repeated"`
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

func (s ListProjectMvRecommendationsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListProjectMvRecommendationsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListProjectMvRecommendationsResponseBodyData) GetMvRecommendationList() []*ListProjectMvRecommendationsResponseBodyDataMvRecommendationList {
	return s.MvRecommendationList
}

func (s *ListProjectMvRecommendationsResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListProjectMvRecommendationsResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListProjectMvRecommendationsResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListProjectMvRecommendationsResponseBodyData) SetMvRecommendationList(v []*ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) *ListProjectMvRecommendationsResponseBodyData {
	s.MvRecommendationList = v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyData) SetPageNumber(v int64) *ListProjectMvRecommendationsResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyData) SetPageSize(v int64) *ListProjectMvRecommendationsResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyData) SetTotalCount(v int64) *ListProjectMvRecommendationsResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyData) Validate() error {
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

type ListProjectMvRecommendationsResponseBodyDataMvRecommendationList struct {
	// The summary of the recommended query.
	//
	// example:
	//
	// Summarize sales by sales date
	AbstractInfo *string `json:"abstractInfo,omitempty" xml:"abstractInfo,omitempty"`
	// The estimated computation required to create the materialized view, calculated by multiplying the scan size by the complexity.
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
	// The identifier of the materialized view recommendation, which can be obtained from the recommendation list.
	//
	// example:
	//
	// a7b1d9e0f43c25a8
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// Indicates whether the materialized view corresponding to the recommendation has been created. This parameter is returned when a creation record exists.
	IsCreated *bool `json:"isCreated,omitempty" xml:"isCreated,omitempty"`
	// The recommendation level, which can be used for sorting.
	//
	// example:
	//
	// 3
	Level *int32 `json:"level,omitempty" xml:"level,omitempty"`
	// The project where the created materialized view is located. This parameter is returned when a creation record exists.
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
	// The date of the recommendation analysis. The format is yyyyMMdd.
	//
	// example:
	//
	// 20261120
	RecommendDate *string `json:"recommendDate,omitempty" xml:"recommendDate,omitempty"`
	// The estimated amount of data to be scanned when creating the recommended materialized view, in bytes.
	//
	// example:
	//
	// 1073741824
	ScanSize *int64 `json:"scanSize,omitempty" xml:"scanSize,omitempty"`
	// The recommendation score, which can be used for sorting.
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

func (s ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) String() string {
	return dara.Prettify(s)
}

func (s ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) GoString() string {
	return s.String()
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) GetAbstractInfo() *string {
	return s.AbstractInfo
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) GetCalculations() *int64 {
	return s.Calculations
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) GetComplexity() *float64 {
	return s.Complexity
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) GetId() *string {
	return s.Id
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) GetIsCreated() *bool {
	return s.IsCreated
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) GetLevel() *int32 {
	return s.Level
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) GetProjectLocated() *string {
	return s.ProjectLocated
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) GetProjects() []*string {
	return s.Projects
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) GetQuery() *string {
	return s.Query
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) GetRecommendDate() *string {
	return s.RecommendDate
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) GetScanSize() *int64 {
	return s.ScanSize
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) GetScore() *int64 {
	return s.Score
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) GetTables() []*string {
	return s.Tables
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) GetTenantId() *string {
	return s.TenantId
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) GetTypes() []*string {
	return s.Types
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) GetUsedInstanceCount() *int64 {
	return s.UsedInstanceCount
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) SetAbstractInfo(v string) *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList {
	s.AbstractInfo = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) SetCalculations(v int64) *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Calculations = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) SetComplexity(v float64) *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Complexity = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) SetId(v string) *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Id = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) SetIsCreated(v bool) *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList {
	s.IsCreated = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) SetLevel(v int32) *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Level = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) SetProjectLocated(v string) *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList {
	s.ProjectLocated = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) SetProjects(v []*string) *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Projects = v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) SetQuery(v string) *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Query = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) SetRecommendDate(v string) *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList {
	s.RecommendDate = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) SetScanSize(v int64) *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList {
	s.ScanSize = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) SetScore(v int64) *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Score = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) SetTables(v []*string) *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Tables = v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) SetTenantId(v string) *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList {
	s.TenantId = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) SetTypes(v []*string) *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList {
	s.Types = v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) SetUsedInstanceCount(v int64) *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList {
	s.UsedInstanceCount = &v
	return s
}

func (s *ListProjectMvRecommendationsResponseBodyDataMvRecommendationList) Validate() error {
	return dara.Validate(s)
}
