// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterJobInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListAutoClusterJobInfoResponseBodyData) *ListAutoClusterJobInfoResponseBody
	GetData() *ListAutoClusterJobInfoResponseBodyData
	SetErrorCode(v string) *ListAutoClusterJobInfoResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListAutoClusterJobInfoResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListAutoClusterJobInfoResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListAutoClusterJobInfoResponseBody
	GetRequestId() *string
}

type ListAutoClusterJobInfoResponseBody struct {
	// The query results of the actual benefits of auto-clustering by job signature.
	Data *ListAutoClusterJobInfoResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// The unique identifier of the API request. Provide this identifier when troubleshooting issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListAutoClusterJobInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterJobInfoResponseBody) GoString() string {
	return s.String()
}

func (s *ListAutoClusterJobInfoResponseBody) GetData() *ListAutoClusterJobInfoResponseBodyData {
	return s.Data
}

func (s *ListAutoClusterJobInfoResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListAutoClusterJobInfoResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListAutoClusterJobInfoResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListAutoClusterJobInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAutoClusterJobInfoResponseBody) SetData(v *ListAutoClusterJobInfoResponseBodyData) *ListAutoClusterJobInfoResponseBody {
	s.Data = v
	return s
}

func (s *ListAutoClusterJobInfoResponseBody) SetErrorCode(v string) *ListAutoClusterJobInfoResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListAutoClusterJobInfoResponseBody) SetErrorMsg(v string) *ListAutoClusterJobInfoResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListAutoClusterJobInfoResponseBody) SetHttpCode(v int32) *ListAutoClusterJobInfoResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListAutoClusterJobInfoResponseBody) SetRequestId(v string) *ListAutoClusterJobInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAutoClusterJobInfoResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListAutoClusterJobInfoResponseBodyData struct {
	// The list of job benefit records on the current page.
	AutoClusterJobList []*ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList `json:"autoClusterJobList,omitempty" xml:"autoClusterJobList,omitempty" type:"Repeated"`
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

func (s ListAutoClusterJobInfoResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterJobInfoResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListAutoClusterJobInfoResponseBodyData) GetAutoClusterJobList() []*ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList {
	return s.AutoClusterJobList
}

func (s *ListAutoClusterJobInfoResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListAutoClusterJobInfoResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAutoClusterJobInfoResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListAutoClusterJobInfoResponseBodyData) SetAutoClusterJobList(v []*ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) *ListAutoClusterJobInfoResponseBodyData {
	s.AutoClusterJobList = v
	return s
}

func (s *ListAutoClusterJobInfoResponseBodyData) SetPageNumber(v int64) *ListAutoClusterJobInfoResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListAutoClusterJobInfoResponseBodyData) SetPageSize(v int64) *ListAutoClusterJobInfoResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListAutoClusterJobInfoResponseBodyData) SetTotalCount(v int64) *ListAutoClusterJobInfoResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListAutoClusterJobInfoResponseBodyData) Validate() error {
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

type ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList struct {
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on this field. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 10293847
	ExtNodeId *string `json:"extNodeId,omitempty" xml:"extNodeId,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on this field. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 20261014010101234a1b2c3d4
	InstId *string `json:"instId,omitempty" xml:"instId,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on this field. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// 1
	Priority *int32 `json:"priority,omitempty" xml:"priority,omitempty"`
	// Deprecated
	//
	// **[Deprecated]*	- This field is deprecated and is no longer returned. Do not rely on this field. The example is provided only to illustrate the data type.
	//
	// example:
	//
	// analytics_prod
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The compute resources saved by auto-clustering, in CU hours.
	//
	// example:
	//
	// 12.5
	SavedCu *float64 `json:"savedCu,omitempty" xml:"savedCu,omitempty"`
	// The shuffle data volume saved by auto-clustering, in GB.
	//
	// example:
	//
	// 9.75
	SavedShuffle *float64 `json:"savedShuffle,omitempty" xml:"savedShuffle,omitempty"`
	// The job duration saved by auto-clustering, in seconds.
	//
	// example:
	//
	// 18.25
	SavedTime *float64 `json:"savedTime,omitempty" xml:"savedTime,omitempty"`
	// The job signature, which is used to identify similar jobs.
	//
	// example:
	//
	// f3b45d318fa2c4fc6d25e167c2f48563
	Signature *string `json:"signature,omitempty" xml:"signature,omitempty"`
}

func (s ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) GoString() string {
	return s.String()
}

func (s *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) GetExtNodeId() *string {
	return s.ExtNodeId
}

func (s *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) GetInstId() *string {
	return s.InstId
}

func (s *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) GetPriority() *int32 {
	return s.Priority
}

func (s *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) GetProject() *string {
	return s.Project
}

func (s *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) GetSavedCu() *float64 {
	return s.SavedCu
}

func (s *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) GetSavedShuffle() *float64 {
	return s.SavedShuffle
}

func (s *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) GetSavedTime() *float64 {
	return s.SavedTime
}

func (s *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) GetSignature() *string {
	return s.Signature
}

func (s *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) SetExtNodeId(v string) *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList {
	s.ExtNodeId = &v
	return s
}

func (s *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) SetInstId(v string) *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList {
	s.InstId = &v
	return s
}

func (s *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) SetPriority(v int32) *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList {
	s.Priority = &v
	return s
}

func (s *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) SetProject(v string) *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList {
	s.Project = &v
	return s
}

func (s *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) SetSavedCu(v float64) *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList {
	s.SavedCu = &v
	return s
}

func (s *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) SetSavedShuffle(v float64) *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList {
	s.SavedShuffle = &v
	return s
}

func (s *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) SetSavedTime(v float64) *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList {
	s.SavedTime = &v
	return s
}

func (s *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) SetSignature(v string) *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList {
	s.Signature = &v
	return s
}

func (s *ListAutoClusterJobInfoResponseBodyDataAutoClusterJobList) Validate() error {
	return dara.Validate(s)
}
