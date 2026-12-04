// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMvRecommendationJobInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListMvRecommendationJobInfoResponseBodyData) *ListMvRecommendationJobInfoResponseBody
	GetData() *ListMvRecommendationJobInfoResponseBodyData
	SetErrorCode(v string) *ListMvRecommendationJobInfoResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListMvRecommendationJobInfoResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListMvRecommendationJobInfoResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListMvRecommendationJobInfoResponseBody
	GetRequestId() *string
}

type ListMvRecommendationJobInfoResponseBody struct {
	// The jobs that may benefit from the recommendation and the pagination information.
	Data *ListMvRecommendationJobInfoResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique ID of the API request. You can use this ID to troubleshoot API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListMvRecommendationJobInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListMvRecommendationJobInfoResponseBody) GoString() string {
	return s.String()
}

func (s *ListMvRecommendationJobInfoResponseBody) GetData() *ListMvRecommendationJobInfoResponseBodyData {
	return s.Data
}

func (s *ListMvRecommendationJobInfoResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListMvRecommendationJobInfoResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListMvRecommendationJobInfoResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListMvRecommendationJobInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListMvRecommendationJobInfoResponseBody) SetData(v *ListMvRecommendationJobInfoResponseBodyData) *ListMvRecommendationJobInfoResponseBody {
	s.Data = v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBody) SetErrorCode(v string) *ListMvRecommendationJobInfoResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBody) SetErrorMsg(v string) *ListMvRecommendationJobInfoResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBody) SetHttpCode(v int32) *ListMvRecommendationJobInfoResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBody) SetRequestId(v string) *ListMvRecommendationJobInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListMvRecommendationJobInfoResponseBodyData struct {
	// The details of the jobs associated with the materialized view recommendation.
	MvRecommendationJobInfoList []*ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList `json:"mvRecommendationJobInfoList,omitempty" xml:"mvRecommendationJobInfoList,omitempty" type:"Repeated"`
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

func (s ListMvRecommendationJobInfoResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListMvRecommendationJobInfoResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListMvRecommendationJobInfoResponseBodyData) GetMvRecommendationJobInfoList() []*ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList {
	return s.MvRecommendationJobInfoList
}

func (s *ListMvRecommendationJobInfoResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListMvRecommendationJobInfoResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListMvRecommendationJobInfoResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListMvRecommendationJobInfoResponseBodyData) SetMvRecommendationJobInfoList(v []*ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) *ListMvRecommendationJobInfoResponseBodyData {
	s.MvRecommendationJobInfoList = v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBodyData) SetPageNumber(v int64) *ListMvRecommendationJobInfoResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBodyData) SetPageSize(v int64) *ListMvRecommendationJobInfoResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBodyData) SetTotalCount(v int64) *ListMvRecommendationJobInfoResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBodyData) Validate() error {
	if s.MvRecommendationJobInfoList != nil {
		for _, item := range s.MvRecommendationJobInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList struct {
	// The execution duration of the job, in seconds.
	//
	// example:
	//
	// 120
	ExecuteSeconds *int64 `json:"executeSeconds,omitempty" xml:"executeSeconds,omitempty"`
	// The node ID in the external scheduling system.
	//
	// example:
	//
	// 12345678
	ExtNodeId *string `json:"extNodeId,omitempty" xml:"extNodeId,omitempty"`
	// The task ID in the external scheduling system.
	//
	// example:
	//
	// 87654321
	ExtTaskId *string `json:"extTaskId,omitempty" xml:"extTaskId,omitempty"`
	// The ID of the materialized view recommendation. You can obtain the ID from the recommendation list.
	//
	// example:
	//
	// a7b1d9e0f43c25a8
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The ID of the job instance associated with the recommendation.
	//
	// example:
	//
	// 20261120000000000g1a2b3c4
	InstId *string `json:"instId,omitempty" xml:"instId,omitempty"`
	// The name of the user to whom the job belongs.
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
	// The SQL statement executed by the job.
	//
	// example:
	//
	// SELECT SUM(amount) FROM sales
	Query *string `json:"query,omitempty" xml:"query,omitempty"`
	// The start time of the job. The time is returned in the yyyy-MM-dd HH:mm:ss format and can include fractional seconds.
	//
	// example:
	//
	// 2026-11-20 08:30:12.0
	StartTime *string `json:"startTime,omitempty" xml:"startTime,omitempty"`
}

func (s ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) String() string {
	return dara.Prettify(s)
}

func (s ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) GoString() string {
	return s.String()
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) GetExecuteSeconds() *int64 {
	return s.ExecuteSeconds
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) GetExtNodeId() *string {
	return s.ExtNodeId
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) GetExtTaskId() *string {
	return s.ExtTaskId
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) GetId() *string {
	return s.Id
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) GetInstId() *string {
	return s.InstId
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) GetOwner() *string {
	return s.Owner
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) GetProject() *string {
	return s.Project
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) GetQuery() *string {
	return s.Query
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) GetStartTime() *string {
	return s.StartTime
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) SetExecuteSeconds(v int64) *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList {
	s.ExecuteSeconds = &v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) SetExtNodeId(v string) *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList {
	s.ExtNodeId = &v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) SetExtTaskId(v string) *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList {
	s.ExtTaskId = &v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) SetId(v string) *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList {
	s.Id = &v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) SetInstId(v string) *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList {
	s.InstId = &v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) SetOwner(v string) *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList {
	s.Owner = &v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) SetProject(v string) *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList {
	s.Project = &v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) SetQuery(v string) *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList {
	s.Query = &v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) SetStartTime(v string) *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList {
	s.StartTime = &v
	return s
}

func (s *ListMvRecommendationJobInfoResponseBodyDataMvRecommendationJobInfoList) Validate() error {
	return dara.Validate(s)
}
