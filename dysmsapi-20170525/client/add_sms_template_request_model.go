// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddSmsTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOwnerId(v int64) *AddSmsTemplateRequest
	GetOwnerId() *int64
	SetRemark(v string) *AddSmsTemplateRequest
	GetRemark() *string
	SetResourceOwnerAccount(v string) *AddSmsTemplateRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *AddSmsTemplateRequest
	GetResourceOwnerId() *int64
	SetTemplateContent(v string) *AddSmsTemplateRequest
	GetTemplateContent() *string
	SetTemplateName(v string) *AddSmsTemplateRequest
	GetTemplateName() *string
	SetTemplateType(v int32) *AddSmsTemplateRequest
	GetTemplateType() *int32
}

type AddSmsTemplateRequest struct {
	OwnerId *int64 `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The description of the SMS template application. The description can be up to 100 characters in length.
	//
	// The description serves as reference information for template review. A complete description helps reviewers understand your business scenario and improves review efficiency. Guidelines:
	//
	// - Provide the usage scenario of your launched business.
	//
	// - Provide real-scenario SMS examples that reflect your business scenario.
	//
	// - Provide the parameter values of variables and describe the business scenario and the reason for selecting the variable attributes in detail.
	//
	// - Provide the website link, ICP-filed domain name, or app marketplace download link of your actual business.
	//
	// - For logon scenarios, provide a test account and password.
	//
	// This parameter is required.
	//
	// example:
	//
	// Apply for verification code SMS.
	Remark               *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The template content. The content can be up to 500 characters in length.
	//
	// The template content and variable content must comply with the [SMS template specifications](https://help.aliyun.com/document_detail/463161.html). Otherwise, the template will fail the review. You can also view common template examples on the [Apply for template](https://dysms.console.aliyun.com/domestic/text/template/add) page. Using example templates can improve the review efficiency and approval rate. For more information about variable specifications, see [TemplateContent parameter variable specifications](https://help.aliyun.com/document_detail/2806243.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// You are applying for mobile registration. The verification code is ${code}, valid for 5 minutes.
	TemplateContent *string `json:"TemplateContent,omitempty" xml:"TemplateContent,omitempty"`
	// The template name. The name can be up to 30 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// Verification code.
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
	// The SMS type. Valid values:
	//
	// - **0**: authenticate.
	//
	// - **1**: SMS notification.
	//
	// - **2**: promotional SMS.
	//
	// - **3**: international/Hong Kong, Macao, and Taiwan message.
	//
	// > Only users who verify your identity - Enterprise account can apply for promotional SMS messages and international/Hong Kong, Macao, and Taiwan messages. For details about the differences between individual and enterprise user privileges, see [Before you begin](https://help.aliyun.com/document_detail/55324.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	TemplateType *int32 `json:"TemplateType,omitempty" xml:"TemplateType,omitempty"`
}

func (s AddSmsTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s AddSmsTemplateRequest) GoString() string {
	return s.String()
}

func (s *AddSmsTemplateRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *AddSmsTemplateRequest) GetRemark() *string {
	return s.Remark
}

func (s *AddSmsTemplateRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *AddSmsTemplateRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *AddSmsTemplateRequest) GetTemplateContent() *string {
	return s.TemplateContent
}

func (s *AddSmsTemplateRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *AddSmsTemplateRequest) GetTemplateType() *int32 {
	return s.TemplateType
}

func (s *AddSmsTemplateRequest) SetOwnerId(v int64) *AddSmsTemplateRequest {
	s.OwnerId = &v
	return s
}

func (s *AddSmsTemplateRequest) SetRemark(v string) *AddSmsTemplateRequest {
	s.Remark = &v
	return s
}

func (s *AddSmsTemplateRequest) SetResourceOwnerAccount(v string) *AddSmsTemplateRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *AddSmsTemplateRequest) SetResourceOwnerId(v int64) *AddSmsTemplateRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *AddSmsTemplateRequest) SetTemplateContent(v string) *AddSmsTemplateRequest {
	s.TemplateContent = &v
	return s
}

func (s *AddSmsTemplateRequest) SetTemplateName(v string) *AddSmsTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *AddSmsTemplateRequest) SetTemplateType(v int32) *AddSmsTemplateRequest {
	s.TemplateType = &v
	return s
}

func (s *AddSmsTemplateRequest) Validate() error {
	return dara.Validate(s)
}
