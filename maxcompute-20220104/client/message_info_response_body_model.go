// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMessageInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v interface{}) *MessageInfoResponseBody
	GetData() interface{}
	SetErrorCode(v string) *MessageInfoResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *MessageInfoResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *MessageInfoResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *MessageInfoResponseBody
	GetRequestId() *string
}

type MessageInfoResponseBody struct {
	// The job rerun prompt, including the prompt content and help links. An empty prompt object is returned when no prompt is available.
	//
	// example:
	//
	// {}
	Data interface{} `json:"data,omitempty" xml:"data,omitempty"`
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
	// The unique identifier of the request, which can be used for troubleshooting.
	//
	// example:
	//
	// 4C10A9B2-301D-4D8F-A772-7EC99C000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s MessageInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s MessageInfoResponseBody) GoString() string {
	return s.String()
}

func (s *MessageInfoResponseBody) GetData() interface{} {
	return s.Data
}

func (s *MessageInfoResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *MessageInfoResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *MessageInfoResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *MessageInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *MessageInfoResponseBody) SetData(v interface{}) *MessageInfoResponseBody {
	s.Data = v
	return s
}

func (s *MessageInfoResponseBody) SetErrorCode(v string) *MessageInfoResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *MessageInfoResponseBody) SetErrorMsg(v string) *MessageInfoResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *MessageInfoResponseBody) SetHttpCode(v int32) *MessageInfoResponseBody {
	s.HttpCode = &v
	return s
}

func (s *MessageInfoResponseBody) SetRequestId(v string) *MessageInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *MessageInfoResponseBody) Validate() error {
	return dara.Validate(s)
}
