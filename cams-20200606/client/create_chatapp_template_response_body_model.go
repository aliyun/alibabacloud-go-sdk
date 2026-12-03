// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateChatappTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *CreateChatappTemplateResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *CreateChatappTemplateResponseBody
	GetCode() *string
	SetData(v *CreateChatappTemplateResponseBodyData) *CreateChatappTemplateResponseBody
	GetData() *CreateChatappTemplateResponseBodyData
	SetMessage(v string) *CreateChatappTemplateResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateChatappTemplateResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateChatappTemplateResponseBody
	GetSuccess() *bool
}

type CreateChatappTemplateResponseBody struct {
	// The details of the access denied error.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The request status code.
	//
	// - A value of OK indicates that the request is successful.
	//
	// - For other error codes, see [Error codes](https://www.alibabacloud.com/help/zh/cams/latest/api-error-codes).
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
	Data *CreateChatappTemplateResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error message.
	//
	// example:
	//
	// User not authorized to operate on the specified resource.
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 90E63D28-E31D-1EB2-8939-A94866411B2D
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. Valid values:
	//
	// - **true**: The call is successful.
	//
	// - **false**: The call fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateChatappTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateChatappTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *CreateChatappTemplateResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *CreateChatappTemplateResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateChatappTemplateResponseBody) GetData() *CreateChatappTemplateResponseBodyData {
	return s.Data
}

func (s *CreateChatappTemplateResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateChatappTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateChatappTemplateResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateChatappTemplateResponseBody) SetAccessDeniedDetail(v string) *CreateChatappTemplateResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *CreateChatappTemplateResponseBody) SetCode(v string) *CreateChatappTemplateResponseBody {
	s.Code = &v
	return s
}

func (s *CreateChatappTemplateResponseBody) SetData(v *CreateChatappTemplateResponseBodyData) *CreateChatappTemplateResponseBody {
	s.Data = v
	return s
}

func (s *CreateChatappTemplateResponseBody) SetMessage(v string) *CreateChatappTemplateResponseBody {
	s.Message = &v
	return s
}

func (s *CreateChatappTemplateResponseBody) SetRequestId(v string) *CreateChatappTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateChatappTemplateResponseBody) SetSuccess(v bool) *CreateChatappTemplateResponseBody {
	s.Success = &v
	return s
}

func (s *CreateChatappTemplateResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateChatappTemplateResponseBodyData struct {
	// The template code.
	//
	// example:
	//
	// SMS_232907****
	TemplateCode *string `json:"TemplateCode,omitempty" xml:"TemplateCode,omitempty"`
	// The template name.
	//
	// example:
	//
	// hello_whatsapp
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
}

func (s CreateChatappTemplateResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateChatappTemplateResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateChatappTemplateResponseBodyData) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *CreateChatappTemplateResponseBodyData) GetTemplateName() *string {
	return s.TemplateName
}

func (s *CreateChatappTemplateResponseBodyData) SetTemplateCode(v string) *CreateChatappTemplateResponseBodyData {
	s.TemplateCode = &v
	return s
}

func (s *CreateChatappTemplateResponseBodyData) SetTemplateName(v string) *CreateChatappTemplateResponseBodyData {
	s.TemplateName = &v
	return s
}

func (s *CreateChatappTemplateResponseBodyData) Validate() error {
	return dara.Validate(s)
}
