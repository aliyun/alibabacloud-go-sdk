// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnbindCustomDomainResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UnbindCustomDomainResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *UnbindCustomDomainResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UnbindCustomDomainResponseBody
	GetMessage() *string
	SetRequestId(v string) *UnbindCustomDomainResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UnbindCustomDomainResponseBody
	GetSuccess() *bool
}

type UnbindCustomDomainResponseBody struct {
	// The status code that indicates the business processing result. If the call fails, you can use this code along with the error message for troubleshooting.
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
	// Indicates whether the call was successful. A value of true indicates success, and a value of false indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UnbindCustomDomainResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UnbindCustomDomainResponseBody) GoString() string {
	return s.String()
}

func (s *UnbindCustomDomainResponseBody) GetCode() *string {
	return s.Code
}

func (s *UnbindCustomDomainResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UnbindCustomDomainResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UnbindCustomDomainResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UnbindCustomDomainResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UnbindCustomDomainResponseBody) SetCode(v string) *UnbindCustomDomainResponseBody {
	s.Code = &v
	return s
}

func (s *UnbindCustomDomainResponseBody) SetHttpStatusCode(v int32) *UnbindCustomDomainResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UnbindCustomDomainResponseBody) SetMessage(v string) *UnbindCustomDomainResponseBody {
	s.Message = &v
	return s
}

func (s *UnbindCustomDomainResponseBody) SetRequestId(v string) *UnbindCustomDomainResponseBody {
	s.RequestId = &v
	return s
}

func (s *UnbindCustomDomainResponseBody) SetSuccess(v bool) *UnbindCustomDomainResponseBody {
	s.Success = &v
	return s
}

func (s *UnbindCustomDomainResponseBody) Validate() error {
	return dara.Validate(s)
}
