// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMvRecommendationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetMvRecommendationResponseBodyData) *GetMvRecommendationResponseBody
	GetData() *GetMvRecommendationResponseBodyData
	SetErrorCode(v string) *GetMvRecommendationResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetMvRecommendationResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetMvRecommendationResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetMvRecommendationResponseBody
	GetRequestId() *string
}

type GetMvRecommendationResponseBody struct {
	// The recommendation list and pagination information.
	Data *GetMvRecommendationResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique ID of the API request. Provide this ID when you troubleshoot API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetMvRecommendationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMvRecommendationResponseBody) GoString() string {
	return s.String()
}

func (s *GetMvRecommendationResponseBody) GetData() *GetMvRecommendationResponseBodyData {
	return s.Data
}

func (s *GetMvRecommendationResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetMvRecommendationResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetMvRecommendationResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetMvRecommendationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMvRecommendationResponseBody) SetData(v *GetMvRecommendationResponseBodyData) *GetMvRecommendationResponseBody {
	s.Data = v
	return s
}

func (s *GetMvRecommendationResponseBody) SetErrorCode(v string) *GetMvRecommendationResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetMvRecommendationResponseBody) SetErrorMsg(v string) *GetMvRecommendationResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetMvRecommendationResponseBody) SetHttpCode(v int32) *GetMvRecommendationResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetMvRecommendationResponseBody) SetRequestId(v string) *GetMvRecommendationResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMvRecommendationResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMvRecommendationResponseBodyData struct {
	// The materialized view recommendations that meet the query conditions.
	MvRecommendationList []*GetMvRecommendationResponseBodyDataMvRecommendationList `json:"mvRecommendationList,omitempty" xml:"mvRecommendationList,omitempty" type:"Repeated"`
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

func (s GetMvRecommendationResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetMvRecommendationResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetMvRecommendationResponseBodyData) GetMvRecommendationList() []*GetMvRecommendationResponseBodyDataMvRecommendationList {
	return s.MvRecommendationList
}

func (s *GetMvRecommendationResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *GetMvRecommendationResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *GetMvRecommendationResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *GetMvRecommendationResponseBodyData) SetMvRecommendationList(v []*GetMvRecommendationResponseBodyDataMvRecommendationList) *GetMvRecommendationResponseBodyData {
	s.MvRecommendationList = v
	return s
}

func (s *GetMvRecommendationResponseBodyData) SetPageNumber(v int64) *GetMvRecommendationResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *GetMvRecommendationResponseBodyData) SetPageSize(v int64) *GetMvRecommendationResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *GetMvRecommendationResponseBodyData) SetTotalCount(v int64) *GetMvRecommendationResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *GetMvRecommendationResponseBodyData) Validate() error {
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

type GetMvRecommendationResponseBodyDataMvRecommendationList struct {
	// The summary of the recommended query.
	//
	// example:
	//
	// Summarize sales by sales date
	AbstractInfo *string `json:"abstractInfo,omitempty" xml:"abstractInfo,omitempty"`
	// The estimated computing workload required to create the materialized view, which is calculated by multiplying the scan size by the complexity.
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
	// The date of the recommendation analysis. Format: yyyyMMdd.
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

func (s GetMvRecommendationResponseBodyDataMvRecommendationList) String() string {
	return dara.Prettify(s)
}

func (s GetMvRecommendationResponseBodyDataMvRecommendationList) GoString() string {
	return s.String()
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) GetAbstractInfo() *string {
	return s.AbstractInfo
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) GetCalculations() *int64 {
	return s.Calculations
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) GetComplexity() *float64 {
	return s.Complexity
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) GetId() *string {
	return s.Id
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) GetIsCreated() *bool {
	return s.IsCreated
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) GetLevel() *int32 {
	return s.Level
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) GetProjectLocated() *string {
	return s.ProjectLocated
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) GetProjects() []*string {
	return s.Projects
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) GetQuery() *string {
	return s.Query
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) GetRecommendDate() *string {
	return s.RecommendDate
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) GetScanSize() *int64 {
	return s.ScanSize
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) GetScore() *int64 {
	return s.Score
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) GetTables() []*string {
	return s.Tables
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) GetTenantId() *string {
	return s.TenantId
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) GetTypes() []*string {
	return s.Types
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) GetUsedInstanceCount() *int64 {
	return s.UsedInstanceCount
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) SetAbstractInfo(v string) *GetMvRecommendationResponseBodyDataMvRecommendationList {
	s.AbstractInfo = &v
	return s
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) SetCalculations(v int64) *GetMvRecommendationResponseBodyDataMvRecommendationList {
	s.Calculations = &v
	return s
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) SetComplexity(v float64) *GetMvRecommendationResponseBodyDataMvRecommendationList {
	s.Complexity = &v
	return s
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) SetId(v string) *GetMvRecommendationResponseBodyDataMvRecommendationList {
	s.Id = &v
	return s
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) SetIsCreated(v bool) *GetMvRecommendationResponseBodyDataMvRecommendationList {
	s.IsCreated = &v
	return s
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) SetLevel(v int32) *GetMvRecommendationResponseBodyDataMvRecommendationList {
	s.Level = &v
	return s
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) SetProjectLocated(v string) *GetMvRecommendationResponseBodyDataMvRecommendationList {
	s.ProjectLocated = &v
	return s
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) SetProjects(v []*string) *GetMvRecommendationResponseBodyDataMvRecommendationList {
	s.Projects = v
	return s
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) SetQuery(v string) *GetMvRecommendationResponseBodyDataMvRecommendationList {
	s.Query = &v
	return s
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) SetRecommendDate(v string) *GetMvRecommendationResponseBodyDataMvRecommendationList {
	s.RecommendDate = &v
	return s
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) SetScanSize(v int64) *GetMvRecommendationResponseBodyDataMvRecommendationList {
	s.ScanSize = &v
	return s
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) SetScore(v int64) *GetMvRecommendationResponseBodyDataMvRecommendationList {
	s.Score = &v
	return s
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) SetTables(v []*string) *GetMvRecommendationResponseBodyDataMvRecommendationList {
	s.Tables = v
	return s
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) SetTenantId(v string) *GetMvRecommendationResponseBodyDataMvRecommendationList {
	s.TenantId = &v
	return s
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) SetTypes(v []*string) *GetMvRecommendationResponseBodyDataMvRecommendationList {
	s.Types = v
	return s
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) SetUsedInstanceCount(v int64) *GetMvRecommendationResponseBodyDataMvRecommendationList {
	s.UsedInstanceCount = &v
	return s
}

func (s *GetMvRecommendationResponseBodyDataMvRecommendationList) Validate() error {
	return dara.Validate(s)
}
