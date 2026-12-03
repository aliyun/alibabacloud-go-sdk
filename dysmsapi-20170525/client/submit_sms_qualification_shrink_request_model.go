// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitSmsQualificationShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAdminIDCardExpDate(v string) *SubmitSmsQualificationShrinkRequest
	GetAdminIDCardExpDate() *string
	SetAdminIDCardFrontFace(v string) *SubmitSmsQualificationShrinkRequest
	GetAdminIDCardFrontFace() *string
	SetAdminIDCardNo(v string) *SubmitSmsQualificationShrinkRequest
	GetAdminIDCardNo() *string
	SetAdminIDCardPic(v string) *SubmitSmsQualificationShrinkRequest
	GetAdminIDCardPic() *string
	SetAdminIDCardType(v string) *SubmitSmsQualificationShrinkRequest
	GetAdminIDCardType() *string
	SetAdminName(v string) *SubmitSmsQualificationShrinkRequest
	GetAdminName() *string
	SetAdminPhoneNo(v string) *SubmitSmsQualificationShrinkRequest
	GetAdminPhoneNo() *string
	SetBusinessLicensePicsShrink(v string) *SubmitSmsQualificationShrinkRequest
	GetBusinessLicensePicsShrink() *string
	SetBussinessLicenseExpDate(v string) *SubmitSmsQualificationShrinkRequest
	GetBussinessLicenseExpDate() *string
	SetCertifyCode(v string) *SubmitSmsQualificationShrinkRequest
	GetCertifyCode() *string
	SetCompanyName(v string) *SubmitSmsQualificationShrinkRequest
	GetCompanyName() *string
	SetCompanyType(v string) *SubmitSmsQualificationShrinkRequest
	GetCompanyType() *string
	SetLegalPersonIDCardNo(v string) *SubmitSmsQualificationShrinkRequest
	GetLegalPersonIDCardNo() *string
	SetLegalPersonIDCardType(v string) *SubmitSmsQualificationShrinkRequest
	GetLegalPersonIDCardType() *string
	SetLegalPersonIdCardBackSide(v string) *SubmitSmsQualificationShrinkRequest
	GetLegalPersonIdCardBackSide() *string
	SetLegalPersonIdCardEffTime(v string) *SubmitSmsQualificationShrinkRequest
	GetLegalPersonIdCardEffTime() *string
	SetLegalPersonIdCardFrontSide(v string) *SubmitSmsQualificationShrinkRequest
	GetLegalPersonIdCardFrontSide() *string
	SetLegalPersonName(v string) *SubmitSmsQualificationShrinkRequest
	GetLegalPersonName() *string
	SetOrganizationCode(v string) *SubmitSmsQualificationShrinkRequest
	GetOrganizationCode() *string
	SetOtherFilesShrink(v string) *SubmitSmsQualificationShrinkRequest
	GetOtherFilesShrink() *string
	SetOwnerId(v int64) *SubmitSmsQualificationShrinkRequest
	GetOwnerId() *int64
	SetQualificationName(v string) *SubmitSmsQualificationShrinkRequest
	GetQualificationName() *string
	SetRemark(v string) *SubmitSmsQualificationShrinkRequest
	GetRemark() *string
	SetResourceOwnerAccount(v string) *SubmitSmsQualificationShrinkRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *SubmitSmsQualificationShrinkRequest
	GetResourceOwnerId() *int64
	SetUseBySelf(v bool) *SubmitSmsQualificationShrinkRequest
	GetUseBySelf() *bool
	SetWhetherShare(v bool) *SubmitSmsQualificationShrinkRequest
	GetWhetherShare() *bool
}

