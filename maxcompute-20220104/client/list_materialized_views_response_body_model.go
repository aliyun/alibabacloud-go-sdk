// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMaterializedViewsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListMaterializedViewsResponseBodyData) *ListMaterializedViewsResponseBody
	GetData() *ListMaterializedViewsResponseBodyData
	SetErrorCode(v string) *ListMaterializedViewsResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListMaterializedViewsResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListMaterializedViewsResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListMaterializedViewsResponseBody
	GetRequestId() *string
}

type ListMaterializedViewsResponseBody struct {
	// The list of materialized views and pagination information.
	Data *ListMaterializedViewsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s ListMaterializedViewsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListMaterializedViewsResponseBody) GoString() string {
	return s.String()
}

func (s *ListMaterializedViewsResponseBody) GetData() *ListMaterializedViewsResponseBodyData {
	return s.Data
}

func (s *ListMaterializedViewsResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListMaterializedViewsResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListMaterializedViewsResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListMaterializedViewsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListMaterializedViewsResponseBody) SetData(v *ListMaterializedViewsResponseBodyData) *ListMaterializedViewsResponseBody {
	s.Data = v
	return s
}

func (s *ListMaterializedViewsResponseBody) SetErrorCode(v string) *ListMaterializedViewsResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListMaterializedViewsResponseBody) SetErrorMsg(v string) *ListMaterializedViewsResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListMaterializedViewsResponseBody) SetHttpCode(v int32) *ListMaterializedViewsResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListMaterializedViewsResponseBody) SetRequestId(v string) *ListMaterializedViewsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListMaterializedViewsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListMaterializedViewsResponseBodyData struct {
	// The materialized views that meet the query conditions and their benefits.
	MaterializedViewList []*ListMaterializedViewsResponseBodyDataMaterializedViewList `json:"materializedViewList,omitempty" xml:"materializedViewList,omitempty" type:"Repeated"`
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

func (s ListMaterializedViewsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListMaterializedViewsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListMaterializedViewsResponseBodyData) GetMaterializedViewList() []*ListMaterializedViewsResponseBodyDataMaterializedViewList {
	return s.MaterializedViewList
}

func (s *ListMaterializedViewsResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListMaterializedViewsResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListMaterializedViewsResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListMaterializedViewsResponseBodyData) SetMaterializedViewList(v []*ListMaterializedViewsResponseBodyDataMaterializedViewList) *ListMaterializedViewsResponseBodyData {
	s.MaterializedViewList = v
	return s
}

func (s *ListMaterializedViewsResponseBodyData) SetPageNumber(v int64) *ListMaterializedViewsResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyData) SetPageSize(v int64) *ListMaterializedViewsResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyData) SetTotalCount(v int64) *ListMaterializedViewsResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyData) Validate() error {
	if s.MaterializedViewList != nil {
		for _, item := range s.MaterializedViewList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMaterializedViewsResponseBodyDataMaterializedViewList struct {
	// The creation time of the materialized view. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1795132800000
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	EnableAutoRefresh *bool `json:"enableAutoRefresh,omitempty" xml:"enableAutoRefresh,omitempty"`
	// The recommendation ID corresponding to the materialized view.
	//
	// example:
	//
	// a7b1d9e0f43c25a8
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// 0
	LastRefreshBeginTime *int64 `json:"lastRefreshBeginTime,omitempty" xml:"lastRefreshBeginTime,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// 0
	LastRefreshEndTime *int64 `json:"lastRefreshEndTime,omitempty" xml:"lastRefreshEndTime,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	LifeCycle *string `json:"lifeCycle,omitempty" xml:"lifeCycle,omitempty"`
	// The name of the materialized view.
	//
	// example:
	//
	// mv_sales_daily
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The owner of the materialized view.
	//
	// example:
	//
	// example_owner
	Owner *string `json:"owner,omitempty" xml:"owner,omitempty"`
	// The name of the MaxCompute project.
	//
	// example:
	//
	// example_project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	Query *string `json:"query,omitempty" xml:"query,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	RefreshCron *string `json:"refreshCron,omitempty" xml:"refreshCron,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	RefreshHistory []*ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory `json:"refreshHistory,omitempty" xml:"refreshHistory,omitempty" type:"Repeated"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// 0
	RefreshIntervalMinutes *int64 `json:"refreshIntervalMinutes,omitempty" xml:"refreshIntervalMinutes,omitempty"`
	// The cumulative saved computing volume, which is calculated by multiplying the scanned data volume by the complexity.
	//
	// example:
	//
	// 5368709120
	SavedCalculation *int64 `json:"savedCalculation,omitempty" xml:"savedCalculation,omitempty"`
	// The saved computing volume on the previous statistical day, which is calculated by multiplying the scanned data volume by the complexity.
	//
	// example:
	//
	// 1073741824
	SavedCalculationLastDay *int64 `json:"savedCalculationLastDay,omitempty" xml:"savedCalculationLastDay,omitempty"`
	// The cumulative saved compute resource usage. Unit: CU hours.
	//
	// example:
	//
	// 14.5
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// The saved compute resource usage on the previous statistical day. Unit: CU hours.
	//
	// example:
	//
	// 2.8
	SavedCuLastDay *float64 `json:"savedCuLastDay,omitempty" xml:"savedCuLastDay,omitempty"`
	// The cumulative saved computing duration of jobs. Unit: seconds.
	//
	// example:
	//
	// 4800
	SavedTime *int64 `json:"savedTime,omitempty" xml:"savedTime,omitempty"`
	// The saved computing duration of jobs on the previous statistical day. Unit: seconds.
	//
	// example:
	//
	// 900
	SavedTimeLastDay *int64 `json:"savedTimeLastDay,omitempty" xml:"savedTimeLastDay,omitempty"`
	// The name of the schema to which the materialized view belongs.
	//
	// example:
	//
	// default
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// 0
	Size *int64 `json:"size,omitempty" xml:"size,omitempty"`
	// The creation status. Valid values: CREATED (created), CREATING (being created), NOT_CREATE (not created), and UNKNOWN (unknown).
	//
	// example:
	//
	// CREATED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The cumulative number of times the materialized view has been used by jobs.
	//
	// example:
	//
	// 36
	UsedCount *int64 `json:"usedCount,omitempty" xml:"usedCount,omitempty"`
	// The number of times the materialized view was used by jobs on the previous statistical day.
	//
	// example:
	//
	// 8
	UsedCountLastDay *int64 `json:"usedCountLastDay,omitempty" xml:"usedCountLastDay,omitempty"`
}

func (s ListMaterializedViewsResponseBodyDataMaterializedViewList) String() string {
	return dara.Prettify(s)
}

func (s ListMaterializedViewsResponseBodyDataMaterializedViewList) GoString() string {
	return s.String()
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetEnableAutoRefresh() *bool {
	return s.EnableAutoRefresh
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetId() *string {
	return s.Id
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetLastRefreshBeginTime() *int64 {
	return s.LastRefreshBeginTime
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetLastRefreshEndTime() *int64 {
	return s.LastRefreshEndTime
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetLifeCycle() *string {
	return s.LifeCycle
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetName() *string {
	return s.Name
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetOwner() *string {
	return s.Owner
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetProject() *string {
	return s.Project
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetQuery() *string {
	return s.Query
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetRefreshCron() *string {
	return s.RefreshCron
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetRefreshHistory() []*ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory {
	return s.RefreshHistory
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetRefreshIntervalMinutes() *int64 {
	return s.RefreshIntervalMinutes
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetSavedCalculation() *int64 {
	return s.SavedCalculation
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetSavedCalculationLastDay() *int64 {
	return s.SavedCalculationLastDay
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetSavedCuLastDay() *float64 {
	return s.SavedCuLastDay
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetSavedTime() *int64 {
	return s.SavedTime
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetSavedTimeLastDay() *int64 {
	return s.SavedTimeLastDay
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetSchema() *string {
	return s.Schema
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetSize() *int64 {
	return s.Size
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetStatus() *string {
	return s.Status
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetUsedCount() *int64 {
	return s.UsedCount
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) GetUsedCountLastDay() *int64 {
	return s.UsedCountLastDay
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetCreateTime(v int64) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.CreateTime = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetEnableAutoRefresh(v bool) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.EnableAutoRefresh = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetId(v string) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.Id = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetLastRefreshBeginTime(v int64) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.LastRefreshBeginTime = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetLastRefreshEndTime(v int64) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.LastRefreshEndTime = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetLifeCycle(v string) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.LifeCycle = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetName(v string) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.Name = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetOwner(v string) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.Owner = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetProject(v string) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.Project = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetQuery(v string) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.Query = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetRefreshCron(v string) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.RefreshCron = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetRefreshHistory(v []*ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.RefreshHistory = v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetRefreshIntervalMinutes(v int64) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.RefreshIntervalMinutes = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetSavedCalculation(v int64) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.SavedCalculation = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetSavedCalculationLastDay(v int64) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.SavedCalculationLastDay = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetSavedCu(v float64) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.SavedCu = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetSavedCuLastDay(v float64) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.SavedCuLastDay = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetSavedTime(v int64) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.SavedTime = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetSavedTimeLastDay(v int64) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.SavedTimeLastDay = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetSchema(v string) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.Schema = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetSize(v int64) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.Size = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetStatus(v string) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.Status = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetUsedCount(v int64) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.UsedCount = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) SetUsedCountLastDay(v int64) *ListMaterializedViewsResponseBodyDataMaterializedViewList {
	s.UsedCountLastDay = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewList) Validate() error {
	if s.RefreshHistory != nil {
		for _, item := range s.RefreshHistory {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory struct {
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// 0
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	InstId *string `json:"instId,omitempty" xml:"instId,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// 0
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- Do not rely on this field. This API operation does not populate this field.
	//
	// example:
	//
	// null
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory) String() string {
	return dara.Prettify(s)
}

func (s ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory) GoString() string {
	return s.String()
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory) GetEndTime() *int64 {
	return s.EndTime
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory) GetInstId() *string {
	return s.InstId
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory) GetStartTime() *int64 {
	return s.StartTime
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory) GetStatus() *string {
	return s.Status
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory) SetEndTime(v int64) *ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory {
	s.EndTime = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory) SetInstId(v string) *ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory {
	s.InstId = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory) SetStartTime(v int64) *ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory {
	s.StartTime = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory) SetStatus(v string) *ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory {
	s.Status = &v
	return s
}

func (s *ListMaterializedViewsResponseBodyDataMaterializedViewListRefreshHistory) Validate() error {
	return dara.Validate(s)
}
