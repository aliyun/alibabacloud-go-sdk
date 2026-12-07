// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnbindSdnDeviceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UnbindSdnDeviceResponseBody
	GetCode() *string
	SetData(v bool) *UnbindSdnDeviceResponseBody
	GetData() *bool
	SetHttpStatusCode(v int32) *UnbindSdnDeviceResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UnbindSdnDeviceResponseBody
	GetMessage() *string
	SetRequestId(v string) *UnbindSdnDeviceResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UnbindSdnDeviceResponseBody
	GetSuccess() *bool
}

type UnbindSdnDeviceResponseBody struct {
	// The status code that indicates the business processing result. If the call fails, you can troubleshoot the issue based on the error message.
	//
	// example:
	//
	// PARAM_ERROR
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The processing result of disassociating the device.
	Data *bool `json:"Data,omitempty" xml:"Data,omitempty"`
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
	// The request ID, which is used to trace the call.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. A value of true indicates success, and a value of false indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UnbindSdnDeviceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UnbindSdnDeviceResponseBody) GoString() string {
	return s.String()
}

func (s *UnbindSdnDeviceResponseBody) GetCode() *string {
	return s.Code
}

func (s *UnbindSdnDeviceResponseBody) GetData() *bool {
	return s.Data
}

func (s *UnbindSdnDeviceResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UnbindSdnDeviceResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UnbindSdnDeviceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UnbindSdnDeviceResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UnbindSdnDeviceResponseBody) SetCode(v string) *UnbindSdnDeviceResponseBody {
	s.Code = &v
	return s
}

func (s *UnbindSdnDeviceResponseBody) SetData(v bool) *UnbindSdnDeviceResponseBody {
	s.Data = &v
	return s
}

func (s *UnbindSdnDeviceResponseBody) SetHttpStatusCode(v int32) *UnbindSdnDeviceResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UnbindSdnDeviceResponseBody) SetMessage(v string) *UnbindSdnDeviceResponseBody {
	s.Message = &v
	return s
}

func (s *UnbindSdnDeviceResponseBody) SetRequestId(v string) *UnbindSdnDeviceResponseBody {
	s.RequestId = &v
	return s
}

func (s *UnbindSdnDeviceResponseBody) SetSuccess(v bool) *UnbindSdnDeviceResponseBody {
	s.Success = &v
	return s
}

func (s *UnbindSdnDeviceResponseBody) Validate() error {
	return dara.Validate(s)
}
