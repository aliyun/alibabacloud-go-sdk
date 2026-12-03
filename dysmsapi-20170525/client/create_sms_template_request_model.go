// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSmsTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApplySceneContent(v string) *CreateSmsTemplateRequest
	GetApplySceneContent() *string
	SetIntlType(v int32) *CreateSmsTemplateRequest
	GetIntlType() *int32
	SetMoreData(v []*string) *CreateSmsTemplateRequest
	GetMoreData() []*string
	SetOwnerId(v int64) *CreateSmsTemplateRequest
	GetOwnerId() *int64
	SetRelatedSignName(v string) *CreateSmsTemplateRequest
	GetRelatedSignName() *string
	SetRemark(v string) *CreateSmsTemplateRequest
	GetRemark() *string
	SetResourceOwnerAccount(v string) *CreateSmsTemplateRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *CreateSmsTemplateRequest
	GetResourceOwnerId() *int64
	SetSaleSkuCode(v string) *CreateSmsTemplateRequest
	GetSaleSkuCode() *string
	SetTemplateContent(v string) *CreateSmsTemplateRequest
	GetTemplateContent() *string
	SetTemplateName(v string) *CreateSmsTemplateRequest
	GetTemplateName() *string
	SetTemplateRule(v string) *CreateSmsTemplateRequest
	GetTemplateRule() *string
	SetTemplateType(v int32) *CreateSmsTemplateRequest
	GetTemplateType() *int32
	SetTrafficDriving(v string) *CreateSmsTemplateRequest
	GetTrafficDriving() *string
}

