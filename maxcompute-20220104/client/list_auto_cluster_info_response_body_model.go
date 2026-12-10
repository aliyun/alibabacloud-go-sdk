// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListAutoClusterInfoResponseBodyData) *ListAutoClusterInfoResponseBody
	GetData() *ListAutoClusterInfoResponseBodyData
	SetErrorCode(v string) *ListAutoClusterInfoResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListAutoClusterInfoResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListAutoClusterInfoResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListAutoClusterInfoResponseBody
	GetRequestId() *string
}

type ListAutoClusterInfoResponseBody struct {
	// The result of listing tables with automatic clustering benefit records in the tenant.
	Data *ListAutoClusterInfoResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique identifier of the API request. You can provide this identifier when you troubleshoot call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListAutoClusterInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterInfoResponseBody) GoString() string {
	return s.String()
}

func (s *ListAutoClusterInfoResponseBody) GetData() *ListAutoClusterInfoResponseBodyData {
	return s.Data
}

func (s *ListAutoClusterInfoResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListAutoClusterInfoResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListAutoClusterInfoResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListAutoClusterInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAutoClusterInfoResponseBody) SetData(v *ListAutoClusterInfoResponseBodyData) *ListAutoClusterInfoResponseBody {
	s.Data = v
	return s
}