type SubmitSmsQualificationShrinkRequest struct {
	// The validity period of the administrator\"s ID card. Format: YYYY-MM-DD~YYYY-MM-DD.
	//
	// > If the ID card has a long-term validity period, you can enter 2099-12-31 as the end date.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2023-01-01~2033-01-01
	AdminIDCardExpDate *string `json:"AdminIDCardExpDate,omitempty" xml:"AdminIDCardExpDate,omitempty"`
	// The front-side photo of the administrator\"s ID card (the side with the national emblem). Only JPG, PNG, GIF, and JPEG formats are supported. The image size cannot exceed 5 MB. Enter the file path parameter of the file uploaded to OSS. The name of the file to be uploaded cannot contain Chinese characters or special characters. For more information about the upload operation, see [Upload objects](https://help.aliyun.com/document_detail/2833114.html).
	//
	// 	Notice:
	//
	// The color original of the certificate does not need to be stamped. If you upload a photocopy or a black-and-white photo, you must affix the official red seal of the enterprise on the photocopy and upload the photo.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456/111.png
	AdminIDCardFrontFace *string `json:"AdminIDCardFrontFace,omitempty" xml:"AdminIDCardFrontFace,omitempty"`
	// The ID card number of the administrator.
	//
	// This parameter is required.
	//
	// example:
	//
	// 511391********5123
	AdminIDCardNo *string `json:"AdminIDCardNo,omitempty" xml:"AdminIDCardNo,omitempty"`
	// The back-side photo of the administrator\"s ID card (the side with the portrait). Only JPG, PNG, GIF, and JPEG formats are supported. The image size cannot exceed 5 MB. Enter the file path parameter of the file uploaded to OSS. The name of the file to be uploaded cannot contain Chinese characters or special characters. For more information about the upload operation, see [Upload objects](https://help.aliyun.com/document_detail/2833114.html).
	//
	// 	Notice:
	//
	// The color original of the certificate does not need to be stamped. If you upload a photocopy or a black-and-white photo, you must affix the official red seal of the enterprise on the photocopy and upload the photo.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456/111.png
	AdminIDCardPic *string `json:"AdminIDCardPic,omitempty" xml:"AdminIDCardPic,omitempty"`
	// The type of the administrator\"s ID card. Valid values:
	//
	// - identityCard: Resident identity card.
	//
	// - passport: Passport.
	//
	// - homeReturnPermit: Mainland Travel Permit for Hong Kong and Macao Residents.
	//
	// - TaiwanCompatriotPermit: Mainland Travel Permit for Taiwan Residents.
	//
	// - residencePermit: Residence Permit for Hong Kong, Macao, and Taiwan Residents.
	//
	// - other: Other.
	//
	// This parameter is required.
	//
	// example:
	//
	// identityCard
	AdminIDCardType *string `json:"AdminIDCardType,omitempty" xml:"AdminIDCardType,omitempty"`
	// The name of the administrator. The length cannot exceed 50 characters. **Under the current [real-name registration requirements for SMS signatures](https://help.aliyun.com/document_detail/2873145.html), if the same administrator applies for qualifications for multiple different enterprises, the registration will fail. Ensure one administrator per enterprise to improve the registration success rate.**
	//
	// > The administrator (also known as the handler) refers to the person who logs on to the Alibaba Cloud account and manages the SMS business. Generally, this is the operations personnel who manages the qualifications, signatures, and templates under this Alibaba Cloud account and sends SMS messages, and whose mobile phone number can receive verification codes. The administrator is not necessarily the administrator of this Alibaba Cloud account, and the administrator can be the same person as the legal person of the enterprise.
	//
	// This parameter is required.
	//
	// example:
	//
	// Li Hua
	AdminName *string `json:"AdminName,omitempty" xml:"AdminName,omitempty"`
	// The mobile phone number of the administrator. Format: +, +86, 0086, 86, or a mobile phone number without any prefix, such as 1390000****.
	//
	// This parameter is required.
	//
	// example:
	//
	// 137****1234
	AdminPhoneNo *string `json:"AdminPhoneNo,omitempty" xml:"AdminPhoneNo,omitempty"`
	// The enterprise business license information. This parameter is required when `UseBySelf` is set to `false` (third-party use).
	//
	// > - According to the real-name registration and regulatory requirements of carriers, provide the relevant field information. Otherwise, the probability of review failure or carrier registration failure significantly increases.
	BusinessLicensePicsShrink *string `json:"BusinessLicensePics,omitempty" xml:"BusinessLicensePics,omitempty"`
	// The validity period of the business license. Format: YYYY-MM-DD~YYYY-MM-DD.
	//
	// > If the certificate has a long-term validity period, you can enter 2099-12-31 as the end date.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2023-01-01~2033-01-01
	BussinessLicenseExpDate *string `json:"BussinessLicenseExpDate,omitempty" xml:"BussinessLicenseExpDate,omitempty"`
	// The mobile phone verification code. Call the [RequiredPhoneCode](~~RequiredPhoneCode~~) operation and pass in the **administrator\"s mobile phone number**, and then enter the received SMS verification code here.
	//
	// > You can use [ValidPhoneCode](~~ValidPhoneCode~~) to verify whether the SMS verification code is correct before passing it in.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1234
	CertifyCode *string `json:"CertifyCode,omitempty" xml:"CertifyCode,omitempty"`
	// The enterprise name. Supported symbols include the middle dot `·`, Chinese brackets `【】` and `（）`, English parentheses `()`, and spaces. Other symbols or pure digits are not allowed. The length cannot exceed 150 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alibaba Cloud Communications Co., Ltd
	CompanyName *string `json:"CompanyName,omitempty" xml:"CompanyName,omitempty"`
	// The type of the enterprise. Valid values:
	//
	// - COMPANY: Enterprise.
	//
	// - NON_PROFIT_ORGANIZATION: Government agency or public institution.
	//
	// This parameter is required.
	//
	// example:
	//
	// COMPANY
	CompanyType *string `json:"CompanyType,omitempty" xml:"CompanyType,omitempty"`
	// The ID card number of the legal representative.
	//
	// This parameter is required.
	//
	// example:
	//
	// 511391********5123
	LegalPersonIDCardNo *string `json:"LegalPersonIDCardNo,omitempty" xml:"LegalPersonIDCardNo,omitempty"`
	// The type of the legal representative\"s ID card. Valid values:
	//
	// - identityCard: Resident identity card.
	//
	// - passport: Passport.
	//
	// - homeReturnPermit: Mainland Travel Permit for Hong Kong and Macao Residents.
	//
	// - TaiwanCompatriotPermit: Mainland Travel Permit for Taiwan Residents.
	//
	// - residencePermit: Residence Permit for Hong Kong, Macao, and Taiwan Residents.
	//
	// - other: Other.
	//
	// This parameter is required.
	//
	// example:
	//
	// identityCard
	LegalPersonIDCardType *string `json:"LegalPersonIDCardType,omitempty" xml:"LegalPersonIDCardType,omitempty"`
	// The back-side photo of the legal representative\"s ID card (the side with the portrait). Only JPG, PNG, GIF, and JPEG formats are supported. The image size cannot exceed 5 MB. Enter the file path parameter of the file uploaded to OSS. The name of the file to be uploaded cannot contain Chinese characters or special characters. For more information about the upload operation, see [Upload objects](https://help.aliyun.com/document_detail/2833114.html).
	//
	// > The system verifies the information based on the legal person\"s name and ID card number you entered. If the verification fails, you must upload the photo of the legal representative\"s ID card.
	//
	// example:
	//
	// 123456/111.png
	LegalPersonIdCardBackSide *string `json:"LegalPersonIdCardBackSide,omitempty" xml:"LegalPersonIdCardBackSide,omitempty"`
	// The validity period of the legal representative\"s ID card. Format: YYYY-MM-DD~YYYY-MM-DD.
	//
	// > If the ID card has a long-term validity period, you can enter 2099-12-31 as the end date.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2023-01-01~2033-01-01
	LegalPersonIdCardEffTime *string `json:"LegalPersonIdCardEffTime,omitempty" xml:"LegalPersonIdCardEffTime,omitempty"`
	// The front-side photo of the legal representative\"s ID card (the side with the national emblem). Only JPG, PNG, GIF, and JPEG formats are supported. The image size cannot exceed 5 MB. Enter the file path parameter of the file uploaded to OSS. The name of the file to be uploaded cannot contain Chinese characters or special characters. For more information about the upload operation, see [Upload objects](https://help.aliyun.com/document_detail/2833114.html).
	//
	//
	// > The system verifies the information based on the legal person\"s name and ID card number you entered. If the verification fails, you must upload the photo of the legal representative\"s ID card.
	//
	// example:
	//
	// 123456/111.png
	LegalPersonIdCardFrontSide *string `json:"LegalPersonIdCardFrontSide,omitempty" xml:"LegalPersonIdCardFrontSide,omitempty"`
	// The name of the legal representative. The length cannot exceed 50 characters.
	//
	// > - If the organization certificate does not contain information about the legal representative but contains information about the person in charge or chief representative, prepare the ID card photo of the corresponding person in charge or chief representative on the certificate.
	//
	// > - If the organization certificate does not contain information about the legal representative or any person in charge, prepare the name and ID card photo of the main person in charge of the business.
	//
	// This parameter is required.
	//
	// example:
	//
	// Li Hua
	LegalPersonName *string `json:"LegalPersonName,omitempty" xml:"LegalPersonName,omitempty"`
	// The unified social credit code. The length cannot exceed 150 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// 910X********0012
	OrganizationCode *string `json:"OrganizationCode,omitempty" xml:"OrganizationCode,omitempty"`
	// Additional materials. If you have other certificates, remark materials, or photos, you can upload them here.
	OtherFilesShrink *string `json:"OtherFiles,omitempty" xml:"OtherFiles,omitempty"`
	OwnerId          *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The name of the qualification. It is used to manage and distinguish multiple qualifications you apply for and does not appear in SMS content. The name cannot be the same as an existing qualification name. It supports only Chinese characters, English letters, or a combination of letters and digits. Symbols and pure digits are not supported. The length cannot exceed 100 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alibaba Cloud Communications Co., Ltd. qualification Li Hua
	QualificationName *string `json:"QualificationName,omitempty" xml:"QualificationName,omitempty"`
	// The remarks. If you have other information to explain or need to leave notes for the qualification verification personnel, you can add a description here.
	//
	// example:
	//
	// None
	Remark               *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The purpose of the qualification application. Valid values:
	//
	// - **true**: **Self-use**. The entity to which the signature belongs is the same as the entity that has completed the real-name verification for this account.
	//
	// - **false**: **Third-party use**. The entity to which the signature belongs is different from the entity that has completed the real-name verification for this account.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	UseBySelf *bool `json:"UseBySelf,omitempty" xml:"UseBySelf,omitempty"`
	// Qualification authorization. Specifies whether you agree to share qualifications with other Cloud Communications products (such as domestic voice and domestic number privacy protection). Qualifications can be shared and reused only when you apply for a **self-use qualification*	- and the qualification information **is consistent with the enterprise information verified for the current Alibaba Cloud account**. It is invalid in other cases. Valid values:
	//
	// - true: Agree. Your qualification information can be invoked during the qualification verification phase of other Cloud Communications products, exempting you from repeated verification.
	//
	// - false: Disagree.
	//
	// This parameter is required.
	//
	// example:
	//
	// false
	WhetherShare *bool `json:"WhetherShare,omitempty" xml:"WhetherShare,omitempty"`
}

