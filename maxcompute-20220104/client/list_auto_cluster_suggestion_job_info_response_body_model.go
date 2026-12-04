// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterSuggestionJobInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListAutoClusterSuggestionJobInfoResponseBodyData) *ListAutoClusterSuggestionJobInfoResponseBody
	GetData() *ListAutoClusterSuggestionJobInfoResponseBodyData
	SetErrorCode(v string) *ListAutoClusterSuggestionJobInfoResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListAutoClusterSuggestionJobInfoResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListAutoClusterSuggestionJobInfoResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListAutoClusterSuggestionJobInfoResponseBody
	GetRequestId() *string
}

type ListAutoClusterSuggestionJobInfoResponseBody struct {
	// The results of listing jobs associated with auto-clustering recommendations for the table.
	Data *ListAutoClusterSuggestionJobInfoResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s ListAutoClusterSuggestionJobInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterSuggestionJobInfoResponseBody) GoString() string {
	return s.String()
}

func (s *ListAutoClusterSuggestionJobInfoResponseBody) GetData() *ListAutoClusterSuggestionJobInfoResponseBodyData {
	return s.Data
}

func (s *ListAutoClusterSuggestionJobInfoResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListAutoClusterSuggestionJobInfoResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListAutoClusterSuggestionJobInfoResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListAutoClusterSuggestionJobInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAutoClusterSuggestionJobInfoResponseBody) SetData(v *ListAutoClusterSuggestionJobInfoResponseBodyData) *ListAutoClusterSuggestionJobInfoResponseBody {
	s.Data = v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponseBody) SetErrorCode(v string) *ListAutoClusterSuggestionJobInfoResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponseBody) SetErrorMsg(v string) *ListAutoClusterSuggestionJobInfoResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponseBody) SetHttpCode(v int32) *ListAutoClusterSuggestionJobInfoResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponseBody) SetRequestId(v string) *ListAutoClusterSuggestionJobInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAutoClusterSuggestionJobInfoResponseBodyData struct {
	// The list of job benefit records on the current page.
	AutoClusterJobList []*ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList `json:"autoClusterJobList,omitempty" xml:"autoClusterJobList,omitempty" type:"Repeated"`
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

func (s ListAutoClusterSuggestionJobInfoResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterSuggestionJobInfoResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyData) GetAutoClusterJobList() []*ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList {
	return s.AutoClusterJobList
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyData) SetAutoClusterJobList(v []*ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) *ListAutoClusterSuggestionJobInfoResponseBodyData {
	s.AutoClusterJobList = v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyData) SetPageNumber(v int64) *ListAutoClusterSuggestionJobInfoResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyData) SetPageSize(v int64) *ListAutoClusterSuggestionJobInfoResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyData) SetTotalCount(v int64) *ListAutoClusterSuggestionJobInfoResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyData) Validate() error {
	if s.AutoClusterJobList != nil {
		for _, item := range s.AutoClusterJobList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList struct {
	// The ID of the external scheduling node associated with the job.
	//
	// example:
	//
	// 120045678
	ExtNodeId *string `json:"extNodeId,omitempty" xml:"extNodeId,omitempty"`
	// The ID of the MaxCompute job instance.
	//
	// example:
	//
	// 20251123081031234g8x2p2m
	InstId *string `json:"instId,omitempty" xml:"instId,omitempty"`
	// The priority of the job.
	//
	// example:
	//
	// 5
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// The name of the MaxCompute project where the job instance actually runs.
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
	// The estimated volume of shuffle data that can be saved by the instance, in GB.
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
	// The signature of the job, which is used to identify similar jobs.
	//
	// example:
	//
	// f3b45d318fa2c4fc6d25e167c2f48563
	Signature *string `json:"signature,omitempty" xml:"signature,omitempty"`
}

func (s ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) GoString() string {
	return s.String()
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) GetExtNodeId() *string {
	return s.ExtNodeId
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) GetInstId() *string {
	return s.InstId
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) GetPriority() *int32 {
	return s.Priority
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) GetProject() *string {
	return s.Project
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) GetSavedShuffle() *float64 {
	return s.SavedShuffle
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) GetSavedTime() *float64 {
	return s.SavedTime
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) GetSignature() *string {
	return s.Signature
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) SetExtNodeId(v string) *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList {
	s.ExtNodeId = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) SetInstId(v string) *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList {
	s.InstId = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) SetPriority(v int32) *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList {
	s.Priority = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) SetProject(v string) *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList {
	s.Project = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) SetSavedCu(v float64) *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList {
	s.SavedCu = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) SetSavedShuffle(v float64) *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList {
	s.SavedShuffle = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) SetSavedTime(v float64) *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList {
	s.SavedTime = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) SetSignature(v string) *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList {
	s.Signature = &v
	return s
}

func (s *ListAutoClusterSuggestionJobInfoResponseBodyDataAutoClusterJobList) Validate() error {
	return dara.Validate(s)
}
