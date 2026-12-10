// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterSuggestionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListAutoClusterSuggestionResponseBodyData) *ListAutoClusterSuggestionResponseBody
	GetData() *ListAutoClusterSuggestionResponseBodyData
	SetErrorCode(v string) *ListAutoClusterSuggestionResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListAutoClusterSuggestionResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListAutoClusterSuggestionResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListAutoClusterSuggestionResponseBody
	GetRequestId() *string
}

type ListAutoClusterSuggestionResponseBody struct {
	// The automatic clustering suggestions for the tenant.
	Data *ListAutoClusterSuggestionResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s ListAutoClusterSuggestionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterSuggestionResponseBody) GoString() string {
	return s.String()
}

func (s *ListAutoClusterSuggestionResponseBody) GetData() *ListAutoClusterSuggestionResponseBodyData {
	return s.Data
}

func (s *ListAutoClusterSuggestionResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListAutoClusterSuggestionResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListAutoClusterSuggestionResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListAutoClusterSuggestionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAutoClusterSuggestionResponseBody) SetData(v *ListAutoClusterSuggestionResponseBodyData) *ListAutoClusterSuggestionResponseBody {
	s.Data = v
	return s
}

func (s *ListAutoClusterSuggestionResponseBody) SetErrorCode(v string) *ListAutoClusterSuggestionResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBody) SetErrorMsg(v string) *ListAutoClusterSuggestionResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBody) SetHttpCode(v int32) *ListAutoClusterSuggestionResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBody) SetRequestId(v string) *ListAutoClusterSuggestionResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAutoClusterSuggestionResponseBodyData struct {
	// The list of automatic clustering records on the current page.
	AutoClusterList []*ListAutoClusterSuggestionResponseBodyDataAutoClusterList `json:"autoClusterList,omitempty" xml:"autoClusterList,omitempty" type:"Repeated"`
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

func (s ListAutoClusterSuggestionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterSuggestionResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAutoClusterSuggestionResponseBodyData) GetAutoClusterList() []*ListAutoClusterSuggestionResponseBodyDataAutoClusterList {
	return s.AutoClusterList
}

func (s *ListAutoClusterSuggestionResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListAutoClusterSuggestionResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAutoClusterSuggestionResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListAutoClusterSuggestionResponseBodyData) SetAutoClusterList(v []*ListAutoClusterSuggestionResponseBodyDataAutoClusterList) *ListAutoClusterSuggestionResponseBodyData {
	s.AutoClusterList = v
	return s
}

func (s *ListAutoClusterSuggestionResponseBodyData) SetPageNumber(v int64) *ListAutoClusterSuggestionResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBodyData) SetPageSize(v int64) *ListAutoClusterSuggestionResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBodyData) SetTotalCount(v int64) *ListAutoClusterSuggestionResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBodyData) Validate() error {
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

type ListAutoClusterSuggestionResponseBodyDataAutoClusterList struct {
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 24
	BenefitJobCount *int32 `json:"benefitJobCount,omitempty" xml:"benefitJobCount,omitempty"`
	// The number of buckets for the cluster.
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
	// The observation interval used to generate the suggestion. The returned value starts with the number of observation days.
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
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 8.5
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// The estimated net shuffle data volume saved, in GB. This value is calculated by subtracting the increased data volume on the write side from the saved data volume on the read side.
	//
	// example:
	//
	// 9.75
	SavedShuffle *float64 `json:"savedShuffle,omitempty" xml:"savedShuffle,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on it. The example is provided only to illustrate the data type.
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
	// The recommendation score. The baseline score is 5, and points are deducted based on related jobs and observation data. A higher score indicates that the suggestion should be reviewed with higher priority.
	//
	// example:
	//
	// 4
	Score *int32 `json:"score,omitempty" xml:"score,omitempty"`
	// The list of sort key column names within the cluster.
	SortKey []*string `json:"sortKey,omitempty" xml:"sortKey,omitempty" type:"Repeated"`
	// The name of the MaxCompute table.
	//
	// example:
	//
	// order_detail
	Table *string `json:"table,omitempty" xml:"table,omitempty"`
}

func (s ListAutoClusterSuggestionResponseBodyDataAutoClusterList) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterSuggestionResponseBodyDataAutoClusterList) GoString() string {
	return s.String()
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) GetBenefitJobCount() *int32 {
	return s.BenefitJobCount
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) GetBucketNum() *int64 {
	return s.BucketNum
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) GetClusterKey() []*string {
	return s.ClusterKey
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) GetClusterType() *string {
	return s.ClusterType
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) GetDate() *string {
	return s.Date
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) GetProject() *string {
	return s.Project
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) GetSavedShuffle() *float64 {
	return s.SavedShuffle
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) GetSavedTime() *float64 {
	return s.SavedTime
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) GetSchema() *string {
	return s.Schema
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) GetScore() *int32 {
	return s.Score
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) GetSortKey() []*string {
	return s.SortKey
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) GetTable() *string {
	return s.Table
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) SetBenefitJobCount(v int32) *ListAutoClusterSuggestionResponseBodyDataAutoClusterList {
	s.BenefitJobCount = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) SetBucketNum(v int64) *ListAutoClusterSuggestionResponseBodyDataAutoClusterList {
	s.BucketNum = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) SetClusterKey(v []*string) *ListAutoClusterSuggestionResponseBodyDataAutoClusterList {
	s.ClusterKey = v
	return s
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) SetClusterType(v string) *ListAutoClusterSuggestionResponseBodyDataAutoClusterList {
	s.ClusterType = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) SetDate(v string) *ListAutoClusterSuggestionResponseBodyDataAutoClusterList {
	s.Date = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) SetProject(v string) *ListAutoClusterSuggestionResponseBodyDataAutoClusterList {
	s.Project = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) SetSavedCu(v float64) *ListAutoClusterSuggestionResponseBodyDataAutoClusterList {
	s.SavedCu = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) SetSavedShuffle(v float64) *ListAutoClusterSuggestionResponseBodyDataAutoClusterList {
	s.SavedShuffle = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) SetSavedTime(v float64) *ListAutoClusterSuggestionResponseBodyDataAutoClusterList {
	s.SavedTime = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) SetSchema(v string) *ListAutoClusterSuggestionResponseBodyDataAutoClusterList {
	s.Schema = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) SetScore(v int32) *ListAutoClusterSuggestionResponseBodyDataAutoClusterList {
	s.Score = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) SetSortKey(v []*string) *ListAutoClusterSuggestionResponseBodyDataAutoClusterList {
	s.SortKey = v
	return s
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) SetTable(v string) *ListAutoClusterSuggestionResponseBodyDataAutoClusterList {
	s.Table = &v
	return s
}

func (s *ListAutoClusterSuggestionResponseBodyDataAutoClusterList) Validate() error {
	return dara.Validate(s)
}
