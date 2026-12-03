// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySmsTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOwnerId(v int64) *ModifySmsTemplateRequest
	GetOwnerId() *int64
	SetRemark(v string) *ModifySmsTemplateRequest
	GetRemark() *string
	SetResourceOwnerAccount(v string) *ModifySmsTemplateRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *ModifySmsTemplateRequest
	GetResourceOwnerId() *int64
	SetTemplateCode(v string) *ModifySmsTemplateRequest
	GetTemplateCode() *string
	SetTemplateContent(v string) *ModifySmsTemplateRequest
	GetTemplateContent() *string
	SetTemplateName(v string) *ModifySmsTemplateRequest
	GetTemplateName() *string
	SetTemplateType(v int32) *ModifySmsTemplateRequest
	GetTemplateType() *int32
}

type ModifySmsTemplateRequest struct {
	OwnerId *int64 `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The application description for the SMS template. The description can be up to 100 characters in length.
	//
	// This is reference information for template review. A complete application description helps reviewers understand your business scenarios and improves review efficiency. Guidelines:
	//
	// - You can provide the usage scenarios of your launched business.
	//
	// - You can provide SMS examples in real scenarios to reflect your business scenarios.
	//
	// - You can provide the parameter passing content of variables to describe the business usage scenarios in detail and explain the reasons for choosing the variable attributes.
	//
	// - You can provide website links, ICP-filed domain names, or app store download links for your actual business.
	//
	// - For logon scenarios, you can provide a test account and password.
	//
	// This parameter is required.
	//
	// example:
	//
	// Mobile phone registration and logon
	Remark               *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The code of the SMS template that failed the review.
	//
	// - Call the [QuerySmsTemplateList](https://help.aliyun.com/document_detail/419288.html) API operation to obtain the code of the SMS template that failed the review.
	//
	// - View the code of the SMS template that failed the review on the [Template Management](https://dysms.console.aliyun.com/domestic/text/template) page.
	//
	// This parameter is required.
	//
	// example:
	//
	// SMS_15255****
	TemplateCode *string `json:"TemplateCode,omitempty" xml:"TemplateCode,omitempty"`
	// The template content. The content can be up to 500 characters in length.
	//
	// The template content and variable content must comply with the [SMS template specifications](https://help.aliyun.com/document_detail/463161.html). Otherwise, the template fails the review. You can also view common template examples on the [Apply for Template](https://dysms.console.aliyun.com/domestic/text/template/add) page. Using example templates can improve review efficiency and success rate. For variable specifications, see [Variable specifications for the TemplateContent parameter](https://help.aliyun.com/document_detail/2806243.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// You are applying for mobile phone registration. The verification code is: ${code}. It is valid for 5 minutes!
	TemplateContent *string `json:"TemplateContent,omitempty" xml:"TemplateContent,omitempty"`
	// The template name. The name must be 1 to 30 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// Verification code template
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
	// The SMS type. Valid values:
	//
	// - **0**: Verification code.
	//
	// - **1**: SMS notification.
	//
	// - **2**: Promotional SMS.
	//
	// - **3**: International, Hong Kong, Macao, and Taiwan messages.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	TemplateType *int32 `json:"TemplateType,omitempty" xml:"TemplateType,omitempty"`
}

func (s ModifySmsTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifySmsTemplateRequest) GoString() string {
	return s.String()
}

func (s *ModifySmsTemplateRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ModifySmsTemplateRequest) GetRemark() *string {
	return s.Remark
}

func (s *ModifySmsTemplateRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ModifySmsTemplateRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ModifySmsTemplateRequest) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *ModifySmsTemplateRequest) GetTemplateContent() *string {
	return s.TemplateContent
}

func (s *ModifySmsTemplateRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *ModifySmsTemplateRequest) GetTemplateType() *int32 {
	return s.TemplateType
}

func (s *ModifySmsTemplateRequest) SetOwnerId(v int64) *ModifySmsTemplateRequest {
	s.OwnerId = &v
	return s
}

func (s *ModifySmsTemplateRequest) SetRemark(v string) *ModifySmsTemplateRequest {
	s.Remark = &v
	return s
}

func (s *ModifySmsTemplateRequest) SetResourceOwnerAccount(v string) *ModifySmsTemplateRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ModifySmsTemplateRequest) SetResourceOwnerId(v int64) *ModifySmsTemplateRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ModifySmsTemplateRequest) SetTemplateCode(v string) *ModifySmsTemplateRequest {
	s.TemplateCode = &v
	return s
}

func (s *ModifySmsTemplateRequest) SetTemplateContent(v string) *ModifySmsTemplateRequest {
	s.TemplateContent = &v
	return s
}

func (s *ModifySmsTemplateRequest) SetTemplateName(v string) *ModifySmsTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *ModifySmsTemplateRequest) SetTemplateType(v int32) *ModifySmsTemplateRequest {
	s.TemplateType = &v
	return s
}

func (s *ModifySmsTemplateRequest) Validate() error {
	return dara.Validate(s)
}
