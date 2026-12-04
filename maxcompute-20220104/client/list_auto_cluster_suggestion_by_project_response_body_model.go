// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterSuggestionByProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListAutoClusterSuggestionByProjectResponseBodyData) *ListAutoClusterSuggestionByProjectResponseBody
	GetData() *ListAutoClusterSuggestionByProjectResponseBodyData
	SetErrorCode(v string) *ListAutoClusterSuggestionByProjectResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListAutoClusterSuggestionByProjectResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListAutoClusterSuggestionByProjectResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListAutoClusterSuggestionByProjectResponseBody
	GetRequestId() *string
}

type ListAutoClusterSuggestionByProjectResponseBody struct {
	// The auto-clustering recommendations for the project.
	Data *ListAutoClusterSuggestionByProjectResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code returned if the request fails.
	//
	// example:
	//
	// InvalidArgument
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message returned if the request fails.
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
	// The ID of the request. You can use the ID to troubleshoot issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListAutoClusterSuggestionByProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterSuggestionByProjectResponseBody) GoString() string {
	return s.String()
}

func (s *ListAutoClusterSuggestionByProjectResponseBody) GetData() *ListAutoClusterSuggestionByProjectResponseBodyData {
	return s.Data
}

func (s *ListAutoClusterSuggestionByProjectResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListAutoClusterSuggestionByProjectResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListAutoClusterSuggestionByProjectResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListAutoClusterSuggestionByProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAutoClusterSuggestionByProjectResponseBody) SetData(v *ListAutoClusterSuggestionByProjectResponseBodyData) *ListAutoClusterSuggestionByProjectResponseBody {
	s.Data = v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBody) SetErrorCode(v string) *ListAutoClusterSuggestionByProjectResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBody) SetErrorMsg(v string) *ListAutoClusterSuggestionByProjectResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBody) SetHttpCode(v int32) *ListAutoClusterSuggestionByProjectResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBody) SetRequestId(v string) *ListAutoClusterSuggestionByProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAutoClusterSuggestionByProjectResponseBodyData struct {
	// The list of auto-clustering records on the current page.
	AutoClusterList []*ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList `json:"autoClusterList,omitempty" xml:"autoClusterList,omitempty" type:"Repeated"`
	// The page number. Pages start from page 1. Default value: 1.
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

func (s ListAutoClusterSuggestionByProjectResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterSuggestionByProjectResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyData) GetAutoClusterList() []*ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList {
	return s.AutoClusterList
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyData) SetAutoClusterList(v []*ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) *ListAutoClusterSuggestionByProjectResponseBodyData {
	s.AutoClusterList = v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyData) SetPageNumber(v int64) *ListAutoClusterSuggestionByProjectResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyData) SetPageSize(v int64) *ListAutoClusterSuggestionByProjectResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyData) SetTotalCount(v int64) *ListAutoClusterSuggestionByProjectResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyData) Validate() error {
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

type ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList struct {
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on this field. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 24
	BenefitJobCount *int32 `json:"benefitJobCount,omitempty" xml:"benefitJobCount,omitempty"`
	// The number of buckets in the cluster.
	//
	// example:
	//
	// 32
	BucketNum *int64 `json:"bucketNum,omitempty" xml:"bucketNum,omitempty"`
	// The list of cluster key column names.
	ClusterKey []*string `json:"clusterKey,omitempty" xml:"clusterKey,omitempty" type:"Repeated"`
	// The recommended clustering type. A value of hash indicates hash clustering.
	//
	// example:
	//
	// hash
	ClusterType *string `json:"clusterType,omitempty" xml:"clusterType,omitempty"`
	// The observation interval used to generate the recommendation. The returned value starts with the number of observation days.
	//
	// example:
	//
	// 14 days in 20261001 - 20261014
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// The name of the MaxCompute project.
	//
	// example:
	//
	// analytics_prod
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on this field. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 8.5
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// The estimated net savings in shuffle data volume, in GB. This value is calculated by subtracting the increase on the write side from the savings on the read side.
	//
	// example:
	//
	// 9.75
	SavedShuffle *float64 `json:"savedShuffle,omitempty" xml:"savedShuffle,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on this field. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 15.5
	SavedTime *float64 `json:"savedTime,omitempty" xml:"savedTime,omitempty"`
	// The name of the schema to which the table belongs.
	//
	// example:
	//
	// sales
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
	// The recommendation score. The base score is 5. Points are deducted based on related jobs and observation data. A higher score indicates a higher priority for review.
	//
	// example:
	//
	// 4
	Score *int32 `json:"score,omitempty" xml:"score,omitempty"`
	// The list of sort column names in the cluster.
	SortKey []*string `json:"sortKey,omitempty" xml:"sortKey,omitempty" type:"Repeated"`
	// The name of the MaxCompute table.
	//
	// example:
	//
	// order_detail
	Table *string `json:"table,omitempty" xml:"table,omitempty"`
}

func (s ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) GoString() string {
	return s.String()
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) GetBenefitJobCount() *int32 {
	return s.BenefitJobCount
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) GetBucketNum() *int64 {
	return s.BucketNum
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) GetClusterKey() []*string {
	return s.ClusterKey
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) GetClusterType() *string {
	return s.ClusterType
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) GetDate() *string {
	return s.Date
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) GetProject() *string {
	return s.Project
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) GetSavedShuffle() *float64 {
	return s.SavedShuffle
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) GetSavedTime() *float64 {
	return s.SavedTime
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) GetSchema() *string {
	return s.Schema
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) GetScore() *int32 {
	return s.Score
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) GetSortKey() []*string {
	return s.SortKey
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) GetTable() *string {
	return s.Table
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) SetBenefitJobCount(v int32) *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList {
	s.BenefitJobCount = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) SetBucketNum(v int64) *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList {
	s.BucketNum = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) SetClusterKey(v []*string) *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList {
	s.ClusterKey = v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) SetClusterType(v string) *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList {
	s.ClusterType = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) SetDate(v string) *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList {
	s.Date = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) SetProject(v string) *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList {
	s.Project = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) SetSavedCu(v float64) *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList {
	s.SavedCu = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) SetSavedShuffle(v float64) *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList {
	s.SavedShuffle = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) SetSavedTime(v float64) *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList {
	s.SavedTime = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) SetSchema(v string) *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList {
	s.Schema = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) SetScore(v int32) *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList {
	s.Score = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) SetSortKey(v []*string) *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList {
	s.SortKey = v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) SetTable(v string) *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList {
	s.Table = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponseBodyDataAutoClusterList) Validate() error {
	return dara.Validate(s)
}