func (s SubmitSmsQualificationShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitSmsQualificationShrinkRequest) GoString() string {
	return s.String()
}

func (s *SubmitSmsQualificationShrinkRequest) GetAdminIDCardExpDate() *string {
	return s.AdminIDCardExpDate
}

func (s *SubmitSmsQualificationShrinkRequest) GetAdminIDCardFrontFace() *string {
	return s.AdminIDCardFrontFace
}

func (s *SubmitSmsQualificationShrinkRequest) GetAdminIDCardNo() *string {
	return s.AdminIDCardNo
}

func (s *SubmitSmsQualificationShrinkRequest) GetAdminIDCardPic() *string {
	return s.AdminIDCardPic
}

func (s *SubmitSmsQualificationShrinkRequest) GetAdminIDCardType() *string {
	return s.AdminIDCardType
}

func (s *SubmitSmsQualificationShrinkRequest) GetAdminName() *string {
	return s.AdminName
}

func (s *SubmitSmsQualificationShrinkRequest) GetAdminPhoneNo() *string {
	return s.AdminPhoneNo
}

func (s *SubmitSmsQualificationShrinkRequest) GetBusinessLicensePicsShrink() *string {
	return s.BusinessLicensePicsShrink
}

func (s *SubmitSmsQualificationShrinkRequest) GetBussinessLicenseExpDate() *string {
	return s.BussinessLicenseExpDate
}

