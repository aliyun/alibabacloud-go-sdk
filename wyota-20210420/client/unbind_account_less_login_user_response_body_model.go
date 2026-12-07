// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnbindAccountLessLoginUserResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UnbindAccountLessLoginUserResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *UnbindAccountLessLoginUserResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UnbindAccountLessLoginUserResponseBody
	GetMessage() *string
	SetRequestId(v string) *UnbindAccountLessLoginUserResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UnbindAccountLessLoginUserResponseBody
	GetSuccess() *bool
}

type UnbindAccountLessLoginUserResponseBody struct {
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
	// The request ID, which is used to trace the call.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. A value of true indicates success, and a value of false indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UnbindAccountLessLoginUserResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UnbindAccountLessLoginUserResponseBody) GoString() string {
	return s.String()
}

func (s *UnbindAccountLessLoginUserResponseBody) GetCode() *string {
	return s.Code
}

func (s *UnbindAccountLessLoginUserResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UnbindAccountLessLoginUserResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UnbindAccountLessLoginUserResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UnbindAccountLessLoginUserResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UnbindAccountLessLoginUserResponseBody) SetCode(v string) *UnbindAccountLessLoginUserResponseBody {
	s.Code = &v
	return s
}

func (s *UnbindAccountLessLoginUserResponseBody) SetHttpStatusCode(v int32) *UnbindAccountLessLoginUserResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UnbindAccountLessLoginUserResponseBody) SetMessage(v string) *UnbindAccountLessLoginUserResponseBody {
	s.Message = &v
	return s
}

func (s *UnbindAccountLessLoginUserResponseBody) SetRequestId(v string) *UnbindAccountLessLoginUserResponseBody {
	s.RequestId = &v
	return s
}

func (s *UnbindAccountLessLoginUserResponseBody) SetSuccess(v bool) *UnbindAccountLessLoginUserResponseBody {
	s.Success = &v
	return s
}

func (s *UnbindAccountLessLoginUserResponseBody) Validate() error {
	return dara.Validate(s)
}
