// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetErrorMsgResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v interface{}) *GetErrorMsgResponseBody
	GetData() interface{}
	SetErrorCode(v string) *GetErrorMsgResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetErrorMsgResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetErrorMsgResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetErrorMsgResponseBody
	GetRequestId() *string
}

type GetErrorMsgResponseBody struct {
	// The execution result and error details of the job instance. The content varies based on the job type.
	//
	// example:
	//
	// Sample job error details
	Data interface{} `json:"data,omitempty" xml:"data,omitempty"`
	// The error code. This field is empty if the operation is successful.
	//
	// example:
	//
	// NO_PERMISSION
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This field is empty if the operation is successful.
	//
	// example:
	//
	// Access denied.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code in the response body. This field is empty if the query is successful.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The unique identifier of the request. You can use this ID for troubleshooting.
	//
	// example:
	//
	// 4C10A9B2-301D-4D8F-A772-7EC99C000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetErrorMsgResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetErrorMsgResponseBody) GoString() string {
	return s.String()
}

func (s *GetErrorMsgResponseBody) GetData() interface{} {
	return s.Data
}

func (s *GetErrorMsgResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetErrorMsgResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetErrorMsgResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetErrorMsgResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetErrorMsgResponseBody) SetData(v interface{}) *GetErrorMsgResponseBody {
	s.Data = v
	return s
}

func (s *GetErrorMsgResponseBody) SetErrorCode(v string) *GetErrorMsgResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetErrorMsgResponseBody) SetErrorMsg(v string) *GetErrorMsgResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetErrorMsgResponseBody) SetHttpCode(v int32) *GetErrorMsgResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetErrorMsgResponseBody) SetRequestId(v string) *GetErrorMsgResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetErrorMsgResponseBody) Validate() error {
	return dara.Validate(s)
}
