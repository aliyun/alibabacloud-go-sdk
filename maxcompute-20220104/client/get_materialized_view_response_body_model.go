// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMaterializedViewResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetMaterializedViewResponseBodyData) *GetMaterializedViewResponseBody
	GetData() *GetMaterializedViewResponseBodyData
	SetErrorCode(v string) *GetMaterializedViewResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetMaterializedViewResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetMaterializedViewResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetMaterializedViewResponseBody
	GetRequestId() *string
}

type GetMaterializedViewResponseBody struct {
	// The details and benefits of the materialized view.
	Data *GetMaterializedViewResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique identifier of the API request. Provide this identifier when troubleshooting call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetMaterializedViewResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMaterializedViewResponseBody) GoString() string {
	return s.String()
}

func (s *GetMaterializedViewResponseBody) GetData() *GetMaterializedViewResponseBodyData {
	return s.Data
}

func (s *GetMaterializedViewResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetMaterializedViewResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetMaterializedViewResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetMaterializedViewResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMaterializedViewResponseBody) SetData(v *GetMaterializedViewResponseBodyData) *GetMaterializedViewResponseBody {
	s.Data = v
	return s
}

func (s *GetMaterializedViewResponseBody) SetErrorCode(v string) *GetMaterializedViewResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetMaterializedViewResponseBody) SetErrorMsg(v string) *GetMaterializedViewResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetMaterializedViewResponseBody) SetHttpCode(v int32) *GetMaterializedViewResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetMaterializedViewResponseBody) SetRequestId(v string) *GetMaterializedViewResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMaterializedViewResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMaterializedViewResponseBodyData struct {
	// The creation time of the materialized view, represented as a Unix timestamp in milliseconds.
	//
	// example:
	//
	// 1795132800000
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// Indicates whether automatic refresh is enabled.
	EnableAutoRefresh *bool `json:"enableAutoRefresh,omitempty" xml:"enableAutoRefresh,omitempty"`
	// The recommendation identifier corresponding to the materialized view.
	//
	// example:
	//
	// a7b1d9e0f43c25a8
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// Indicates whether the materialized view is a partitioned table.
	IsPartitioned *bool `json:"isPartitioned,omitempty" xml:"isPartitioned,omitempty"`
	// The most recent modification time of the materialized view table schema, represented as a Unix timestamp in milliseconds.
	//
	// example:
	//
	// 1795132800000
	LastDDLTime *int64 `json:"lastDDLTime,omitempty" xml:"lastDDLTime,omitempty"`
	// The most recent modification time of the materialized view data, represented as a Unix timestamp in milliseconds.
	//
	// example:
	//
	// 1795132800000
	LastModifyTime *int64 `json:"lastModifyTime,omitempty" xml:"lastModifyTime,omitempty"`
	// The start time of the most recent refresh, represented as a Unix timestamp in seconds. The value is 0 if no refresh record exists.
	//
	// example:
	//
	// 1795132800
	LastRefreshBeginTime *int64 `json:"lastRefreshBeginTime,omitempty" xml:"lastRefreshBeginTime,omitempty"`
	// The end time of the most recent refresh, represented as a Unix timestamp in seconds. The value is 0 if no refresh record exists.
	//
	// example:
	//
	// 1795132800
	LastRefreshEndTime *int64 `json:"lastRefreshEndTime,omitempty" xml:"lastRefreshEndTime,omitempty"`
	// The lifecycle of the materialized view, in days.
	//
	// example:
	//
	// 30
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
	// The query statement in the definition of the materialized view.
	//
	// example:
	//
	// SELECT sales_date, SUM(amount) AS amount FROM sales GROUP BY sales_date
	Query *string `json:"query,omitempty" xml:"query,omitempty"`
	// The cron expression for automatic refresh.
	//
	// example:
	//
	// 0 0 	- 	- 	- ?
	RefreshCron *string `json:"refreshCron,omitempty" xml:"refreshCron,omitempty"`
	// The refresh history of the materialized view.
	RefreshHistory []*GetMaterializedViewResponseBodyDataRefreshHistory `json:"refreshHistory,omitempty" xml:"refreshHistory,omitempty" type:"Repeated"`
	// The automatic refresh interval, in minutes.
	//
	// example:
	//
	// 60
	RefreshIntervalMinutes *int64 `json:"refreshIntervalMinutes,omitempty" xml:"refreshIntervalMinutes,omitempty"`
	// The number of rows recorded in the view. This field is omitted if no statistical result is available.
	//
	// example:
	//
	// 1024
	RowCount *int64 `json:"rowCount,omitempty" xml:"rowCount,omitempty"`
	// The cumulative amount of saved calculations, calculated by multiplying the scan volume by the complexity.
	//
	// example:
	//
	// 5368709120
	SavedCalculation *int64 `json:"savedCalculation,omitempty" xml:"savedCalculation,omitempty"`
	// The amount of saved calculations on the previous statistical day, calculated by multiplying the scan volume by the complexity.
	//
	// example:
	//
	// 1073741824
	SavedCalculationLastDay *int64 `json:"savedCalculationLastDay,omitempty" xml:"savedCalculationLastDay,omitempty"`
	// The cumulative saved compute resource usage, measured in CU hours.
	//
	// example:
	//
	// 14.5
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// The saved compute resource usage on the previous statistical day, measured in CU hours.
	//
	// example:
	//
	// 2.8
	SavedCuLastDay *float64 `json:"savedCuLastDay,omitempty" xml:"savedCuLastDay,omitempty"`
	// The cumulative job computing time saved, in seconds.
	//
	// example:
	//
	// 4800
	SavedTime *int64 `json:"savedTime,omitempty" xml:"savedTime,omitempty"`
	// The job computing time saved on the previous statistical day, in seconds.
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
	// The storage space occupied by the materialized view, in bytes.
	//
	// example:
	//
	// 1048576
	Size *int64 `json:"size,omitempty" xml:"size,omitempty"`
	// The creation status. Valid values: CREATED: Created. CREATING: Creating. NOT_CREATE: Not created. UNKNOWN: Unknown.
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

func (s GetMaterializedViewResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetMaterializedViewResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetMaterializedViewResponseBodyData) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *GetMaterializedViewResponseBodyData) GetEnableAutoRefresh() *bool {
	return s.EnableAutoRefresh
}

