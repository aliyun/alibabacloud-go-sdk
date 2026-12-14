// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchUnbindDevicesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *BatchUnbindDevicesResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *BatchUnbindDevicesResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *BatchUnbindDevicesResponseBody
	GetMessage() *string
	SetRequestId(v string) *BatchUnbindDevicesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *BatchUnbindDevicesResponseBody
	GetSuccess() *bool
}

type BatchUnbindDevicesResponseBody struct {
	// The status code that indicates the business processing result. If the call fails, you can troubleshoot the issue by using this code and the error message.
	//
	// example:
	//
	// PARAM_ERROR
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 400
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// parameter error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID used to locate the call.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. A value of true indicates success, and a value of false indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s BatchUnbindDevicesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BatchUnbindDevicesResponseBody) GoString() string {
	return s.String()
}

func (s *BatchUnbindDevicesResponseBody) GetCode() *string {
	return s.Code
}

func (s *BatchUnbindDevicesResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *BatchUnbindDevicesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *BatchUnbindDevicesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BatchUnbindDevicesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *BatchUnbindDevicesResponseBody) SetCode(v string) *BatchUnbindDevicesResponseBody {
	s.Code = &v
	return s
}

func (s *BatchUnbindDevicesResponseBody) SetHttpStatusCode(v int32) *BatchUnbindDevicesResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *BatchUnbindDevicesResponseBody) SetMessage(v string) *BatchUnbindDevicesResponseBody {
	s.Message = &v
	return s
}

func (s *BatchUnbindDevicesResponseBody) SetRequestId(v string) *BatchUnbindDevicesResponseBody {
	s.RequestId = &v
	return s
}

func (s *BatchUnbindDevicesResponseBody) SetSuccess(v bool) *BatchUnbindDevicesResponseBody {
	s.Success = &v
	return s
}

func (s *BatchUnbindDevicesResponseBody) Validate() error {
	return dara.Validate(s)
}
