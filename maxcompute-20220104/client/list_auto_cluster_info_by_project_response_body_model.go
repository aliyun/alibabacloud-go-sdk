// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterInfoByProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListAutoClusterInfoByProjectResponseBodyData) *ListAutoClusterInfoByProjectResponseBody
	GetData() *ListAutoClusterInfoByProjectResponseBodyData
	SetErrorCode(v string) *ListAutoClusterInfoByProjectResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListAutoClusterInfoByProjectResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListAutoClusterInfoByProjectResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListAutoClusterInfoByProjectResponseBody
	GetRequestId() *string
}

type ListAutoClusterInfoByProjectResponseBody struct {
	// The results of listing tables that have actual benefit records of auto-clustering in the project.
	Data *ListAutoClusterInfoByProjectResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s ListAutoClusterInfoByProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterInfoByProjectResponseBody) GoString() string {
	return s.String()
}

func (s *ListAutoClusterInfoByProjectResponseBody) GetData() *ListAutoClusterInfoByProjectResponseBodyData {
	return s.Data
}

func (s *ListAutoClusterInfoByProjectResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListAutoClusterInfoByProjectResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListAutoClusterInfoByProjectResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListAutoClusterInfoByProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAutoClusterInfoByProjectResponseBody) SetData(v *ListAutoClusterInfoByProjectResponseBodyData) *ListAutoClusterInfoByProjectResponseBody {
	s.Data = v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBody) SetErrorCode(v string) *ListAutoClusterInfoByProjectResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBody) SetErrorMsg(v string) *ListAutoClusterInfoByProjectResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBody) SetHttpCode(v int32) *ListAutoClusterInfoByProjectResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBody) SetRequestId(v string) *ListAutoClusterInfoByProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAutoClusterInfoByProjectResponseBodyData struct {
	// The list of auto-clustering records on the current page.
	AutoClusterList []*ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList `json:"autoClusterList,omitempty" xml:"autoClusterList,omitempty" type:"Repeated"`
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

func (s ListAutoClusterInfoByProjectResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterInfoByProjectResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAutoClusterInfoByProjectResponseBodyData) GetAutoClusterList() []*ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList {
	return s.AutoClusterList
}

func (s *ListAutoClusterInfoByProjectResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListAutoClusterInfoByProjectResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAutoClusterInfoByProjectResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListAutoClusterInfoByProjectResponseBodyData) SetAutoClusterList(v []*ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) *ListAutoClusterInfoByProjectResponseBodyData {
	s.AutoClusterList = v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBodyData) SetPageNumber(v int64) *ListAutoClusterInfoByProjectResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBodyData) SetPageSize(v int64) *ListAutoClusterInfoByProjectResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBodyData) SetTotalCount(v int64) *ListAutoClusterInfoByProjectResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBodyData) Validate() error {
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

type ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList struct {
	// The number of jobs that benefit from auto-clustering in the benefit statistics.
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
	// The amount of computing resources saved by auto-clustering, in CU hours.
	//
	// example:
	//
	// 12.5
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// The amount of shuffle data saved by auto-clustering, in GB.
	//
	// example:
	//
	// 9.75
	SavedShuffle *float64 `json:"savedShuffle,omitempty" xml:"savedShuffle,omitempty"`
	// The job execution time saved by auto-clustering, in seconds.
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

func (s ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) GoString() string {
	return s.String()
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) GetBenefitJobCount() *int32 {
	return s.BenefitJobCount
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) GetBucketNum() *int64 {
	return s.BucketNum
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) GetClusterKey() []*string {
	return s.ClusterKey
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) GetClusterType() *string {
	return s.ClusterType
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) GetDate() *string {
	return s.Date
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) GetProject() *string {
	return s.Project
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) GetSavedShuffle() *float64 {
	return s.SavedShuffle
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) GetSavedTime() *float64 {
	return s.SavedTime
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) GetSchema() *string {
	return s.Schema
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) GetScore() *int32 {
	return s.Score
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) GetSortKey() []*string {
	return s.SortKey
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) GetTable() *string {
	return s.Table
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) SetBenefitJobCount(v int32) *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList {
	s.BenefitJobCount = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) SetBucketNum(v int64) *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList {
	s.BucketNum = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) SetClusterKey(v []*string) *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList {
	s.ClusterKey = v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) SetClusterType(v string) *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList {
	s.ClusterType = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) SetDate(v string) *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList {
	s.Date = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) SetProject(v string) *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList {
	s.Project = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) SetSavedCu(v float64) *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList {
	s.SavedCu = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) SetSavedShuffle(v float64) *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList {
	s.SavedShuffle = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) SetSavedTime(v float64) *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList {
	s.SavedTime = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) SetSchema(v string) *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList {
	s.Schema = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) SetScore(v int32) *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList {
	s.Score = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) SetSortKey(v []*string) *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList {
	s.SortKey = v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) SetTable(v string) *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList {
	s.Table = &v
	return s
}

func (s *ListAutoClusterInfoByProjectResponseBodyDataAutoClusterList) Validate() error {
	return dara.Validate(s)
}