func (s *ListAutoClusterInfoResponseBody) SetErrorCode(v string) *ListAutoClusterInfoResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListAutoClusterInfoResponseBody) SetErrorMsg(v string) *ListAutoClusterInfoResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListAutoClusterInfoResponseBody) SetHttpCode(v int32) *ListAutoClusterInfoResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListAutoClusterInfoResponseBody) SetRequestId(v string) *ListAutoClusterInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAutoClusterInfoResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAutoClusterInfoResponseBodyData struct {
	// The list of automatic clustering records on the current page.
	AutoClusterList []*ListAutoClusterInfoResponseBodyDataAutoClusterList `json:"autoClusterList,omitempty" xml:"autoClusterList,omitempty" type:"Repeated"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The total number of records that match the current query conditions.
	//
	// example:
	//
	// 32
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListAutoClusterInfoResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterInfoResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAutoClusterInfoResponseBodyData) GetAutoClusterList() []*ListAutoClusterInfoResponseBodyDataAutoClusterList {
	return s.AutoClusterList
}

func (s *ListAutoClusterInfoResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListAutoClusterInfoResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAutoClusterInfoResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListAutoClusterInfoResponseBodyData) SetAutoClusterList(v []*ListAutoClusterInfoResponseBodyDataAutoClusterList) *ListAutoClusterInfoResponseBodyData {
	s.AutoClusterList = v
	return s
}

func (s *ListAutoClusterInfoResponseBodyData) SetPageNumber(v int64) *ListAutoClusterInfoResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListAutoClusterInfoResponseBodyData) SetPageSize(v int64) *ListAutoClusterInfoResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListAutoClusterInfoResponseBodyData) SetTotalCount(v int64) *ListAutoClusterInfoResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListAutoClusterInfoResponseBodyData) Validate() error {
	if s.AutoClusterList != nil {
		for _, item := range s.AutoClusterList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAutoClusterInfoResponseBodyDataAutoClusterList struct {
	// The number of jobs that benefit from automatic clustering in the benefit statistics.
	//
	// example:
	//
	// 12
	BenefitJobCount *int32 `json:"benefitJobCount,omitempty" xml:"benefitJobCount,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on this field. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 64
	BucketNum *int64 `json:"bucketNum,omitempty" xml:"bucketNum,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on this field.
	ClusterKey []*string `json:"clusterKey,omitempty" xml:"clusterKey,omitempty" type:"Repeated"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on this field. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// hash
	ClusterType *string `json:"clusterType,omitempty" xml:"clusterType,omitempty"`
	// The date when the clustering configuration of the table was last adjusted. The format is yyyyMMdd.
	//
	// example:
	//
	// 20251123
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// The name of the MaxCompute project.
	//
	// example:
	//
	// analytics_prod
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The compute resources saved by automatic clustering, in CU hours.
	//
	// example:
	//
	// 12.5
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// The shuffle data volume saved by automatic clustering, in GB.
	//
	// example:
	//
	// 9.75
	SavedShuffle *float64 `json:"savedShuffle,omitempty" xml:"savedShuffle,omitempty"`
	// The job execution time saved by automatic clustering, in seconds.
	//
	// example:
	//
	// 18.25
	SavedTime *float64 `json:"savedTime,omitempty" xml:"savedTime,omitempty"`
	// The name of the schema to which the table belongs.
	//
	// example:
	//
	// sales
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on this field. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 4
	Score *int32 `json:"score,omitempty" xml:"score,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on this field.
	SortKey []*string `json:"sortKey,omitempty" xml:"sortKey,omitempty" type:"Repeated"`
	// The name of the MaxCompute table.
	//
	// example:
	//
	// order_detail
	Table *string `json:"table,omitempty" xml:"table,omitempty"`
}

func (s ListAutoClusterInfoResponseBodyDataAutoClusterList) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterInfoResponseBodyDataAutoClusterList) GoString() string {
	return s.String()
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) GetBenefitJobCount() *int32 {
	return s.BenefitJobCount
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) GetBucketNum() *int64 {
	return s.BucketNum
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) GetClusterKey() []*string {
	return s.ClusterKey
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) GetClusterType() *string {
	return s.ClusterType
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) GetDate() *string {
	return s.Date
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) GetProject() *string {
	return s.Project
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) GetSavedShuffle() *float64 {
	return s.SavedShuffle
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) GetSavedTime() *float64 {
	return s.SavedTime
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) GetSchema() *string {
	return s.Schema
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) GetScore() *int32 {
	return s.Score
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) GetSortKey() []*string {
	return s.SortKey
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) GetTable() *string {
	return s.Table
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) SetBenefitJobCount(v int32) *ListAutoClusterInfoResponseBodyDataAutoClusterList {
	s.BenefitJobCount = &v
	return s
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) SetBucketNum(v int64) *ListAutoClusterInfoResponseBodyDataAutoClusterList {
	s.BucketNum = &v
	return s
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) SetClusterKey(v []*string) *ListAutoClusterInfoResponseBodyDataAutoClusterList {
	s.ClusterKey = v
	return s
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) SetClusterType(v string) *ListAutoClusterInfoResponseBodyDataAutoClusterList {
	s.ClusterType = &v
	return s
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) SetDate(v string) *ListAutoClusterInfoResponseBodyDataAutoClusterList {
	s.Date = &v
	return s
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) SetProject(v string) *ListAutoClusterInfoResponseBodyDataAutoClusterList {
	s.Project = &v
	return s
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) SetSavedCu(v float64) *ListAutoClusterInfoResponseBodyDataAutoClusterList {
	s.SavedCu = &v
	return s
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) SetSavedShuffle(v float64) *ListAutoClusterInfoResponseBodyDataAutoClusterList {
	s.SavedShuffle = &v
	return s
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) SetSavedTime(v float64) *ListAutoClusterInfoResponseBodyDataAutoClusterList {
	s.SavedTime = &v
	return s
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) SetSchema(v string) *ListAutoClusterInfoResponseBodyDataAutoClusterList {
	s.Schema = &v
	return s
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) SetScore(v int32) *ListAutoClusterInfoResponseBodyDataAutoClusterList {
	s.Score = &v
	return s
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) SetSortKey(v []*string) *ListAutoClusterInfoResponseBodyDataAutoClusterList {
	s.SortKey = v
	return s
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) SetTable(v string) *ListAutoClusterInfoResponseBodyDataAutoClusterList {
	s.Table = &v
	return s
}

func (s *ListAutoClusterInfoResponseBodyDataAutoClusterList) Validate() error {
	return dara.Validate(s)
}
