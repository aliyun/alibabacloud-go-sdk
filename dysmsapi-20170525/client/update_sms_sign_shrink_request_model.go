// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSmsSignShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppIcpRecordId(v int64) *UpdateSmsSignShrinkRequest
	GetAppIcpRecordId() *int64
	SetApplySceneContent(v string) *UpdateSmsSignShrinkRequest
	GetApplySceneContent() *string
	SetAuthorizationLetterId(v int64) *UpdateSmsSignShrinkRequest
	GetAuthorizationLetterId() *int64
	SetMoreDataShrink(v string) *UpdateSmsSignShrinkRequest
	GetMoreDataShrink() *string
	SetOwnerId(v int64) *UpdateSmsSignShrinkRequest
	GetOwnerId() *int64
	SetQualificationId(v int64) *UpdateSmsSignShrinkRequest
	GetQualificationId() *int64
	SetRemark(v string) *UpdateSmsSignShrinkRequest
	GetRemark() *string
	SetResourceOwnerAccount(v string) *UpdateSmsSignShrinkRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *UpdateSmsSignShrinkRequest
	GetResourceOwnerId() *int64
	SetSignName(v string) *UpdateSmsSignShrinkRequest
	GetSignName() *string
	SetSignSource(v int32) *UpdateSmsSignShrinkRequest
	GetSignSource() *int32
	SetSignType(v int32) *UpdateSmsSignShrinkRequest
	GetSignType() *int32
	SetThirdParty(v bool) *UpdateSmsSignShrinkRequest
	GetThirdParty() *bool
	SetTrademarkId(v int64) *UpdateSmsSignShrinkRequest
	GetTrademarkId() *int64
}

