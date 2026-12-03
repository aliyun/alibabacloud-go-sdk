// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQuerySmsTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *QuerySmsTemplateResponseBody
	GetCode() *string
	SetCreateDate(v string) *QuerySmsTemplateResponseBody
	GetCreateDate() *string
	SetMessage(v string) *QuerySmsTemplateResponseBody
	GetMessage() *string
	SetReason(v string) *QuerySmsTemplateResponseBody
	GetReason() *string
	SetRequestId(v string) *QuerySmsTemplateResponseBody
	GetRequestId() *string
	SetTemplateCode(v string) *QuerySmsTemplateResponseBody
	GetTemplateCode() *string
	SetTemplateContent(v string) *QuerySmsTemplateResponseBody
	GetTemplateContent() *string
	SetTemplateName(v string) *QuerySmsTemplateResponseBody
	GetTemplateName() *string
	SetTemplateStatus(v int32) *QuerySmsTemplateResponseBody
	GetTemplateStatus() *int32
	SetTemplateType(v int32) *QuerySmsTemplateResponseBody
	GetTemplateType() *int32
}

type QuerySmsTemplateResponseBody struct {
	// The request status code.
	//
	// - A value of OK indicates that the request is successful.
	//
	// - For other error codes, see [Error codes](https://help.aliyun.com/document_detail/101346.html).
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The time when the SMS template was created.
	//
	// example:
	//
	// 2024-06-03 10:02:34
	CreateDate *string `json:"CreateDate,omitempty" xml:"CreateDate,omitempty"`
	// The description of the status code.
	//
	// example:
	//
	// OK
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The template review remark.
	//
	// - If the review status is **Approved*	- or **Under review**, Reason returns "No review remark".
	//
	// - If the review status is **Rejected**, Reason returns the specific cause of the rejection.
	//
	// example:
	//
	// No review remark
	Reason *string `json:"Reason,omitempty" xml:"Reason,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0A974B78-02BF-4C79-ADF3-90CFBA1B55B1
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The SMS template code.
	//
	// example:
	//
	// SMS_1525****
	TemplateCode *string `json:"TemplateCode,omitempty" xml:"TemplateCode,omitempty"`
	// The SMS template content.
	//
	// example:
	//
	// Dear member! Alibaba Cloud SMS wishes you a Happy New Year!
	TemplateContent *string `json:"TemplateContent,omitempty" xml:"TemplateContent,omitempty"`
	// The SMS template name.
	//
	// example:
	//
	// SMS notification
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
	// The template review status. Valid values:
	//
	// - **0**: Under review.
	//
	// - **1**: Approved.
	//
	// - **2**: Rejected. The cause of the failure is returned. Refer to [Suggestions for handling SMS review failures](https://help.aliyun.com/document_detail/65990.html), call the [ModifySmsTemplate](https://help.aliyun.com/document_detail/419287.html) API operation, or modify the SMS template on the [Template Management](https://dysms.console.aliyun.com/domestic/text/template) page.
	//
	// - **10**: Review canceled.
	//
	// example:
	//
	// 0
	TemplateStatus *int32 `json:"TemplateStatus,omitempty" xml:"TemplateStatus,omitempty"`
	// The SMS type. Valid values:
	//
	// - **0**: Verification code.
	//
	// - **1**: SMS notification.
	//
	// - **2**: Promotional message.
	//
	// - **3**: International and Hong Kong, Macao, and Taiwan message.
	//
	// example:
	//
	// 1
	TemplateType *int32 `json:"TemplateType,omitempty" xml:"TemplateType,omitempty"`
}

func (s QuerySmsTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QuerySmsTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *QuerySmsTemplateResponseBody) GetCode() *string {
	return s.Code
}

func (s *QuerySmsTemplateResponseBody) GetCreateDate() *string {
	return s.CreateDate
}

func (s *QuerySmsTemplateResponseBody) GetMessage() *string {
	return s.Message
}

func (s *QuerySmsTemplateResponseBody) GetReason() *string {
	return s.Reason
}

func (s *QuerySmsTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QuerySmsTemplateResponseBody) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *QuerySmsTemplateResponseBody) GetTemplateContent() *string {
	return s.TemplateContent
}

func (s *QuerySmsTemplateResponseBody) GetTemplateName() *string {
	return s.TemplateName
}

func (s *QuerySmsTemplateResponseBody) GetTemplateStatus() *int32 {
	return s.TemplateStatus
}

func (s *QuerySmsTemplateResponseBody) GetTemplateType() *int32 {
	return s.TemplateType
}

func (s *QuerySmsTemplateResponseBody) SetCode(v string) *QuerySmsTemplateResponseBody {
	s.Code = &v
	return s
}

func (s *QuerySmsTemplateResponseBody) SetCreateDate(v string) *QuerySmsTemplateResponseBody {
	s.CreateDate = &v
	return s
}

func (s *QuerySmsTemplateResponseBody) SetMessage(v string) *QuerySmsTemplateResponseBody {
	s.Message = &v
	return s
}

func (s *QuerySmsTemplateResponseBody) SetReason(v string) *QuerySmsTemplateResponseBody {
	s.Reason = &v
	return s
}

func (s *QuerySmsTemplateResponseBody) SetRequestId(v string) *QuerySmsTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *QuerySmsTemplateResponseBody) SetTemplateCode(v string) *QuerySmsTemplateResponseBody {
	s.TemplateCode = &v
	return s
}

func (s *QuerySmsTemplateResponseBody) SetTemplateContent(v string) *QuerySmsTemplateResponseBody {
	s.TemplateContent = &v
	return s
}

func (s *QuerySmsTemplateResponseBody) SetTemplateName(v string) *QuerySmsTemplateResponseBody {
	s.TemplateName = &v
	return s
}

func (s *QuerySmsTemplateResponseBody) SetTemplateStatus(v int32) *QuerySmsTemplateResponseBody {
	s.TemplateStatus = &v
	return s
}

func (s *QuerySmsTemplateResponseBody) SetTemplateType(v int32) *QuerySmsTemplateResponseBody {
	s.TemplateType = &v
	return s
}

func (s *QuerySmsTemplateResponseBody) Validate() error {
	return dara.Validate(s)
}
