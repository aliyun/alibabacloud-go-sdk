// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoMvByProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListAutoMvByProjectResponseBodyData) *ListAutoMvByProjectResponseBody
	GetData() *ListAutoMvByProjectResponseBodyData
	SetErrorCode(v string) *ListAutoMvByProjectResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListAutoMvByProjectResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListAutoMvByProjectResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListAutoMvByProjectResponseBody
	GetRequestId() *string
}

type ListAutoMvByProjectResponseBody struct {
	// The list of automatic materialized view benefits and the pagination information.
	Data *ListAutoMvByProjectResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s ListAutoMvByProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAutoMvByProjectResponseBody) GoString() string {
	return s.String()
}

func (s *ListAutoMvByProjectResponseBody) GetData() *ListAutoMvByProjectResponseBodyData {
	return s.Data
}

func (s *ListAutoMvByProjectResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListAutoMvByProjectResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListAutoMvByProjectResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListAutoMvByProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAutoMvByProjectResponseBody) SetData(v *ListAutoMvByProjectResponseBodyData) *ListAutoMvByProjectResponseBody {
	s.Data = v
	return s
}

func (s *ListAutoMvByProjectResponseBody) SetErrorCode(v string) *ListAutoMvByProjectResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListAutoMvByProjectResponseBody) SetErrorMsg(v string) *ListAutoMvByProjectResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListAutoMvByProjectResponseBody) SetHttpCode(v int32) *ListAutoMvByProjectResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListAutoMvByProjectResponseBody) SetRequestId(v string) *ListAutoMvByProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAutoMvByProjectResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAutoMvByProjectResponseBodyData struct {
	// The benefit records of automatic materialized views that meet the query conditions.
	AutoMvInfoList []*ListAutoMvByProjectResponseBodyDataAutoMvInfoList `json:"autoMvInfoList,omitempty" xml:"autoMvInfoList,omitempty" type:"Repeated"`
	// The page number of the current query.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page in the current query.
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

func (s ListAutoMvByProjectResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAutoMvByProjectResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAutoMvByProjectResponseBodyData) GetAutoMvInfoList() []*ListAutoMvByProjectResponseBodyDataAutoMvInfoList {
	return s.AutoMvInfoList
}

func (s *ListAutoMvByProjectResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListAutoMvByProjectResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAutoMvByProjectResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListAutoMvByProjectResponseBodyData) SetAutoMvInfoList(v []*ListAutoMvByProjectResponseBodyDataAutoMvInfoList) *ListAutoMvByProjectResponseBodyData {
	s.AutoMvInfoList = v
	return s
}

func (s *ListAutoMvByProjectResponseBodyData) SetPageNumber(v int64) *ListAutoMvByProjectResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListAutoMvByProjectResponseBodyData) SetPageSize(v int64) *ListAutoMvByProjectResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListAutoMvByProjectResponseBodyData) SetTotalCount(v int64) *ListAutoMvByProjectResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListAutoMvByProjectResponseBodyData) Validate() error {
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

type ListAutoMvByProjectResponseBodyDataAutoMvInfoList struct {
	// The amount of storage occupied by the view. The unit is specified by costStorageUnit.
	//
	// example:
	//
	// 5
	CostStorage *float64 `json:"costStorage,omitempty" xml:"costStorage,omitempty"`
	// The unit of the storage occupied by the view.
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
	// The time when the view was created. The value is a UNIX timestamp in seconds.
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
	// The amount of computation data saved. The unit is specified by savedCalculationUnit.
	//
	// example:
	//
	// 180
	SavedCalculation *float64 `json:"savedCalculation,omitempty" xml:"savedCalculation,omitempty"`
	// The unit of the saved computation data.
	//
	// example:
	//
	// GB
	SavedCalculationUnit *string `json:"savedCalculationUnit,omitempty" xml:"savedCalculationUnit,omitempty"`
	// The amount of compute resources saved by using the automatic materialized view. Unit: CU hours.
	//
	// example:
	//
	// 23.5
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// The job computation time saved. Unit: seconds.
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

func (s ListAutoMvByProjectResponseBodyDataAutoMvInfoList) String() string {
	return dara.Prettify(s)
}

func (s ListAutoMvByProjectResponseBodyDataAutoMvInfoList) GoString() string {
	return s.String()
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) GetCostStorage() *float64 {
	return s.CostStorage
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) GetCostStorageUnit() *string {
	return s.CostStorageUnit
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) GetCount() *int64 {
	return s.Count
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) GetMv() *string {
	return s.Mv
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) GetProject() *string {
	return s.Project
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) GetSavedCalculation() *float64 {
	return s.SavedCalculation
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) GetSavedCalculationUnit() *string {
	return s.SavedCalculationUnit
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) GetSavedTime() *float64 {
	return s.SavedTime
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) GetSchema() *string {
	return s.Schema
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) SetCostStorage(v float64) *ListAutoMvByProjectResponseBodyDataAutoMvInfoList {
	s.CostStorage = &v
	return s
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) SetCostStorageUnit(v string) *ListAutoMvByProjectResponseBodyDataAutoMvInfoList {
	s.CostStorageUnit = &v
	return s
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) SetCount(v int64) *ListAutoMvByProjectResponseBodyDataAutoMvInfoList {
	s.Count = &v
	return s
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) SetCreateTime(v int64) *ListAutoMvByProjectResponseBodyDataAutoMvInfoList {
	s.CreateTime = &v
	return s
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) SetMv(v string) *ListAutoMvByProjectResponseBodyDataAutoMvInfoList {
	s.Mv = &v
	return s
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) SetProject(v string) *ListAutoMvByProjectResponseBodyDataAutoMvInfoList {
	s.Project = &v
	return s
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) SetSavedCalculation(v float64) *ListAutoMvByProjectResponseBodyDataAutoMvInfoList {
	s.SavedCalculation = &v
	return s
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) SetSavedCalculationUnit(v string) *ListAutoMvByProjectResponseBodyDataAutoMvInfoList {
	s.SavedCalculationUnit = &v
	return s
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) SetSavedCu(v float64) *ListAutoMvByProjectResponseBodyDataAutoMvInfoList {
	s.SavedCu = &v
	return s
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) SetSavedTime(v float64) *ListAutoMvByProjectResponseBodyDataAutoMvInfoList {
	s.SavedTime = &v
	return s
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) SetSchema(v string) *ListAutoMvByProjectResponseBodyDataAutoMvInfoList {
	s.Schema = &v
	return s
}

func (s *ListAutoMvByProjectResponseBodyDataAutoMvInfoList) Validate() error {
	return dara.Validate(s)
}