func (s *SubmitSmsQualificationShrinkRequest) GetCertifyCode() *string {
	return s.CertifyCode
}

func (s *SubmitSmsQualificationShrinkRequest) GetCompanyName() *string {
	return s.CompanyName
}

func (s *SubmitSmsQualificationShrinkRequest) GetCompanyType() *string {
	return s.CompanyType
}

func (s *SubmitSmsQualificationShrinkRequest) GetLegalPersonIDCardNo() *string {
	return s.LegalPersonIDCardNo
}

func (s *SubmitSmsQualificationShrinkRequest) GetLegalPersonIDCardType() *string {
	return s.LegalPersonIDCardType
}

func (s *SubmitSmsQualificationShrinkRequest) GetLegalPersonIdCardBackSide() *string {
	return s.LegalPersonIdCardBackSide
}

func (s *SubmitSmsQualificationShrinkRequest) GetLegalPersonIdCardEffTime() *string {
	return s.LegalPersonIdCardEffTime
}

func (s *SubmitSmsQualificationShrinkRequest) GetLegalPersonIdCardFrontSide() *string {
	return s.LegalPersonIdCardFrontSide
}

func (s *SubmitSmsQualificationShrinkRequest) GetLegalPersonName() *string {
	return s.LegalPersonName
}

func (s *SubmitSmsQualificationShrinkRequest) GetOrganizationCode() *string {
	return s.OrganizationCode
}

