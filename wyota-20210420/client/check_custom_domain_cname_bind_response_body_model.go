// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckCustomDomainCnameBindResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CheckCustomDomainCnameBindResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *CheckCustomDomainCnameBindResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CheckCustomDomainCnameBindResponseBody
	GetMessage() *string
	SetRequestId(v string) *CheckCustomDomainCnameBindResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CheckCustomDomainCnameBindResponseBody
	GetSuccess() *bool
}

type CheckCustomDomainCnameBindResponseBody struct {
	// The status code that indicates the business processing result. You can use this code along with the error message for troubleshooting when a call fails.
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
	// The request ID used to locate this call.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. A value of true indicates success, and a value of false indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CheckCustomDomainCnameBindResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CheckCustomDomainCnameBindResponseBody) GoString() string {
	return s.String()
}

func (s *CheckCustomDomainCnameBindResponseBody) GetCode() *string {
	return s.Code
}

func (s *CheckCustomDomainCnameBindResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CheckCustomDomainCnameBindResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CheckCustomDomainCnameBindResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CheckCustomDomainCnameBindResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CheckCustomDomainCnameBindResponseBody) SetCode(v string) *CheckCustomDomainCnameBindResponseBody {
	s.Code = &v
	return s
}

func (s *CheckCustomDomainCnameBindResponseBody) SetHttpStatusCode(v int32) *CheckCustomDomainCnameBindResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CheckCustomDomainCnameBindResponseBody) SetMessage(v string) *CheckCustomDomainCnameBindResponseBody {
	s.Message = &v
	return s
}

func (s *CheckCustomDomainCnameBindResponseBody) SetRequestId(v string) *CheckCustomDomainCnameBindResponseBody {
	s.RequestId = &v
	return s
}

func (s *CheckCustomDomainCnameBindResponseBody) SetSuccess(v bool) *CheckCustomDomainCnameBindResponseBody {
	s.Success = &v
	return s
}

func (s *CheckCustomDomainCnameBindResponseBody) Validate() error {
	return dara.Validate(s)
}
