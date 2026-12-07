// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTaskTypeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *GetTaskTypeResponseBody
	GetData() *string
	SetErrorCode(v string) *GetTaskTypeResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetTaskTypeResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetTaskTypeResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetTaskTypeResponseBody
	GetRequestId() *string
}

type GetTaskTypeResponseBody struct {
	// The task type of the job.
	//
	// example:
	//
	// SQL
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The error code. This field is empty when the request is successful.
	//
	// example:
	//
	// NO_PERMISSION
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This field is empty when the request is successful.
	//
	// example:
	//
	// Access denied.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The status code in the response body. This field is empty when the query is successful.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the request. You can use this ID to troubleshoot issues.
	//
	// example:
	//
	// 4C10A9B2-301D-4D8F-A772-7EC99C000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetTaskTypeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetTaskTypeResponseBody) GoString() string {
	return s.String()
}

func (s *GetTaskTypeResponseBody) GetData() *string {
	return s.Data
}

func (s *GetTaskTypeResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetTaskTypeResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetTaskTypeResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetTaskTypeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetTaskTypeResponseBody) SetData(v string) *GetTaskTypeResponseBody {
	s.Data = &v
	return s
}

func (s *GetTaskTypeResponseBody) SetErrorCode(v string) *GetTaskTypeResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetTaskTypeResponseBody) SetErrorMsg(v string) *GetTaskTypeResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetTaskTypeResponseBody) SetHttpCode(v int32) *GetTaskTypeResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetTaskTypeResponseBody) SetRequestId(v string) *GetTaskTypeResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetTaskTypeResponseBody) Validate() error {
	return dara.Validate(s)
}
