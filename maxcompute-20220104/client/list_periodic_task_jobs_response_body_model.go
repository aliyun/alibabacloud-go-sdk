// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPeriodicTaskJobsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListPeriodicTaskJobsResponseBodyData) *ListPeriodicTaskJobsResponseBody
	GetData() *ListPeriodicTaskJobsResponseBodyData
	SetErrorCode(v string) *ListPeriodicTaskJobsResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListPeriodicTaskJobsResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListPeriodicTaskJobsResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListPeriodicTaskJobsResponseBody
	GetRequestId() *string
}

type ListPeriodicTaskJobsResponseBody struct {
	Data      *ListPeriodicTaskJobsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	ErrorCode *string                               `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg  *string                               `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	HttpCode  *int32                                `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	RequestId *string                               `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListPeriodicTaskJobsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListPeriodicTaskJobsResponseBody) GoString() string {
	return s.String()
}

func (s *ListPeriodicTaskJobsResponseBody) GetData() *ListPeriodicTaskJobsResponseBodyData {
	return s.Data
}

func (s *ListPeriodicTaskJobsResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListPeriodicTaskJobsResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListPeriodicTaskJobsResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListPeriodicTaskJobsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListPeriodicTaskJobsResponseBody) SetData(v *ListPeriodicTaskJobsResponseBodyData) *ListPeriodicTaskJobsResponseBody {
	s.Data = v
	return s
}

func (s *ListPeriodicTaskJobsResponseBody) SetErrorCode(v string) *ListPeriodicTaskJobsResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListPeriodicTaskJobsResponseBody) SetErrorMsg(v string) *ListPeriodicTaskJobsResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListPeriodicTaskJobsResponseBody) SetHttpCode(v int32) *ListPeriodicTaskJobsResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListPeriodicTaskJobsResponseBody) SetRequestId(v string) *ListPeriodicTaskJobsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListPeriodicTaskJobsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListPeriodicTaskJobsResponseBodyData struct {
	DataList []*ListPeriodicTaskJobsResponseBodyDataDataList `json:"dataList,omitempty" xml:"dataList,omitempty" type:"Repeated"`
	Marker   *string                                         `json:"marker,omitempty" xml:"marker,omitempty"`
	MaxItem  *int32                                          `json:"maxItem,omitempty" xml:"maxItem,omitempty"`
}

func (s ListPeriodicTaskJobsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListPeriodicTaskJobsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListPeriodicTaskJobsResponseBodyData) GetDataList() []*ListPeriodicTaskJobsResponseBodyDataDataList {
	return s.DataList
}

func (s *ListPeriodicTaskJobsResponseBodyData) GetMarker() *string {
	return s.Marker
}

func (s *ListPeriodicTaskJobsResponseBodyData) GetMaxItem() *int32 {
	return s.MaxItem
}

func (s *ListPeriodicTaskJobsResponseBodyData) SetDataList(v []*ListPeriodicTaskJobsResponseBodyDataDataList) *ListPeriodicTaskJobsResponseBodyData {
	s.DataList = v
	return s
}

func (s *ListPeriodicTaskJobsResponseBodyData) SetMarker(v string) *ListPeriodicTaskJobsResponseBodyData {
	s.Marker = &v
	return s
}

func (s *ListPeriodicTaskJobsResponseBodyData) SetMaxItem(v int32) *ListPeriodicTaskJobsResponseBodyData {
	s.MaxItem = &v
	return s
}

func (s *ListPeriodicTaskJobsResponseBodyData) Validate() error {
	if s.DataList != nil {
		for _, item := range s.DataList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListPeriodicTaskJobsResponseBodyDataDataList struct {
	EndAtTime       *int64  `json:"endAtTime,omitempty" xml:"endAtTime,omitempty"`
	InstId          *string `json:"instId,omitempty" xml:"instId,omitempty"`
	Status          *string `json:"status,omitempty" xml:"status,omitempty"`
	SubmittedAtTime *int64  `json:"submittedAtTime,omitempty" xml:"submittedAtTime,omitempty"`
}

func (s ListPeriodicTaskJobsResponseBodyDataDataList) String() string {
	return dara.Prettify(s)
}

func (s ListPeriodicTaskJobsResponseBodyDataDataList) GoString() string {
	return s.String()
}

func (s *ListPeriodicTaskJobsResponseBodyDataDataList) GetEndAtTime() *int64 {
	return s.EndAtTime
}

func (s *ListPeriodicTaskJobsResponseBodyDataDataList) GetInstId() *string {
	return s.InstId
}

func (s *ListPeriodicTaskJobsResponseBodyDataDataList) GetStatus() *string {
	return s.Status
}

func (s *ListPeriodicTaskJobsResponseBodyDataDataList) GetSubmittedAtTime() *int64 {
	return s.SubmittedAtTime
}

func (s *ListPeriodicTaskJobsResponseBodyDataDataList) SetEndAtTime(v int64) *ListPeriodicTaskJobsResponseBodyDataDataList {
	s.EndAtTime = &v
	return s
}

func (s *ListPeriodicTaskJobsResponseBodyDataDataList) SetInstId(v string) *ListPeriodicTaskJobsResponseBodyDataDataList {
	s.InstId = &v
	return s
}

func (s *ListPeriodicTaskJobsResponseBodyDataDataList) SetStatus(v string) *ListPeriodicTaskJobsResponseBodyDataDataList {
	s.Status = &v
	return s
}

func (s *ListPeriodicTaskJobsResponseBodyDataDataList) SetSubmittedAtTime(v int64) *ListPeriodicTaskJobsResponseBodyDataDataList {
	s.SubmittedAtTime = &v
	return s
}

func (s *ListPeriodicTaskJobsResponseBodyDataDataList) Validate() error {
	return dara.Validate(s)
}