func (s *SubmitSmsQualificationShrinkRequest) GetOtherFilesShrink() *string {
	return s.OtherFilesShrink
}

func (s *SubmitSmsQualificationShrinkRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *SubmitSmsQualificationShrinkRequest) GetQualificationName() *string {
	return s.QualificationName
}

func (s *SubmitSmsQualificationShrinkRequest) GetRemark() *string {
	return s.Remark
}

func (s *SubmitSmsQualificationShrinkRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *SubmitSmsQualificationShrinkRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *SubmitSmsQualificationShrinkRequest) GetUseBySelf() *bool {
	return s.UseBySelf
}

func (s *SubmitSmsQualificationShrinkRequest) GetWhetherShare() *bool {
	return s.WhetherShare
}

func (s *SubmitSmsQualificationShrinkRequest) SetAdminIDCardExpDate(v string) *SubmitSmsQualificationShrinkRequest {
	s.AdminIDCardExpDate = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetAdminIDCardFrontFace(v string) *SubmitSmsQualificationShrinkRequest {
	s.AdminIDCardFrontFace = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetAdminIDCardNo(v string) *SubmitSmsQualificationShrinkRequest {
	s.AdminIDCardNo = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetAdminIDCardPic(v string) *SubmitSmsQualificationShrinkRequest {
	s.AdminIDCardPic = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetAdminIDCardType(v string) *SubmitSmsQualificationShrinkRequest {
	s.AdminIDCardType = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetAdminName(v string) *SubmitSmsQualificationShrinkRequest {
	s.AdminName = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetAdminPhoneNo(v string) *SubmitSmsQualificationShrinkRequest {
	s.AdminPhoneNo = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetBusinessLicensePicsShrink(v string) *SubmitSmsQualificationShrinkRequest {
	s.BusinessLicensePicsShrink = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetBussinessLicenseExpDate(v string) *SubmitSmsQualificationShrinkRequest {
	s.BussinessLicenseExpDate = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetCertifyCode(v string) *SubmitSmsQualificationShrinkRequest {
	s.CertifyCode = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetCompanyName(v string) *SubmitSmsQualificationShrinkRequest {
	s.CompanyName = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetCompanyType(v string) *SubmitSmsQualificationShrinkRequest {
	s.CompanyType = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetLegalPersonIDCardNo(v string) *SubmitSmsQualificationShrinkRequest {
	s.LegalPersonIDCardNo = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetLegalPersonIDCardType(v string) *SubmitSmsQualificationShrinkRequest {
	s.LegalPersonIDCardType = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetLegalPersonIdCardBackSide(v string) *SubmitSmsQualificationShrinkRequest {
	s.LegalPersonIdCardBackSide = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetLegalPersonIdCardEffTime(v string) *SubmitSmsQualificationShrinkRequest {
	s.LegalPersonIdCardEffTime = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetLegalPersonIdCardFrontSide(v string) *SubmitSmsQualificationShrinkRequest {
	s.LegalPersonIdCardFrontSide = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetLegalPersonName(v string) *SubmitSmsQualificationShrinkRequest {
	s.LegalPersonName = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetOrganizationCode(v string) *SubmitSmsQualificationShrinkRequest {
	s.OrganizationCode = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetOtherFilesShrink(v string) *SubmitSmsQualificationShrinkRequest {
	s.OtherFilesShrink = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetOwnerId(v int64) *SubmitSmsQualificationShrinkRequest {
	s.OwnerId = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetQualificationName(v string) *SubmitSmsQualificationShrinkRequest {
	s.QualificationName = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetRemark(v string) *SubmitSmsQualificationShrinkRequest {
	s.Remark = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetResourceOwnerAccount(v string) *SubmitSmsQualificationShrinkRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetResourceOwnerId(v int64) *SubmitSmsQualificationShrinkRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetUseBySelf(v bool) *SubmitSmsQualificationShrinkRequest {
	s.UseBySelf = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) SetWhetherShare(v bool) *SubmitSmsQualificationShrinkRequest {
	s.WhetherShare = &v
	return s
}

func (s *SubmitSmsQualificationShrinkRequest) Validate() error {
	return dara.Validate(s)
}