func (s *GetMaterializedViewResponseBodyData) GetId() *string {
	return s.Id
}

func (s *GetMaterializedViewResponseBodyData) GetIsPartitioned() *bool {
	return s.IsPartitioned
}

func (s *GetMaterializedViewResponseBodyData) GetLastDDLTime() *int64 {
	return s.LastDDLTime
}

func (s *GetMaterializedViewResponseBodyData) GetLastModifyTime() *int64 {
	return s.LastModifyTime
}

func (s *GetMaterializedViewResponseBodyData) GetLastRefreshBeginTime() *int64 {
	return s.LastRefreshBeginTime
}

func (s *GetMaterializedViewResponseBodyData) GetLastRefreshEndTime() *int64 {
	return s.LastRefreshEndTime
}

func (s *GetMaterializedViewResponseBodyData) GetLifeCycle() *string {
	return s.LifeCycle
}

func (s *GetMaterializedViewResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetMaterializedViewResponseBodyData) GetOwner() *string {
	return s.Owner
}

func (s *GetMaterializedViewResponseBodyData) GetProject() *string {
	return s.Project
}

func (s *GetMaterializedViewResponseBodyData) GetQuery() *string {
	return s.Query
}

func (s *GetMaterializedViewResponseBodyData) GetRefreshCron() *string {
	return s.RefreshCron
}

func (s *GetMaterializedViewResponseBodyData) GetRefreshHistory() []*GetMaterializedViewResponseBodyDataRefreshHistory {
	return s.RefreshHistory
}

func (s *GetMaterializedViewResponseBodyData) GetRefreshIntervalMinutes() *int64 {
	return s.RefreshIntervalMinutes
}

func (s *GetMaterializedViewResponseBodyData) GetRowCount() *int64 {
	return s.RowCount
}

func (s *GetMaterializedViewResponseBodyData) GetSavedCalculation() *int64 {
	return s.SavedCalculation
}

func (s *GetMaterializedViewResponseBodyData) GetSavedCalculationLastDay() *int64 {
	return s.SavedCalculationLastDay
}

func (s *GetMaterializedViewResponseBodyData) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *GetMaterializedViewResponseBodyData) GetSavedCuLastDay() *float64 {
	return s.SavedCuLastDay
}

func (s *GetMaterializedViewResponseBodyData) GetSavedTime() *int64 {
	return s.SavedTime
}

func (s *GetMaterializedViewResponseBodyData) GetSavedTimeLastDay() *int64 {
	return s.SavedTimeLastDay
}

func (s *GetMaterializedViewResponseBodyData) GetSchema() *string {
	return s.Schema
}

func (s *GetMaterializedViewResponseBodyData) GetSize() *int64 {
	return s.Size
}

func (s *GetMaterializedViewResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetMaterializedViewResponseBodyData) GetUsedCount() *int64 {
	return s.UsedCount
}

func (s *GetMaterializedViewResponseBodyData) GetUsedCountLastDay() *int64 {
	return s.UsedCountLastDay
}

