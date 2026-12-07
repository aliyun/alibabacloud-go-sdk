// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchAddRgToSdnResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *BatchAddRgToSdnResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *BatchAddRgToSdnResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *BatchAddRgToSdnResponseBody
	GetMessage() *string
	SetRequestId(v string) *BatchAddRgToSdnResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *BatchAddRgToSdnResponseBody
	GetSuccess() *bool
}

type BatchAddRgToSdnResponseBody struct {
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
	// The request ID used to trace the call.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. A value of true indicates that the call was successful, and a value of false indicates that the call failed.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s BatchAddRgToSdnResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BatchAddRgToSdnResponseBody) GoString() string {
	return s.String()
}

func (s *BatchAddRgToSdnResponseBody) GetCode() *string {
	return s.Code
}

func (s *BatchAddRgToSdnResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *BatchAddRgToSdnResponseBody) GetMessage() *string {
	return s.Message
}

func (s *BatchAddRgToSdnResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BatchAddRgToSdnResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *BatchAddRgToSdnResponseBody) SetCode(v string) *BatchAddRgToSdnResponseBody {
	s.Code = &v
	return s
}

func (s *BatchAddRgToSdnResponseBody) SetHttpStatusCode(v int32) *BatchAddRgToSdnResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *BatchAddRgToSdnResponseBody) SetMessage(v string) *BatchAddRgToSdnResponseBody {
	s.Message = &v
	return s
}

func (s *BatchAddRgToSdnResponseBody) SetRequestId(v string) *BatchAddRgToSdnResponseBody {
	s.RequestId = &v
	return s
}

func (s *BatchAddRgToSdnResponseBody) SetSuccess(v bool) *BatchAddRgToSdnResponseBody {
	s.Success = &v
	return s
}

func (s *BatchAddRgToSdnResponseBody) Validate() error {
	return dara.Validate(s)
}
