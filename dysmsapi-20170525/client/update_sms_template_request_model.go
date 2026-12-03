// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSmsTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApplySceneContent(v string) *UpdateSmsTemplateRequest
	GetApplySceneContent() *string
	SetIntlType(v int32) *UpdateSmsTemplateRequest
	GetIntlType() *int32
	SetMoreData(v []*string) *UpdateSmsTemplateRequest
	GetMoreData() []*string
	SetOwnerId(v int64) *UpdateSmsTemplateRequest
	GetOwnerId() *int64
	SetRelatedSignName(v string) *UpdateSmsTemplateRequest
	GetRelatedSignName() *string
	SetRemark(v string) *UpdateSmsTemplateRequest
	GetRemark() *string
	SetResourceOwnerAccount(v string) *UpdateSmsTemplateRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *UpdateSmsTemplateRequest
	GetResourceOwnerId() *int64
	SetSaleSkuCode(v string) *UpdateSmsTemplateRequest
	GetSaleSkuCode() *string
	SetTemplateCode(v string) *UpdateSmsTemplateRequest
	GetTemplateCode() *string
	SetTemplateContent(v string) *UpdateSmsTemplateRequest
	GetTemplateContent() *string
	SetTemplateName(v string) *UpdateSmsTemplateRequest
	GetTemplateName() *string
	SetTemplateRule(v string) *UpdateSmsTemplateRequest
	GetTemplateRule() *string
	SetTemplateType(v int32) *UpdateSmsTemplateRequest
	GetTemplateType() *int32
	SetTrafficDriving(v string) *UpdateSmsTemplateRequest
	GetTrafficDriving() *string
}