func (s *GetMaterializedViewResponseBodyData) SetCreateTime(v int64) *GetMaterializedViewResponseBodyData {
	s.CreateTime = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetEnableAutoRefresh(v bool) *GetMaterializedViewResponseBodyData {
	s.EnableAutoRefresh = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetId(v string) *GetMaterializedViewResponseBodyData {
	s.Id = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetIsPartitioned(v bool) *GetMaterializedViewResponseBodyData {
	s.IsPartitioned = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetLastDDLTime(v int64) *GetMaterializedViewResponseBodyData {
	s.LastDDLTime = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetLastModifyTime(v int64) *GetMaterializedViewResponseBodyData {
	s.LastModifyTime = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetLastRefreshBeginTime(v int64) *GetMaterializedViewResponseBodyData {
	s.LastRefreshBeginTime = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetLastRefreshEndTime(v int64) *GetMaterializedViewResponseBodyData {
	s.LastRefreshEndTime = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetLifeCycle(v string) *GetMaterializedViewResponseBodyData {
	s.LifeCycle = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetName(v string) *GetMaterializedViewResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetOwner(v string) *GetMaterializedViewResponseBodyData {
	s.Owner = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetProject(v string) *GetMaterializedViewResponseBodyData {
	s.Project = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetQuery(v string) *GetMaterializedViewResponseBodyData {
	s.Query = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetRefreshCron(v string) *GetMaterializedViewResponseBodyData {
	s.RefreshCron = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetRefreshHistory(v []*GetMaterializedViewResponseBodyDataRefreshHistory) *GetMaterializedViewResponseBodyData {
	s.RefreshHistory = v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetRefreshIntervalMinutes(v int64) *GetMaterializedViewResponseBodyData {
	s.RefreshIntervalMinutes = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetRowCount(v int64) *GetMaterializedViewResponseBodyData {
	s.RowCount = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetSavedCalculation(v int64) *GetMaterializedViewResponseBodyData {
	s.SavedCalculation = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetSavedCalculationLastDay(v int64) *GetMaterializedViewResponseBodyData {
	s.SavedCalculationLastDay = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetSavedCu(v float64) *GetMaterializedViewResponseBodyData {
	s.SavedCu = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetSavedCuLastDay(v float64) *GetMaterializedViewResponseBodyData {
	s.SavedCuLastDay = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetSavedTime(v int64) *GetMaterializedViewResponseBodyData {
	s.SavedTime = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetSavedTimeLastDay(v int64) *GetMaterializedViewResponseBodyData {
	s.SavedTimeLastDay = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetSchema(v string) *GetMaterializedViewResponseBodyData {
	s.Schema = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetSize(v int64) *GetMaterializedViewResponseBodyData {
	s.Size = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetStatus(v string) *GetMaterializedViewResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetUsedCount(v int64) *GetMaterializedViewResponseBodyData {
	s.UsedCount = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) SetUsedCountLastDay(v int64) *GetMaterializedViewResponseBodyData {
	s.UsedCountLastDay = &v
	return s
}

func (s *GetMaterializedViewResponseBodyData) Validate() error {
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

type GetMaterializedViewResponseBodyDataRefreshHistory struct {
	// The end time of the refresh, represented as a Unix timestamp in seconds.
	//
	// example:
	//
	// 1795132800
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The instance ID of the refresh job.
	//
	// example:
	//
	// 20261120000000000g1a2b3c4
	InstId *string `json:"instId,omitempty" xml:"instId,omitempty"`
	// The start time of the refresh, represented as a Unix timestamp in seconds.
	//
	// example:
	//
	// 1795132800
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// The execution status of the refresh job.
	//
	// example:
	//
	// Success
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s GetMaterializedViewResponseBodyDataRefreshHistory) String() string {
	return dara.Prettify(s)
}

func (s GetMaterializedViewResponseBodyDataRefreshHistory) GoString() string {
	return s.String()
}

func (s *GetMaterializedViewResponseBodyDataRefreshHistory) GetEndTime() *int64 {
	return s.EndTime
}

func (s *GetMaterializedViewResponseBodyDataRefreshHistory) GetInstId() *string {
	return s.InstId
}

func (s *GetMaterializedViewResponseBodyDataRefreshHistory) GetStartTime() *int64 {
	return s.StartTime
}

func (s *GetMaterializedViewResponseBodyDataRefreshHistory) GetStatus() *string {
	return s.Status
}

func (s *GetMaterializedViewResponseBodyDataRefreshHistory) SetEndTime(v int64) *GetMaterializedViewResponseBodyDataRefreshHistory {
	s.EndTime = &v
	return s
}

func (s *GetMaterializedViewResponseBodyDataRefreshHistory) SetInstId(v string) *GetMaterializedViewResponseBodyDataRefreshHistory {
	s.InstId = &v
	return s
}

func (s *GetMaterializedViewResponseBodyDataRefreshHistory) SetStartTime(v int64) *GetMaterializedViewResponseBodyDataRefreshHistory {
	s.StartTime = &v
	return s
}

func (s *GetMaterializedViewResponseBodyDataRefreshHistory) SetStatus(v string) *GetMaterializedViewResponseBodyDataRefreshHistory {
	s.Status = &v
	return s
}

func (s *GetMaterializedViewResponseBodyDataRefreshHistory) Validate() error {
	return dara.Validate(s)
}
