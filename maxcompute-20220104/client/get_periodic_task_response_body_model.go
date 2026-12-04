// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPeriodicTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetPeriodicTaskResponseBodyData) *GetPeriodicTaskResponseBody
	GetData() *GetPeriodicTaskResponseBodyData
	SetErrorCode(v string) *GetPeriodicTaskResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetPeriodicTaskResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetPeriodicTaskResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetPeriodicTaskResponseBody
	GetRequestId() *string
}

type GetPeriodicTaskResponseBody struct {
	Data      *GetPeriodicTaskResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	ErrorCode *string                          `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg  *string                          `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	HttpCode  *int32                           `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	RequestId *string                          `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetPeriodicTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetPeriodicTaskResponseBody) GoString() string {
	return s.String()
}

func (s *GetPeriodicTaskResponseBody) GetData() *GetPeriodicTaskResponseBodyData {
	return s.Data
}

func (s *GetPeriodicTaskResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetPeriodicTaskResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetPeriodicTaskResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetPeriodicTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetPeriodicTaskResponseBody) SetData(v *GetPeriodicTaskResponseBodyData) *GetPeriodicTaskResponseBody {
	s.Data = v
	return s
}

func (s *GetPeriodicTaskResponseBody) SetErrorCode(v string) *GetPeriodicTaskResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetPeriodicTaskResponseBody) SetErrorMsg(v string) *GetPeriodicTaskResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetPeriodicTaskResponseBody) SetHttpCode(v int32) *GetPeriodicTaskResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetPeriodicTaskResponseBody) SetRequestId(v string) *GetPeriodicTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetPeriodicTaskResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetPeriodicTaskResponseBodyData struct {
	Condition        *string `json:"condition,omitempty" xml:"condition,omitempty"`
	CreatedTime      *int64  `json:"createdTime,omitempty" xml:"createdTime,omitempty"`
	ExecuteCnt       *int64  `json:"executeCnt,omitempty" xml:"executeCnt,omitempty"`
	Id               *string `json:"id,omitempty" xml:"id,omitempty"`
	LastExecuteTime  *int64  `json:"lastExecuteTime,omitempty" xml:"lastExecuteTime,omitempty"`
	LastModifiedTime *int64  `json:"lastModifiedTime,omitempty" xml:"lastModifiedTime,omitempty"`
	Name             *string `json:"name,omitempty" xml:"name,omitempty"`
	Owner            *string `json:"owner,omitempty" xml:"owner,omitempty"`
	Query            *string `json:"query,omitempty" xml:"query,omitempty"`
	ScheduleText     *string `json:"scheduleText,omitempty" xml:"scheduleText,omitempty"`
	Status           *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s GetPeriodicTaskResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetPeriodicTaskResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetPeriodicTaskResponseBodyData) GetCondition() *string {
	return s.Condition
}

func (s *GetPeriodicTaskResponseBodyData) GetCreatedTime() *int64 {
	return s.CreatedTime
}

func (s *GetPeriodicTaskResponseBodyData) GetExecuteCnt() *int64 {
	return s.ExecuteCnt
}

func (s *GetPeriodicTaskResponseBodyData) GetId() *string {
	return s.Id
}

func (s *GetPeriodicTaskResponseBodyData) GetLastExecuteTime() *int64 {
	return s.LastExecuteTime
}

func (s *GetPeriodicTaskResponseBodyData) GetLastModifiedTime() *int64 {
	return s.LastModifiedTime
}

func (s *GetPeriodicTaskResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetPeriodicTaskResponseBodyData) GetOwner() *string {
	return s.Owner
}

func (s *GetPeriodicTaskResponseBodyData) GetQuery() *string {
	return s.Query
}

func (s *GetPeriodicTaskResponseBodyData) GetScheduleText() *string {
	return s.ScheduleText
}

func (s *GetPeriodicTaskResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetPeriodicTaskResponseBodyData) SetCondition(v string) *GetPeriodicTaskResponseBodyData {
	s.Condition = &v
	return s
}

func (s *GetPeriodicTaskResponseBodyData) SetCreatedTime(v int64) *GetPeriodicTaskResponseBodyData {
	s.CreatedTime = &v
	return s
}

func (s *GetPeriodicTaskResponseBodyData) SetExecuteCnt(v int64) *GetPeriodicTaskResponseBodyData {
	s.ExecuteCnt = &v
	return s
}

func (s *GetPeriodicTaskResponseBodyData) SetId(v string) *GetPeriodicTaskResponseBodyData {
	s.Id = &v
	return s
}

func (s *GetPeriodicTaskResponseBodyData) SetLastExecuteTime(v int64) *GetPeriodicTaskResponseBodyData {
	s.LastExecuteTime = &v
	return s
}

func (s *GetPeriodicTaskResponseBodyData) SetLastModifiedTime(v int64) *GetPeriodicTaskResponseBodyData {
	s.LastModifiedTime = &v
	return s
}

func (s *GetPeriodicTaskResponseBodyData) SetName(v string) *GetPeriodicTaskResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetPeriodicTaskResponseBodyData) SetOwner(v string) *GetPeriodicTaskResponseBodyData {
	s.Owner = &v
	return s
}

func (s *GetPeriodicTaskResponseBodyData) SetQuery(v string) *GetPeriodicTaskResponseBodyData {
	s.Query = &v
	return s
}

func (s *GetPeriodicTaskResponseBodyData) SetScheduleText(v string) *GetPeriodicTaskResponseBodyData {
	s.ScheduleText = &v
	return s
}

func (s *GetPeriodicTaskResponseBodyData) SetStatus(v string) *GetPeriodicTaskResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetPeriodicTaskResponseBodyData) Validate() error {
	return dara.Validate(s)
}