type CreateSmsTemplateRequest struct {
	// The business scenario.
	//
	//  - If the scenarios of the SMS signature associated with the template is "Online app", `ApplySceneContent` must be an app link starting with `http://` or `https://`.
	//
	//  - If the scenarios of the SMS signature associated with the template is "Registered trademark name" or "Enterprise or public institution name", `ApplySceneContent` is required.
	//
	// example:
	//
	// http://www.aliyun.com/
	ApplySceneContent *string `json:"ApplySceneContent,omitempty" xml:"ApplySceneContent,omitempty"`
	// The international/Hong Kong (China), Macao (China), and Taiwan (China) template type. This parameter is required when the **TemplateType*	- parameter is set to **3**. Valid values:
	//
	// - **0**: SMS notification.
	//
	// - **1**: Promotional SMS.
	//
	// - **2**: Verification code.
	//
	// example:
	//
	// 0
	IntlType *int32 `json:"IntlType,omitempty" xml:"IntlType,omitempty"`
	// Additional materials. You can upload business proof files or business screenshots to help reviewers understand your business details. If you are applying for a promotional SMS template (TemplateType is 2), upload user authorization proof materials. For specifications, see [User authorization proof material upload specifications](https://help.aliyun.com/document_detail/312341.html).
	MoreData []*string `json:"MoreData,omitempty" xml:"MoreData,omitempty" type:"Repeated"`
	OwnerId  *int64    `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The signature name to associate with the template. The associated SMS signature must be an approved signature.
	//
	// <notice>
	//
	// - This parameter is required when the TemplateType parameter is set to **0**, **1**, or **2**.
	//
	// - Associating a signature can improve the review efficiency. The signature associated here is not related to the signature selected when sending SMS messages.</notice>
	//
	// example:
	//
	// Verification code signature
	RelatedSignName *string `json:"RelatedSignName,omitempty" xml:"RelatedSignName,omitempty"`
	// Describe your SMS business scenario or provide an online link to the business scenario, and provide a complete SMS example with variable values filled in. Complete information helps improve the template approval rate. Failure to follow the specifications or leaving this field empty may affect the template review result.
	//
	// example:
	//
	// Apply for verification code SMS
	Remark               *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The Short Message Service specification code. Only verification code type templates support selecting an SMS service specification.
	SaleSkuCode *string `json:"SaleSkuCode,omitempty" xml:"SaleSkuCode,omitempty"`
	// The template content. The content can be up to 500 characters in length.
	//
	// The template content and variable content must comply with the [SMS template specifications](https://help.aliyun.com/document_detail/463161.html). Otherwise, the template will fail the review. You can also view common template examples on the [Apply for template](https://dysms.console.aliyun.com/domestic/text/template/add) page. Using example templates can improve the review efficiency and approval rate. For variable specifications, see [TemplateContent parameter variable specifications](https://help.aliyun.com/document_detail/2806243.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// You are registering a mobile phone number. The verification code is ${code}, valid for 5 minutes
	TemplateContent *string `json:"TemplateContent,omitempty" xml:"TemplateContent,omitempty"`
	// The template name. The name can be up to 30 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// Verification code
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
	// The template variable rules. For how to fill in variable rules, see the [example documentation](https://help.aliyun.com/document_detail/2806243.html).
	//
	// > - This field is required if the SMS template contains variables.
	//
	// example:
	//
	// {"code":"characterWithNumber2"}
	TemplateRule *string `json:"TemplateRule,omitempty" xml:"TemplateRule,omitempty"`
	// The SMS type. Valid values:
	//
	// - **0**: Verification code.
	//
	// - **1**: SMS notification.
	//
	// - **2**: Promotional SMS.
	//
	// - **3**: International/Hong Kong (China), Macao (China), and Taiwan (China) message.
	//
	// > Only users that have completed enterprise identity authentication can apply for promotional SMS and international/Hong Kong (China), Macao (China), and Taiwan (China) messages. For details about the differences between individual and enterprise user privileges, see [Usage notes](https://www.alibabacloud.com/help/en/sms/user-guide/usage-notes).
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	TemplateType *int32 `json:"TemplateType,omitempty" xml:"TemplateType,omitempty"`
	// 	Warning:
	//
	// To manage SMS content security, SMS content that contains traffic-driving information such as phone numbers and links may be blocked by carriers, resulting in delivery failures. Avoid including such information in SMS templates to reduce the risk of delivery failures.
	//
	// The JSON string of the traffic-driving information list.
	//
	// 	Notice: Pass the value as a JSON string.
	//
	// ### 1. Field description:
	//
	// {
	//
	//     "trafficDrivingType":"Traffic-driving type",
	//
	//     "trafficDrivingContent":"Traffic-driving content",
	//
	//     "variableName":"Variable name",
	//
	//     "companyName":"Enterprise or public institution name",
	//
	//     "organizationCode":"Unified social credit code",
	//
	//     "icpNo":"ICP filing/license number",
	//
	//     "icpPicOssKey":"ICP filing screenshot OssKey",
	//
	//     "companyDifferentFromSignQuaReason":"Reason why the enterprise name differs from the signature qualification"
	//
	// }
	//
	// ### 2. Precautions:
	//
	// - If the content is not a variable, do not pass variableName.
	//
	// - If the enterprise or public institution name differs from the enterprise name in the signature qualification, pass companyDifferentFromSignQuaReason.
	//
	// - If trafficDrivingType=DOMAIN, pass all parameters.
	//
	// - If trafficDrivingType is set to other values, pass trafficDrivingType, trafficDrivingContent, variableName (as needed), companyName, organizationCode, and companyDifferentFromSignQuaReason (as needed).
	//
	// ### 3. Enumerated values for trafficDrivingType:
	//
	// 	Warning: Due to regulatory requirements, mobile phone numbers are not supported.
	//
	// - DOMAIN: domain name link.
	//
	// - FIXED_PHONE: landline phone number.
	//
	// - 400_PHONE: phone number starting with 400.
	//
	// - 800_PHONE: phone number starting with 800.
	//
	// - 95_PHONE: phone number starting with 95.
	//
	// - 96_PHONE: phone number starting with 96.
	//
	// - 1_PHONE: phone number starting with 1, 3 to 8 digits.
	//
	// - OTHER_PHONE: other phone number.
	//
	// example:
	//
	// [{"trafficDrivingType":"DOMAIN","trafficDrivingContent":"aliyun.com","companyName":"Alibaba Cloud Computing Co., Ltd.","organizationCode":"91330****73959654P","icpNo":"ZheB2-20****01-4","icpPicOssKey":"db7784d8-cb0c-498f-****-295f1ad6d665_mf29l7nf.png", "companyDifferentFromSignQuaReason":"This is an explanation"},{"trafficDrivingType":"1_PHONE","trafficDrivingContent":"1**86","variableName":"my1Phone","companyName":"Alibaba Cloud Computing Co., Ltd.","organizationCode":"91330****73959654P","companyDifferentFromSignQuaReason":"This is an explanation"}]
	TrafficDriving *string `json:"TrafficDriving,omitempty" xml:"TrafficDriving,omitempty"`
}

func (s CreateSmsTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSmsTemplateRequest) GoString() string {
	return s.String()
}

func (s *CreateSmsTemplateRequest) GetApplySceneContent() *string {
	return s.ApplySceneContent
}

func (s *CreateSmsTemplateRequest) GetIntlType() *int32 {
	return s.IntlType
}

func (s *CreateSmsTemplateRequest) GetMoreData() []*string {
	return s.MoreData
}

func (s *CreateSmsTemplateRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *CreateSmsTemplateRequest) GetRelatedSignName() *string {
	return s.RelatedSignName
}

func (s *CreateSmsTemplateRequest) GetRemark() *string {
	return s.Remark
}

func (s *CreateSmsTemplateRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *CreateSmsTemplateRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *CreateSmsTemplateRequest) GetSaleSkuCode() *string {
	return s.SaleSkuCode
}

func (s *CreateSmsTemplateRequest) GetTemplateContent() *string {
	return s.TemplateContent
}

func (s *CreateSmsTemplateRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *CreateSmsTemplateRequest) GetTemplateRule() *string {
	return s.TemplateRule
}

func (s *CreateSmsTemplateRequest) GetTemplateType() *int32 {
	return s.TemplateType
}

func (s *CreateSmsTemplateRequest) GetTrafficDriving() *string {
	return s.TrafficDriving
}

func (s *CreateSmsTemplateRequest) SetApplySceneContent(v string) *CreateSmsTemplateRequest {
	s.ApplySceneContent = &v
	return s
}

func (s *CreateSmsTemplateRequest) SetIntlType(v int32) *CreateSmsTemplateRequest {
	s.IntlType = &v
	return s
}

func (s *CreateSmsTemplateRequest) SetMoreData(v []*string) *CreateSmsTemplateRequest {
	s.MoreData = v
	return s
}

func (s *CreateSmsTemplateRequest) SetOwnerId(v int64) *CreateSmsTemplateRequest {
	s.OwnerId = &v
	return s
}

func (s *CreateSmsTemplateRequest) SetRelatedSignName(v string) *CreateSmsTemplateRequest {
	s.RelatedSignName = &v
	return s
}

func (s *CreateSmsTemplateRequest) SetRemark(v string) *CreateSmsTemplateRequest {
	s.Remark = &v
	return s
}

func (s *CreateSmsTemplateRequest) SetResourceOwnerAccount(v string) *CreateSmsTemplateRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *CreateSmsTemplateRequest) SetResourceOwnerId(v int64) *CreateSmsTemplateRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *CreateSmsTemplateRequest) SetSaleSkuCode(v string) *CreateSmsTemplateRequest {
	s.SaleSkuCode = &v
	return s
}

func (s *CreateSmsTemplateRequest) SetTemplateContent(v string) *CreateSmsTemplateRequest {
	s.TemplateContent = &v
	return s
}

func (s *CreateSmsTemplateRequest) SetTemplateName(v string) *CreateSmsTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *CreateSmsTemplateRequest) SetTemplateRule(v string) *CreateSmsTemplateRequest {
	s.TemplateRule = &v
	return s
}

func (s *CreateSmsTemplateRequest) SetTemplateType(v int32) *CreateSmsTemplateRequest {
	s.TemplateType = &v
	return s
}

func (s *CreateSmsTemplateRequest) SetTrafficDriving(v string) *CreateSmsTemplateRequest {
	s.TrafficDriving = &v
	return s
}

func (s *CreateSmsTemplateRequest) Validate() error {
	return dara.Validate(s)
}
