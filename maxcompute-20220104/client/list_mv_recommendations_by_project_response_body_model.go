// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMvRecommendationsByProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListMvRecommendationsByProjectResponseBodyData) *ListMvRecommendationsByProjectResponseBody
	GetData() *ListMvRecommendationsByProjectResponseBodyData
	SetErrorCode(v string) *ListMvRecommendationsByProjectResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListMvRecommendationsByProjectResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListMvRecommendationsByProjectResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListMvRecommendationsByProjectResponseBody
	GetRequestId() *string
}

type ListMvRecommendationsByProjectResponseBody struct {
	// The recommendation list and pagination information for the specified project.
	Data *ListMvRecommendationsByProjectResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique ID of the API request. You can provide this ID to troubleshoot API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListMvRecommendationsByProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListMvRecommendationsByProjectResponseBody) GoString() string {
	return s.String()
}

func (s *ListMvRecommendationsByProjectResponseBody) GetData() *ListMvRecommendationsByProjectResponseBodyData {
	return s.Data
}

func (s *ListMvRecommendationsByProjectResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListMvRecommendationsByProjectResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListMvRecommendationsByProjectResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListMvRecommendationsByProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListMvRecommendationsByProjectResponseBody) SetData(v *ListMvRecommendationsByProjectResponseBodyData) *ListMvRecommendationsByProjectResponseBody {
	s.Data = v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBody) SetErrorCode(v string) *ListMvRecommendationsByProjectResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBody) SetErrorMsg(v string) *ListMvRecommendationsByProjectResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBody) SetHttpCode(v int32) *ListMvRecommendationsByProjectResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBody) SetRequestId(v string) *ListMvRecommendationsByProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListMvRecommendationsByProjectResponseBodyData struct {
	// The materialized view recommendations that meet the query conditions.
	MvRecommendationList []*ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList `json:"mvRecommendationList,omitempty" xml:"mvRecommendationList,omitempty" type:"Repeated"`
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
	// The total number of records that meet the query conditions.
	//
	// example:
	//
	// 12
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListMvRecommendationsByProjectResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListMvRecommendationsByProjectResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListMvRecommendationsByProjectResponseBodyData) GetMvRecommendationList() []*ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList {
	return s.MvRecommendationList
}

func (s *ListMvRecommendationsByProjectResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListMvRecommendationsByProjectResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListMvRecommendationsByProjectResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListMvRecommendationsByProjectResponseBodyData) SetMvRecommendationList(v []*ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) *ListMvRecommendationsByProjectResponseBodyData {
	s.MvRecommendationList = v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyData) SetPageNumber(v int64) *ListMvRecommendationsByProjectResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyData) SetPageSize(v int64) *ListMvRecommendationsByProjectResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyData) SetTotalCount(v int64) *ListMvRecommendationsByProjectResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyData) Validate() error {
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

type ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList struct {
	// The summary of the recommended query.
	//
	// example:
	//
	// Summarize sales by sales date
	AbstractInfo *string `json:"abstractInfo,omitempty" xml:"abstractInfo,omitempty"`
	// The estimated computing resources required to create the materialized view. This value is calculated by multiplying the scan size by the complexity.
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
	// The ID of the materialized view recommendation. You can obtain the ID from the recommendation list.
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
	// The project where the created materialized view resides. This parameter is returned only when a creation record exists.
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
	// The estimated amount of data to be scanned when the recommended materialized view is created. Unit: bytes.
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

func (s ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) String() string {
	return dara.Prettify(s)
}

func (s ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) GoString() string {
	return s.String()
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) GetAbstractInfo() *string {
	return s.AbstractInfo
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) GetCalculations() *int64 {
	return s.Calculations
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) GetComplexity() *float64 {
	return s.Complexity
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) GetId() *string {
	return s.Id
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) GetIsCreated() *bool {
	return s.IsCreated
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) GetLevel() *int32 {
	return s.Level
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) GetProjectLocated() *string {
	return s.ProjectLocated
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) GetProjects() []*string {
	return s.Projects
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) GetQuery() *string {
	return s.Query
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) GetRecommendDate() *string {
	return s.RecommendDate
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) GetScanSize() *int64 {
	return s.ScanSize
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) GetScore() *int64 {
	return s.Score
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) GetTables() []*string {
	return s.Tables
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) GetTenantId() *string {
	return s.TenantId
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) GetTypes() []*string {
	return s.Types
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) GetUsedInstanceCount() *int64 {
	return s.UsedInstanceCount
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) SetAbstractInfo(v string) *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList {
	s.AbstractInfo = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) SetCalculations(v int64) *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList {
	s.Calculations = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) SetComplexity(v float64) *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList {
	s.Complexity = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) SetId(v string) *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList {
	s.Id = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) SetIsCreated(v bool) *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList {
	s.IsCreated = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) SetLevel(v int32) *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList {
	s.Level = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) SetProjectLocated(v string) *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList {
	s.ProjectLocated = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) SetProjects(v []*string) *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList {
	s.Projects = v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) SetQuery(v string) *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList {
	s.Query = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) SetRecommendDate(v string) *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList {
	s.RecommendDate = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) SetScanSize(v int64) *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList {
	s.ScanSize = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) SetScore(v int64) *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList {
	s.Score = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) SetTables(v []*string) *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList {
	s.Tables = v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) SetTenantId(v string) *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList {
	s.TenantId = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) SetTypes(v []*string) *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList {
	s.Types = v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) SetUsedInstanceCount(v int64) *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList {
	s.UsedInstanceCount = &v
	return s
}

func (s *ListMvRecommendationsByProjectResponseBodyDataMvRecommendationList) Validate() error {
	return dara.Validate(s)
}
