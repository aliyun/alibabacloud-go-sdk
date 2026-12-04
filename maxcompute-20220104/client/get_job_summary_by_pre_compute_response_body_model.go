// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobSummaryByPreComputeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetJobSummaryByPreComputeResponseBodyData) *GetJobSummaryByPreComputeResponseBody
	GetData() *GetJobSummaryByPreComputeResponseBodyData
	SetErrorCode(v string) *GetJobSummaryByPreComputeResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetJobSummaryByPreComputeResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetJobSummaryByPreComputeResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetJobSummaryByPreComputeResponseBody
	GetRequestId() *string
}

type GetJobSummaryByPreComputeResponseBody struct {
	Data      *GetJobSummaryByPreComputeResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	ErrorCode *string                                    `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg  *string                                    `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	HttpCode  *int32                                     `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	RequestId *string                                    `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetJobSummaryByPreComputeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetJobSummaryByPreComputeResponseBody) GoString() string {
	return s.String()
}

func (s *GetJobSummaryByPreComputeResponseBody) GetData() *GetJobSummaryByPreComputeResponseBodyData {
	return s.Data
}

func (s *GetJobSummaryByPreComputeResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetJobSummaryByPreComputeResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetJobSummaryByPreComputeResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetJobSummaryByPreComputeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetJobSummaryByPreComputeResponseBody) SetData(v *GetJobSummaryByPreComputeResponseBodyData) *GetJobSummaryByPreComputeResponseBody {
	s.Data = v
	return s
}

func (s *GetJobSummaryByPreComputeResponseBody) SetErrorCode(v string) *GetJobSummaryByPreComputeResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetJobSummaryByPreComputeResponseBody) SetErrorMsg(v string) *GetJobSummaryByPreComputeResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetJobSummaryByPreComputeResponseBody) SetHttpCode(v int32) *GetJobSummaryByPreComputeResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetJobSummaryByPreComputeResponseBody) SetRequestId(v string) *GetJobSummaryByPreComputeResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetJobSummaryByPreComputeResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetJobSummaryByPreComputeResponseBodyData struct {
	JobSummaryInfoList []*GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList `json:"jobSummaryInfoList,omitempty" xml:"jobSummaryInfoList,omitempty" type:"Repeated"`
}

func (s GetJobSummaryByPreComputeResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetJobSummaryByPreComputeResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetJobSummaryByPreComputeResponseBodyData) GetJobSummaryInfoList() []*GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList {
	return s.JobSummaryInfoList
}

func (s *GetJobSummaryByPreComputeResponseBodyData) SetJobSummaryInfoList(v []*GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList) *GetJobSummaryByPreComputeResponseBodyData {
	s.JobSummaryInfoList = v
	return s
}

func (s *GetJobSummaryByPreComputeResponseBodyData) Validate() error {
	if s.JobSummaryInfoList != nil {
		for _, item := range s.JobSummaryInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList struct {
	EndNum       *int32 `json:"endNum,omitempty" xml:"endNum,omitempty"`
	RunNum       *int32 `json:"runNum,omitempty" xml:"runNum,omitempty"`
	SubmittedNum *int32 `json:"submittedNum,omitempty" xml:"submittedNum,omitempty"`
	Time         *int64 `json:"time,omitempty" xml:"time,omitempty"`
	Total        *int32 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList) String() string {
	return dara.Prettify(s)
}

func (s GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList) GoString() string {
	return s.String()
}

func (s *GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList) GetEndNum() *int32 {
	return s.EndNum
}

func (s *GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList) GetRunNum() *int32 {
	return s.RunNum
}

func (s *GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList) GetSubmittedNum() *int32 {
	return s.SubmittedNum
}

func (s *GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList) GetTime() *int64 {
	return s.Time
}

func (s *GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList) GetTotal() *int32 {
	return s.Total
}

func (s *GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList) SetEndNum(v int32) *GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList {
	s.EndNum = &v
	return s
}

func (s *GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList) SetRunNum(v int32) *GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList {
	s.RunNum = &v
	return s
}

func (s *GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList) SetSubmittedNum(v int32) *GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList {
	s.SubmittedNum = &v
	return s
}

func (s *GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList) SetTime(v int64) *GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList {
	s.Time = &v
	return s
}

func (s *GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList) SetTotal(v int32) *GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList {
	s.Total = &v
	return s
}

func (s *GetJobSummaryByPreComputeResponseBodyDataJobSummaryInfoList) Validate() error {
	return dara.Validate(s)
}
