// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCustomAudienceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *CreateCustomAudienceResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *CreateCustomAudienceResponseBody
	GetCode() *string
	SetCustomAudienceId(v string) *CreateCustomAudienceResponseBody
	GetCustomAudienceId() *string
	SetMessage(v string) *CreateCustomAudienceResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateCustomAudienceResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateCustomAudienceResponseBody
	GetSuccess() *bool
}

type CreateCustomAudienceResponseBody struct {
	// The details of the access denial.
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
	// The ID of the custom audience.
	//
	// example:
	//
	// 393**
	CustomAudienceId *string `json:"CustomAudienceId,omitempty" xml:"CustomAudienceId,omitempty"`
	// The error message.
	//
	// example:
	//
	// OK
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// dd**
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. Valid values:
	//
	// - **true**: The call was successful.
	//
	// - **false**: The call failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateCustomAudienceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomAudienceResponseBody) GoString() string {
	return s.String()
}

func (s *CreateCustomAudienceResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *CreateCustomAudienceResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateCustomAudienceResponseBody) GetCustomAudienceId() *string {
	return s.CustomAudienceId
}

func (s *CreateCustomAudienceResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateCustomAudienceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateCustomAudienceResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateCustomAudienceResponseBody) SetAccessDeniedDetail(v string) *CreateCustomAudienceResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *CreateCustomAudienceResponseBody) SetCode(v string) *CreateCustomAudienceResponseBody {
	s.Code = &v
	return s
}

func (s *CreateCustomAudienceResponseBody) SetCustomAudienceId(v string) *CreateCustomAudienceResponseBody {
	s.CustomAudienceId = &v
	return s
}

func (s *CreateCustomAudienceResponseBody) SetMessage(v string) *CreateCustomAudienceResponseBody {
	s.Message = &v
	return s
}

func (s *CreateCustomAudienceResponseBody) SetRequestId(v string) *CreateCustomAudienceResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateCustomAudienceResponseBody) SetSuccess(v bool) *CreateCustomAudienceResponseBody {
	s.Success = &v
	return s
}

func (s *CreateCustomAudienceResponseBody) Validate() error {
	return dara.Validate(s)
}
