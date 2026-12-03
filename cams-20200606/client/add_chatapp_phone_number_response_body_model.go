// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddChatappPhoneNumberResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *AddChatappPhoneNumberResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *AddChatappPhoneNumberResponseBody
	GetCode() *string
	SetMessage(v string) *AddChatappPhoneNumberResponseBody
	GetMessage() *string
	SetRequestId(v string) *AddChatappPhoneNumberResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *AddChatappPhoneNumberResponseBody
	GetSuccess() *bool
}

type AddChatappPhoneNumberResponseBody struct {
	// The details about the access denial.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The status code of the request.
	//
	// - A value of OK indicates that the request is successful.
	//
	// - For other error codes, see [Error codes](https://help.aliyun.com/document_detail/196974.html).
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The error message.
	//
	// example:
	//
	// None
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 90E63D28-E31D-1EB2-8939-A9486641****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. Valid values:
	//
	// - **true**: The call was successful.
	//
	// - **false**: The call failed.
	//
	// example:
	//
	// false
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s AddChatappPhoneNumberResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddChatappPhoneNumberResponseBody) GoString() string {
	return s.String()
}

func (s *AddChatappPhoneNumberResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *AddChatappPhoneNumberResponseBody) GetCode() *string {
	return s.Code
}

func (s *AddChatappPhoneNumberResponseBody) GetMessage() *string {
	return s.Message
}

func (s *AddChatappPhoneNumberResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddChatappPhoneNumberResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *AddChatappPhoneNumberResponseBody) SetAccessDeniedDetail(v string) *AddChatappPhoneNumberResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *AddChatappPhoneNumberResponseBody) SetCode(v string) *AddChatappPhoneNumberResponseBody {
	s.Code = &v
	return s
}

func (s *AddChatappPhoneNumberResponseBody) SetMessage(v string) *AddChatappPhoneNumberResponseBody {
	s.Message = &v
	return s
}

func (s *AddChatappPhoneNumberResponseBody) SetRequestId(v string) *AddChatappPhoneNumberResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddChatappPhoneNumberResponseBody) SetSuccess(v bool) *AddChatappPhoneNumberResponseBody {
	s.Success = &v
	return s
}

func (s *AddChatappPhoneNumberResponseBody) Validate() error {
	return dara.Validate(s)
}
