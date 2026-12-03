// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSmsSignShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppIcpRecordId(v int64) *CreateSmsSignShrinkRequest
	GetAppIcpRecordId() *int64
	SetApplySceneContent(v string) *CreateSmsSignShrinkRequest
	GetApplySceneContent() *string
	SetAuthorizationLetterId(v int64) *CreateSmsSignShrinkRequest
	GetAuthorizationLetterId() *int64
	SetMoreDataShrink(v string) *CreateSmsSignShrinkRequest
	GetMoreDataShrink() *string
	SetOwnerId(v int64) *CreateSmsSignShrinkRequest
	GetOwnerId() *int64
	SetQualificationId(v int64) *CreateSmsSignShrinkRequest
	GetQualificationId() *int64
	SetRemark(v string) *CreateSmsSignShrinkRequest
	GetRemark() *string
	SetResourceOwnerAccount(v string) *CreateSmsSignShrinkRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *CreateSmsSignShrinkRequest
	GetResourceOwnerId() *int64
	SetSignName(v string) *CreateSmsSignShrinkRequest
	GetSignName() *string
	SetSignSource(v int32) *CreateSmsSignShrinkRequest
	GetSignSource() *int32
	SetSignType(v int32) *CreateSmsSignShrinkRequest
	GetSignType() *int32
	SetThirdParty(v bool) *CreateSmsSignShrinkRequest
	GetThirdParty() *bool
	SetTrademarkId(v int64) *CreateSmsSignShrinkRequest
	GetTrademarkId() *int64
}

