// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobCountResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v int64) *GetJobCountResponseBody
	GetData() *int64
	SetErrorCode(v string) *GetJobCountResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetJobCountResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetJobCountResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetJobCountResponseBody
	GetRequestId() *string
}

type GetJobCountResponseBody struct {
	Data      *int64  `json:"data,omitempty" xml:"data,omitempty"`
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg  *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	HttpCode  *int32  `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetJobCountResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetJobCountResponseBody) GoString() string {
	return s.String()
}

func (s *GetJobCountResponseBody) GetData() *int64 {
	return s.Data
}

func (s *GetJobCountResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetJobCountResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetJobCountResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetJobCountResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetJobCountResponseBody) SetData(v int64) *GetJobCountResponseBody {
	s.Data = &v
	return s
}

func (s *GetJobCountResponseBody) SetErrorCode(v string) *GetJobCountResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetJobCountResponseBody) SetErrorMsg(v string) *GetJobCountResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetJobCountResponseBody) SetHttpCode(v int32) *GetJobCountResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetJobCountResponseBody) SetRequestId(v string) *GetJobCountResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetJobCountResponseBody) Validate() error {
	return dara.Validate(s)
}