type UpdateSmsTemplateRequest struct {
	// The business scenario.
	//
	//  - If the scenario of the SMS signature associated with the template is "Online APP", `ApplySceneContent` must be an app link that starts with `http://` or `https://`.
	//
	//  - If the scenario of the SMS signature associated with the template is "Registered trademark name" or "Enterprise or public institution name", `ApplySceneContent` is required.
	//
	// example:
	//
	// http://www.aliyun.com/
	ApplySceneContent *string `json:"ApplySceneContent,omitempty" xml:"ApplySceneContent,omitempty"`
	// The international or Chinese Hong Kong, Chinese Macao, or Chinese Taiwan template type. When the **TemplateType*	- parameter is set to **3**, set this parameter for international or Chinese Hong Kong, Chinese Macao, or Chinese Taiwan templates. Valid values:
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
	// Additional materials. You can upload supplementary business proof files or business screenshots to help reviewers understand your business details. If the SMS template you are applying for is a promotional SMS (TemplateType is 2), upload user authorization proof materials. For details, see [User authorization proof material upload specifications](https://help.aliyun.com/document_detail/312341.html).
	MoreData []*string `json:"MoreData,omitempty" xml:"MoreData,omitempty" type:"Repeated"`
	OwnerId  *int64    `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The SMS signature associated with the template application.
	//
	// example:
	//
	// Alibaba Cloud
	RelatedSignName *string `json:"RelatedSignName,omitempty" xml:"RelatedSignName,omitempty"`
	// Describe the business scenario in which you use SMS or provide an online link to the business scenario. Provide a complete SMS example with variable content filled in. Complete information helps improve the template review pass rate. If you do not fill in the information as required or leave it empty, the template review may be affected.
	//
	// example:
	//
	// Verification code for login scenario
	Remark               *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The Short Message Service specification code. Only verification code type templates support selecting an SMS service specification.
	SaleSkuCode *string `json:"SaleSkuCode,omitempty" xml:"SaleSkuCode,omitempty"`
	// The code of the template that failed the review. You can view the codes of templates that failed the review on the [China Mainland Messages > Template Management](https://dysms.console.aliyun.com/domestic/text/template) tab in the console. You can also call the [QuerySmsTemplateList](~~QuerySmsTemplateList~~) operation to query the codes of templates that failed the review.
	//
	// This parameter is required.
	//
	// example:
	//
	// SMS_152550****
	TemplateCode *string `json:"TemplateCode,omitempty" xml:"TemplateCode,omitempty"`
	// The template content. The content can be up to 500 characters in length.
	//
	// The template content and variable content must comply with the [SMS template specifications](https://help.aliyun.com/document_detail/463161.html). Otherwise, the template will fail the review. You can also view common template examples on the [Apply for Template](https://dysms.console.aliyun.com/domestic/text/template/add) page. Using example templates can improve the review efficiency and success rate. For variable specifications, see [TemplateContent parameter variable specifications](https://help.aliyun.com/document_detail/2806243.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// You are applying for mobile registration. The verification code is ${code}, valid for 5 minutes!
	TemplateContent *string `json:"TemplateContent,omitempty" xml:"TemplateContent,omitempty"`
	// The template name. The name can be up to 30 characters in length. You can view the names of templates that failed the review on the [China Mainland Messages > Template Management](https://dysms.console.aliyun.com/domestic/text/template) tab in the console. You can also call the [QuerySmsTemplateList](~~QuerySmsTemplateList~~) operation to query the names of SMS templates that failed the review.
	//
	// This parameter is required.
	//
	// example:
	//
	// Verification code template
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
	// The template variable rules. For information about how to fill in variable rules, see the [example documentation](https://help.aliyun.com/document_detail/2806243.html).
	//
	// example:
	//
	// {"code":"characterWithNumber"}
	TemplateRule *string `json:"TemplateRule,omitempty" xml:"TemplateRule,omitempty"`
	// The SMS type. Valid values:
	//
	// - **0**: Verification code.
	//
	// - **1**: SMS notification.
	//
	// - **2**: Promotional SMS.
	//
	// - **3**: International or Chinese Hong Kong, Chinese Macao, or Chinese Taiwan message.
	//
	// > Only enterprise-authenticated users can apply for promotional SMS and international or Chinese Hong Kong, Chinese Macao, or Chinese Taiwan messages. For details about the differences between individual and enterprise user privileges, see [Usage notes](https://www.alibabacloud.com/help/en/sms/user-guide/usage-notes).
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
	// 	Notice: The value is in JSON format. Convert it to a string before passing it in.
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
	//     "companyDifferentFromSignQuaReason":"Reason why the enterprise or public institution name differs from the signature qualification"
	//
	// }
	//
	// ### 2. Precautions:
	//
	// - If the value is not a variable, do not pass in variableName.
	//
	// - If the enterprise or public institution name differs from the enterprise or public institution name in the signature qualification, pass in companyDifferentFromSignQuaReason.
	//
	// - If trafficDrivingType=DOMAIN, pass in all parameters.
	//
	// - If trafficDrivingType is set to other values, pass in trafficDrivingType, trafficDrivingContent, variableName (as needed), companyName, organizationCode, and companyDifferentFromSignQuaReason (as needed).
	//
	// ### 3. Enumeration values for trafficDrivingType:
	//
	// 	Warning: Due to regulatory requirements, mobile phone numbers are not supported.
	//
	// - DOMAIN: Domain name link.
	//
	// - FIXED_PHONE: Landline phone number.
	//
	// - 400_PHONE: Phone number starting with 400.
	//
	// - 800_PHONE: Phone number starting with 800.
	//
	// - 95_PHONE: Phone number starting with 95.
	//
	// - 96_PHONE: Phone number starting with 96.
	//
	// - 1_PHONE: Phone number starting with 1, 3 to 8 digits.
	//
	// - OTHER_PHONE: Other phone numbers.
	//
	// example:
	//
	// [{"trafficDrivingType":"DOMAIN","trafficDrivingContent":"aliyun.com","companyName":"Alibaba Cloud Computing Co., Ltd.","organizationCode":"91330****73959654P","icpNo":"ZheB2-20****01-4","icpPicOssKey":"db7784d8-cb0c-498f-****-295f1ad6d665_mf29l7nf.png","companyDifferentFromSignQuaReason":"This is an explanatory note"},{"trafficDrivingType":"1_PHONE","trafficDrivingContent":"1**86","variableName":"my1Phone","companyName":"Alibaba Cloud Computing Co., Ltd.","organizationCode":"91330****73959654P","companyDifferentFromSignQuaReason":"This is an explanatory note"}]
	TrafficDriving *string `json:"TrafficDriving,omitempty" xml:"TrafficDriving,omitempty"`
}

func (s UpdateSmsTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSmsTemplateRequest) GoString() string {
	return s.String()
}

func (s *UpdateSmsTemplateRequest) GetApplySceneContent() *string {
	return s.ApplySceneContent
}

func (s *UpdateSmsTemplateRequest) GetIntlType() *int32 {
	return s.IntlType
}

func (s *UpdateSmsTemplateRequest) GetMoreData() []*string {
	return s.MoreData
}

func (s *UpdateSmsTemplateRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *UpdateSmsTemplateRequest) GetRelatedSignName() *string {
	return s.RelatedSignName
}

func (s *UpdateSmsTemplateRequest) GetRemark() *string {
	return s.Remark
}

func (s *UpdateSmsTemplateRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *UpdateSmsTemplateRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *UpdateSmsTemplateRequest) GetSaleSkuCode() *string {
	return s.SaleSkuCode
}

func (s *UpdateSmsTemplateRequest) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *UpdateSmsTemplateRequest) GetTemplateContent() *string {
	return s.TemplateContent
}

func (s *UpdateSmsTemplateRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *UpdateSmsTemplateRequest) GetTemplateRule() *string {
	return s.TemplateRule
}

func (s *UpdateSmsTemplateRequest) GetTemplateType() *int32 {
	return s.TemplateType
}

func (s *UpdateSmsTemplateRequest) GetTrafficDriving() *string {
	return s.TrafficDriving
}

func (s *UpdateSmsTemplateRequest) SetApplySceneContent(v string) *UpdateSmsTemplateRequest {
	s.ApplySceneContent = &v
	return s
}

func (s *UpdateSmsTemplateRequest) SetIntlType(v int32) *UpdateSmsTemplateRequest {
	s.IntlType = &v
	return s
}

func (s *UpdateSmsTemplateRequest) SetMoreData(v []*string) *UpdateSmsTemplateRequest {
	s.MoreData = v
	return s
}

func (s *UpdateSmsTemplateRequest) SetOwnerId(v int64) *UpdateSmsTemplateRequest {
	s.OwnerId = &v
	return s
}

func (s *UpdateSmsTemplateRequest) SetRelatedSignName(v string) *UpdateSmsTemplateRequest {
	s.RelatedSignName = &v
	return s
}

func (s *UpdateSmsTemplateRequest) SetRemark(v string) *UpdateSmsTemplateRequest {
	s.Remark = &v
	return s
}

func (s *UpdateSmsTemplateRequest) SetResourceOwnerAccount(v string) *UpdateSmsTemplateRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *UpdateSmsTemplateRequest) SetResourceOwnerId(v int64) *UpdateSmsTemplateRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *UpdateSmsTemplateRequest) SetSaleSkuCode(v string) *UpdateSmsTemplateRequest {
	s.SaleSkuCode = &v
	return s
}

func (s *UpdateSmsTemplateRequest) SetTemplateCode(v string) *UpdateSmsTemplateRequest {
	s.TemplateCode = &v
	return s
}

func (s *UpdateSmsTemplateRequest) SetTemplateContent(v string) *UpdateSmsTemplateRequest {
	s.TemplateContent = &v
	return s
}

func (s *UpdateSmsTemplateRequest) SetTemplateName(v string) *UpdateSmsTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *UpdateSmsTemplateRequest) SetTemplateRule(v string) *UpdateSmsTemplateRequest {
	s.TemplateRule = &v
	return s
}

func (s *UpdateSmsTemplateRequest) SetTemplateType(v int32) *UpdateSmsTemplateRequest {
	s.TemplateType = &v
	return s
}

func (s *UpdateSmsTemplateRequest) SetTrafficDriving(v string) *UpdateSmsTemplateRequest {
	s.TrafficDriving = &v
	return s
}

func (s *UpdateSmsTemplateRequest) Validate() error {
	return dara.Validate(s)
}
