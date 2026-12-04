// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoMvResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListAutoMvResponseBodyData) *ListAutoMvResponseBody
	GetData() *ListAutoMvResponseBodyData
	SetErrorCode(v string) *ListAutoMvResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListAutoMvResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListAutoMvResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListAutoMvResponseBody
	GetRequestId() *string
}

type ListAutoMvResponseBody struct {
	// The automatic materialized view benefit list and pagination information.
	Data *ListAutoMvResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s ListAutoMvResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAutoMvResponseBody) GoString() string {
	return s.String()
}

func (s *ListAutoMvResponseBody) GetData() *ListAutoMvResponseBodyData {
	return s.Data
}

func (s *ListAutoMvResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListAutoMvResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListAutoMvResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListAutoMvResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAutoMvResponseBody) SetData(v *ListAutoMvResponseBodyData) *ListAutoMvResponseBody {
	s.Data = v
	return s
}

func (s *ListAutoMvResponseBody) SetErrorCode(v string) *ListAutoMvResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListAutoMvResponseBody) SetErrorMsg(v string) *ListAutoMvResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListAutoMvResponseBody) SetHttpCode(v int32) *ListAutoMvResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListAutoMvResponseBody) SetRequestId(v string) *ListAutoMvResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAutoMvResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAutoMvResponseBodyData struct {
	// The automatic materialized view benefit records that meet the query conditions.
	AutoMvInfoList []*ListAutoMvResponseBodyDataAutoMvInfoList `json:"autoMvInfoList,omitempty" xml:"autoMvInfoList,omitempty" type:"Repeated"`
	// The page number of the current query.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page for the current query.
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

func (s ListAutoMvResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAutoMvResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAutoMvResponseBodyData) GetAutoMvInfoList() []*ListAutoMvResponseBodyDataAutoMvInfoList {
	return s.AutoMvInfoList
}

func (s *ListAutoMvResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListAutoMvResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAutoMvResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListAutoMvResponseBodyData) SetAutoMvInfoList(v []*ListAutoMvResponseBodyDataAutoMvInfoList) *ListAutoMvResponseBodyData {
	s.AutoMvInfoList = v
	return s
}

func (s *ListAutoMvResponseBodyData) SetPageNumber(v int64) *ListAutoMvResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListAutoMvResponseBodyData) SetPageSize(v int64) *ListAutoMvResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListAutoMvResponseBodyData) SetTotalCount(v int64) *ListAutoMvResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListAutoMvResponseBodyData) Validate() error {
	if s.AutoMvInfoList != nil {
		for _, item := range s.AutoMvInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAutoMvResponseBodyDataAutoMvInfoList struct {
	// The storage space occupied by the view. For the unit, see costStorageUnit.
	//
	// example:
	//
	// 5
	CostStorage *float64 `json:"costStorage,omitempty" xml:"costStorage,omitempty"`
	// The unit of the storage space occupied by the view.
	//
	// example:
	//
	// GB
	CostStorageUnit *string `json:"costStorageUnit,omitempty" xml:"costStorageUnit,omitempty"`
	// The number of times the automatic materialized view is used to accelerate jobs.
	//
	// example:
	//
	// 12
	Count *int64 `json:"count,omitempty" xml:"count,omitempty"`
	// The creation time of the view, represented as a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1764547200
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The name of the automatic materialized view.
	//
	// example:
	//
	// mv_sales_daily
	Mv *string `json:"mv,omitempty" xml:"mv,omitempty"`
	// The name of the MaxCompute project.
	//
	// example:
	//
	// example_project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The amount of computed data saved. For the unit, see savedCalculationUnit.
	//
	// example:
	//
	// 180
	SavedCalculation *float64 `json:"savedCalculation,omitempty" xml:"savedCalculation,omitempty"`
	// The unit of the saved computed data.
	//
	// example:
	//
	// GB
	SavedCalculationUnit *string `json:"savedCalculationUnit,omitempty" xml:"savedCalculationUnit,omitempty"`
	// The amount of compute resources saved by the automatic materialized view, in CU hours.
	//
	// example:
	//
	// 23.5
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// The job computation time saved, in seconds.
	//
	// example:
	//
	// 4800
	SavedTime *float64 `json:"savedTime,omitempty" xml:"savedTime,omitempty"`
	// The name of the schema to which the view belongs.
	//
	// example:
	//
	// default
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
}

func (s ListAutoMvResponseBodyDataAutoMvInfoList) String() string {
	return dara.Prettify(s)
}

func (s ListAutoMvResponseBodyDataAutoMvInfoList) GoString() string {
	return s.String()
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) GetCostStorage() *float64 {
	return s.CostStorage
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) GetCostStorageUnit() *string {
	return s.CostStorageUnit
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) GetCount() *int64 {
	return s.Count
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) GetMv() *string {
	return s.Mv
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) GetProject() *string {
	return s.Project
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) GetSavedCalculation() *float64 {
	return s.SavedCalculation
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) GetSavedCalculationUnit() *string {
	return s.SavedCalculationUnit
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) GetSavedTime() *float64 {
	return s.SavedTime
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) GetSchema() *string {
	return s.Schema
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) SetCostStorage(v float64) *ListAutoMvResponseBodyDataAutoMvInfoList {
	s.CostStorage = &v
	return s
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) SetCostStorageUnit(v string) *ListAutoMvResponseBodyDataAutoMvInfoList {
	s.CostStorageUnit = &v
	return s
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) SetCount(v int64) *ListAutoMvResponseBodyDataAutoMvInfoList {
	s.Count = &v
	return s
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) SetCreateTime(v int64) *ListAutoMvResponseBodyDataAutoMvInfoList {
	s.CreateTime = &v
	return s
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) SetMv(v string) *ListAutoMvResponseBodyDataAutoMvInfoList {
	s.Mv = &v
	return s
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) SetProject(v string) *ListAutoMvResponseBodyDataAutoMvInfoList {
	s.Project = &v
	return s
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) SetSavedCalculation(v float64) *ListAutoMvResponseBodyDataAutoMvInfoList {
	s.SavedCalculation = &v
	return s
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) SetSavedCalculationUnit(v string) *ListAutoMvResponseBodyDataAutoMvInfoList {
	s.SavedCalculationUnit = &v
	return s
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) SetSavedCu(v float64) *ListAutoMvResponseBodyDataAutoMvInfoList {
	s.SavedCu = &v
	return s
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) SetSavedTime(v float64) *ListAutoMvResponseBodyDataAutoMvInfoList {
	s.SavedTime = &v
	return s
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) SetSchema(v string) *ListAutoMvResponseBodyDataAutoMvInfoList {
	s.Schema = &v
	return s
}

func (s *ListAutoMvResponseBodyDataAutoMvInfoList) Validate() error {
	return dara.Validate(s)
}