type UpdateSmsSignShrinkRequest struct {
	// The ID of the app ICP filing entity.
	//
	// > - If SignSource is set to 2, you must pass the ICP filing entity ID.
	//
	// > - You can obtain the ICP filing entity ID by calling the [CreateSmsAppIcpRecord](~~CreateSmsAppIcpRecord~~) API operation.
	//
	// example:
	//
	// 100001***1234
	AppIcpRecordId *int64 `json:"AppIcpRecordId,omitempty" xml:"AppIcpRecordId,omitempty"`
	// The app store link. If the signature source is "Launched App", which means the SignSource parameter is set to 2, enter an app store link that starts with http:// or https:// and make sure that the app is launched.
	//
	// example:
	//
	// http://www.aliyun.com/
	ApplySceneContent *string `json:"ApplySceneContent,omitempty" xml:"ApplySceneContent,omitempty"`
	// The ID of the letter of authorization. If the signature is for third-party use, the ID of the letter of authorization cannot be empty. Otherwise, the signature review fails. The unified social credit code in the letter of authorization must be consistent with the unified social credit code field in the qualification information bound to the signature. Otherwise, the signature creation fails.
	//
	// example:
	//
	// 1000********1234
	AuthorizationLetterId *int64 `json:"AuthorizationLetterId,omitempty" xml:"AuthorizationLetterId,omitempty"`
	// The additional materials. Upload supplementary business proof documents or business screenshots to help reviewers understand your business details. For more information, see [Signature application materials](~~108076#section-xup-k46-yi4~~) and upload the relevant materials.
	MoreDataShrink *string `json:"MoreData,omitempty" xml:"MoreData,omitempty"`
	OwnerId        *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The ID of the approved qualification.
	//
	// > - Before applying for an SMS signature, [apply for a qualification](https://www.alibabacloud.com/help/en/sms/user-guide/new-qualification).
	//
	// > - You can view the qualification ID on the [Qualification Management](https://dysms.console.aliyun.com/domestic/text/qualification) page.
	//
	// This parameter is required.
	//
	// example:
	//
	// 8563**
	QualificationId *int64 `json:"QualificationId,omitempty" xml:"QualificationId,omitempty"`
	// The scenario description of the SMS signature. This is one of the reference information for signature review. The length cannot exceed 200 characters.
	//
	// >  - You can provide the usage scenarios of launched services and provide website links or app store download links for the actual services.
	//
	// >  - You can provide a complete SMS example to reflect your business scenarios.
	//
	// >  - You can provide the parameter passing content of variables to describe the business usage scenarios and the reasons for selecting the variable attributes in detail.
	//
	// >  - If the signature involves government or enterprise institutions, add a remark with the landline phone number of the institution.
	//
	// A complete application description improves the review efficiency of signatures and templates. If the description is not filled out according to the specifications or is left blank, the signature review may be affected.
	//
	// example:
	//
	// Apply for a verification code for the logon scenario
	Remark               *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The SMS signature that has not passed the review. You can view the SMS signatures that failed the review on the [Domestic Message > Signature Management](https://dysms.console.aliyun.com/domestic/text/sign) tab in the console. You can also call the [QuerySmsSignList](~~QuerySmsSignList~~) API operation to view the SMS signatures that failed the review.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alibaba Cloud Verification Code
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
	// The signature source. Valid values:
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
	// 2
	SignSource *int32 `json:"SignSource,omitempty" xml:"SignSource,omitempty"`
	// The signature type. Valid values:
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
	// The signature usage. Valid values:
	//
	// - false: Self-use (default). The signature is the enterprise, website, or product name that has passed the real-name verification of the current account.
	//
	// - true: Third-party use. The signature is an enterprise, website, or product name that has not passed the real-name verification of the current account.
	//
	// 	Notice: If the signature is for self-use, select a self-use qualification ID. If the signature is for third-party use, select a third-party use qualification ID.</notice>
	//
	// example:
	//
	// false
	ThirdParty *bool `json:"ThirdParty,omitempty" xml:"ThirdParty,omitempty"`
	// The ID of the trademark entity.
	//
	// > - If SignSource is set to 5, you must pass the trademark entity ID.
	//
	// > - You can obtain the trademark entity ID by calling the [CreateSmsTrademark](~~CreateSmsTrademark~~) API operation.
	//
	// example:
	//
	// 1000009081***
	TrademarkId *int64 `json:"TrademarkId,omitempty" xml:"TrademarkId,omitempty"`
}

func (s UpdateSmsSignShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSmsSignShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateSmsSignShrinkRequest) GetAppIcpRecordId() *int64 {
	return s.AppIcpRecordId
}

func (s *UpdateSmsSignShrinkRequest) GetApplySceneContent() *string {
	return s.ApplySceneContent
}

func (s *UpdateSmsSignShrinkRequest) GetAuthorizationLetterId() *int64 {
	return s.AuthorizationLetterId
}

func (s *UpdateSmsSignShrinkRequest) GetMoreDataShrink() *string {
	return s.MoreDataShrink
}

func (s *UpdateSmsSignShrinkRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *UpdateSmsSignShrinkRequest) GetQualificationId() *int64 {
	return s.QualificationId
}

func (s *UpdateSmsSignShrinkRequest) GetRemark() *string {
	return s.Remark
}

func (s *UpdateSmsSignShrinkRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *UpdateSmsSignShrinkRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *UpdateSmsSignShrinkRequest) GetSignName() *string {
	return s.SignName
}

func (s *UpdateSmsSignShrinkRequest) GetSignSource() *int32 {
	return s.SignSource
}

func (s *UpdateSmsSignShrinkRequest) GetSignType() *int32 {
	return s.SignType
}

func (s *UpdateSmsSignShrinkRequest) GetThirdParty() *bool {
	return s.ThirdParty
}

func (s *UpdateSmsSignShrinkRequest) GetTrademarkId() *int64 {
	return s.TrademarkId
}

func (s *UpdateSmsSignShrinkRequest) SetAppIcpRecordId(v int64) *UpdateSmsSignShrinkRequest {
	s.AppIcpRecordId = &v
	return s
}

func (s *UpdateSmsSignShrinkRequest) SetApplySceneContent(v string) *UpdateSmsSignShrinkRequest {
	s.ApplySceneContent = &v
	return s
}

func (s *UpdateSmsSignShrinkRequest) SetAuthorizationLetterId(v int64) *UpdateSmsSignShrinkRequest {
	s.AuthorizationLetterId = &v
	return s
}

func (s *UpdateSmsSignShrinkRequest) SetMoreDataShrink(v string) *UpdateSmsSignShrinkRequest {
	s.MoreDataShrink = &v
	return s
}

func (s *UpdateSmsSignShrinkRequest) SetOwnerId(v int64) *UpdateSmsSignShrinkRequest {
	s.OwnerId = &v
	return s
}

func (s *UpdateSmsSignShrinkRequest) SetQualificationId(v int64) *UpdateSmsSignShrinkRequest {
	s.QualificationId = &v
	return s
}

func (s *UpdateSmsSignShrinkRequest) SetRemark(v string) *UpdateSmsSignShrinkRequest {
	s.Remark = &v
	return s
}

func (s *UpdateSmsSignShrinkRequest) SetResourceOwnerAccount(v string) *UpdateSmsSignShrinkRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *UpdateSmsSignShrinkRequest) SetResourceOwnerId(v int64) *UpdateSmsSignShrinkRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *UpdateSmsSignShrinkRequest) SetSignName(v string) *UpdateSmsSignShrinkRequest {
	s.SignName = &v
	return s
}

func (s *UpdateSmsSignShrinkRequest) SetSignSource(v int32) *UpdateSmsSignShrinkRequest {
	s.SignSource = &v
	return s
}

func (s *UpdateSmsSignShrinkRequest) SetSignType(v int32) *UpdateSmsSignShrinkRequest {
	s.SignType = &v
	return s
}

func (s *UpdateSmsSignShrinkRequest) SetThirdParty(v bool) *UpdateSmsSignShrinkRequest {
	s.ThirdParty = &v
	return s
}

func (s *UpdateSmsSignShrinkRequest) SetTrademarkId(v int64) *UpdateSmsSignShrinkRequest {
	s.TrademarkId = &v
	return s
}

func (s *UpdateSmsSignShrinkRequest) Validate() error {
	return dara.Validate(s)
}
