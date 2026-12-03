// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendTestVerificationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *SendTestVerificationResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *SendTestVerificationResponseBody
	GetCode() *string
	SetData(v bool) *SendTestVerificationResponseBody
	GetData() *bool
	SetMessage(v string) *SendTestVerificationResponseBody
	GetMessage() *string
	SetRequestId(v string) *SendTestVerificationResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SendTestVerificationResponseBody
	GetSuccess() *bool
}

type SendTestVerificationResponseBody struct {
	// The details about the access denial. This field is returned only when RAM authentication fails.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The request status code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
	//
	// example:
	//
	// false
	Data *bool `json:"Data,omitempty" xml:"Data,omitempty"`
	// The description of the status code.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// F655A8D5-B967-440B-8683-DAD6FF8DE991
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. If any signature in the signature list fails, the entire operation fails. Valid values:
	//
	//  - true: The call was successful.
	//
	//  - false: The call failed.
	//
	// example:
	//
	// false
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SendTestVerificationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SendTestVerificationResponseBody) GoString() string {
	return s.String()
}

func (s *SendTestVerificationResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *SendTestVerificationResponseBody) GetCode() *string {
	return s.Code
}

func (s *SendTestVerificationResponseBody) GetData() *bool {
	return s.Data
}

func (s *SendTestVerificationResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SendTestVerificationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SendTestVerificationResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SendTestVerificationResponseBody) SetAccessDeniedDetail(v string) *SendTestVerificationResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *SendTestVerificationResponseBody) SetCode(v string) *SendTestVerificationResponseBody {
	s.Code = &v
	return s
}

func (s *SendTestVerificationResponseBody) SetData(v bool) *SendTestVerificationResponseBody {
	s.Data = &v
	return s
}

func (s *SendTestVerificationResponseBody) SetMessage(v string) *SendTestVerificationResponseBody {
	s.Message = &v
	return s
}

func (s *SendTestVerificationResponseBody) SetRequestId(v string) *SendTestVerificationResponseBody {
	s.RequestId = &v
	return s
}

func (s *SendTestVerificationResponseBody) SetSuccess(v bool) *SendTestVerificationResponseBody {
	s.Success = &v
	return s
}

func (s *SendTestVerificationResponseBody) Validate() error {
	return dara.Validate(s)
}