type CreateSmsSignShrinkRequest struct {
	// The ID of the app ICP filing entity.
	//
	// > - When SignSource is 2, the ICP filing entity ID is required.
	//
	// > - You can obtain the ICP filing entity ID by calling the [Create an ICP filing entity](~~CreateSmsAppIcpRecord~~) API operation.
	//
	// example:
	//
	// 10000****029
	AppIcpRecordId *int64 `json:"AppIcpRecordId,omitempty" xml:"AppIcpRecordId,omitempty"`
	// 	Notice: Signatures from launched apps are no longer supported.
	//
	// The app store link. If the signature source is "Launched App", which means the value of SignSource is 2, enter an app store link starting with http:// or https://, and ensure that the app is launched.
	//
	// example:
	//
	// http://www.aliyun.com/
	ApplySceneContent *string `json:"ApplySceneContent,omitempty" xml:"ApplySceneContent,omitempty"`
	// The ID of the letter of authorization. When the signature is for third-party use, the letter of authorization ID cannot be empty, otherwise the signature review will fail. The unified social credit code in the letter of authorization must be consistent with the unified social credit code field in the qualification information bound to the signature, otherwise the signature creation fails.
	//
	// example:
	//
	// 1000********1234
	AuthorizationLetterId *int64 `json:"AuthorizationLetterId,omitempty" xml:"AuthorizationLetterId,omitempty"`
	// Additional materials. Upload supplementary business proof documents or business screenshots to help reviewers understand your business details. For more information, see [Signature application materials](~~108076#section-xup-k46-yi4~~) to upload relevant materials.
	MoreDataShrink *string `json:"MoreData,omitempty" xml:"MoreData,omitempty"`
	OwnerId        *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The ID of the approved qualification.
	//
	// > - Before applying for a text message signature, [apply for a qualification](https://help.aliyun.com/document_detail/2539801.html) first.
	//
	// > - You can view the qualification ID on the [Qualification Management](https://dysms.console.aliyun.com/domestic/text/qualification) page.
	//
	// This parameter is required.
	//
	// example:
	//
	// 8563**
	QualificationId *int64 `json:"QualificationId,omitempty" xml:"QualificationId,omitempty"`
	// The scenario description of the text message signature. This is one of the reference information for signature review. The length cannot exceed 200 characters.
	//
	// >  - You can provide the usage scenarios of launched services and provide website links or app store download links of the actual services.
	//
	// >  - You can provide a complete text message example to reflect your business scenario.
	//
	// >  - You can provide the parameter passing content of variables to describe the business usage scenarios and the reasons for choosing this variable attribute in detail.
	//
	// >  - If the signature involves government or enterprise institutions, note the fixed telephone number of the institution.
	//
	// Complete application descriptions improve the review efficiency of signatures and templates. Failure to fill in or filling in incorrectly according to the specifications may affect the approval of your signature review.
	//
	// example:
	//
	// Use verification codes for logon scenarios
	Remark               *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The name of the signature. The signature name must comply with the [Signature specifications](~~108076#section-0p8-qn8-mmy~~):
	//
	// - The length is limited to 2 to 18 characters. Words such as "test" are not supported.
	//
	// - Symbols such as [], (), and [] are not supported. Special characters such as enumeration commas, commas, periods, and spaces are not supported.
	//
	// > - The signature name is case-sensitive. For example, [Aliyun Communication] and [aliyun Communication] are considered two different signatures.
	//
	// > - If your verification code signature and general signature have the same name, the system uses the general signature to send text messages by default.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alibaba Cloud Verification Code
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
	// The source of the signature. Valid values:
	//
	// -  **0**: The full name or abbreviation of an enterprise or institution. **(Recommended)**
	//
	// -  **5**: The full name or abbreviation of a trademark.
	//
	// -  **2**: The full name or abbreviation of an app. **(Not recommended)**
	//
	// For detailed descriptions of signature sources, see [Signature sources](~~108076#section-fow-bfu-wo9~~).
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	SignSource *int32 `json:"SignSource,omitempty" xml:"SignSource,omitempty"`
	// The type of the signature. Valid values:
	//
	// - **0**: Verification code.
	//
	// - **1**: General (default).
	//
	// Use the default value: **General**.
	//
	// example:
	//
	// 1
	SignType *int32 `json:"SignType,omitempty" xml:"SignType,omitempty"`
	// The purpose of the signature. Valid values:
	//
	// - false: Self-use (default). The signature is the enterprise, website, or product name verified under the current account.
	//
	// - true: Third-party use. The signature is an enterprise, website, or product name not verified under the current account.
	//
	// 	Notice: When the signature is for self-use, select a self-use qualification ID. When the signature is for third-party use, select a third-party qualification ID.
	//
	// example:
	//
	// false
	ThirdParty *bool `json:"ThirdParty,omitempty" xml:"ThirdParty,omitempty"`
	// The ID of the trademark entity.
	//
	// > - 1. When SignSource is 5, the trademark entity ID is required.
	//
	// > - 2. You can obtain the trademark entity ID by calling the [Create a trademark entity](~~CreateSmsTrademark~~) API operation.
	//
	// > - 3. According to the real-name registration and reporting regulatory requirements of operators, you must transmit the relevant field information. Otherwise, the probability of review failure or operator reporting failure will significantly increase.
	//
	// example:
	//
	// 1000009081***
	TrademarkId *int64 `json:"TrademarkId,omitempty" xml:"TrademarkId,omitempty"`
}

func (s CreateSmsSignShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSmsSignShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateSmsSignShrinkRequest) GetAppIcpRecordId() *int64 {
	return s.AppIcpRecordId
}

func (s *CreateSmsSignShrinkRequest) GetApplySceneContent() *string {
	return s.ApplySceneContent
}

func (s *CreateSmsSignShrinkRequest) GetAuthorizationLetterId() *int64 {
	return s.AuthorizationLetterId
}

func (s *CreateSmsSignShrinkRequest) GetMoreDataShrink() *string {
	return s.MoreDataShrink
}

func (s *CreateSmsSignShrinkRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *CreateSmsSignShrinkRequest) GetQualificationId() *int64 {
	return s.QualificationId
}

func (s *CreateSmsSignShrinkRequest) GetRemark() *string {
	return s.Remark
}

func (s *CreateSmsSignShrinkRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *CreateSmsSignShrinkRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *CreateSmsSignShrinkRequest) GetSignName() *string {
	return s.SignName
}

func (s *CreateSmsSignShrinkRequest) GetSignSource() *int32 {
	return s.SignSource
}

func (s *CreateSmsSignShrinkRequest) GetSignType() *int32 {
	return s.SignType
}

func (s *CreateSmsSignShrinkRequest) GetThirdParty() *bool {
	return s.ThirdParty
}

func (s *CreateSmsSignShrinkRequest) GetTrademarkId() *int64 {
	return s.TrademarkId
}

func (s *CreateSmsSignShrinkRequest) SetAppIcpRecordId(v int64) *CreateSmsSignShrinkRequest {
	s.AppIcpRecordId = &v
	return s
}

func (s *CreateSmsSignShrinkRequest) SetApplySceneContent(v string) *CreateSmsSignShrinkRequest {
	s.ApplySceneContent = &v
	return s
}

func (s *CreateSmsSignShrinkRequest) SetAuthorizationLetterId(v int64) *CreateSmsSignShrinkRequest {
	s.AuthorizationLetterId = &v
	return s
}

func (s *CreateSmsSignShrinkRequest) SetMoreDataShrink(v string) *CreateSmsSignShrinkRequest {
	s.MoreDataShrink = &v
	return s
}

func (s *CreateSmsSignShrinkRequest) SetOwnerId(v int64) *CreateSmsSignShrinkRequest {
	s.OwnerId = &v
	return s
}

func (s *CreateSmsSignShrinkRequest) SetQualificationId(v int64) *CreateSmsSignShrinkRequest {
	s.QualificationId = &v
	return s
}

func (s *CreateSmsSignShrinkRequest) SetRemark(v string) *CreateSmsSignShrinkRequest {
	s.Remark = &v
	return s
}

func (s *CreateSmsSignShrinkRequest) SetResourceOwnerAccount(v string) *CreateSmsSignShrinkRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *CreateSmsSignShrinkRequest) SetResourceOwnerId(v int64) *CreateSmsSignShrinkRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *CreateSmsSignShrinkRequest) SetSignName(v string) *CreateSmsSignShrinkRequest {
	s.SignName = &v
	return s
}

func (s *CreateSmsSignShrinkRequest) SetSignSource(v int32) *CreateSmsSignShrinkRequest {
	s.SignSource = &v
	return s
}

func (s *CreateSmsSignShrinkRequest) SetSignType(v int32) *CreateSmsSignShrinkRequest {
	s.SignType = &v
	return s
}

func (s *CreateSmsSignShrinkRequest) SetThirdParty(v bool) *CreateSmsSignShrinkRequest {
	s.ThirdParty = &v
	return s
}

func (s *CreateSmsSignShrinkRequest) SetTrademarkId(v int64) *CreateSmsSignShrinkRequest {
	s.TrademarkId = &v
	return s
}

func (s *CreateSmsSignShrinkRequest) Validate() error {
	return dara.Validate(s)
}
