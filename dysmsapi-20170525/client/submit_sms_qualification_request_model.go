// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitSmsQualificationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAdminIDCardExpDate(v string) *SubmitSmsQualificationRequest
	GetAdminIDCardExpDate() *string
	SetAdminIDCardFrontFace(v string) *SubmitSmsQualificationRequest
	GetAdminIDCardFrontFace() *string
	SetAdminIDCardNo(v string) *SubmitSmsQualificationRequest
	GetAdminIDCardNo() *string
	SetAdminIDCardPic(v string) *SubmitSmsQualificationRequest
	GetAdminIDCardPic() *string
	SetAdminIDCardType(v string) *SubmitSmsQualificationRequest
	GetAdminIDCardType() *string
	SetAdminName(v string) *SubmitSmsQualificationRequest
	GetAdminName() *string
	SetAdminPhoneNo(v string) *SubmitSmsQualificationRequest
	GetAdminPhoneNo() *string
	SetBusinessLicensePics(v []*SubmitSmsQualificationRequestBusinessLicensePics) *SubmitSmsQualificationRequest
	GetBusinessLicensePics() []*SubmitSmsQualificationRequestBusinessLicensePics
	SetBussinessLicenseExpDate(v string) *SubmitSmsQualificationRequest
	GetBussinessLicenseExpDate() *string
	SetCertifyCode(v string) *SubmitSmsQualificationRequest
	GetCertifyCode() *string
	SetCompanyName(v string) *SubmitSmsQualificationRequest
	GetCompanyName() *string
	SetCompanyType(v string) *SubmitSmsQualificationRequest
	GetCompanyType() *string
	SetLegalPersonIDCardNo(v string) *SubmitSmsQualificationRequest
	GetLegalPersonIDCardNo() *string
	SetLegalPersonIDCardType(v string) *SubmitSmsQualificationRequest
	GetLegalPersonIDCardType() *string
	SetLegalPersonIdCardBackSide(v string) *SubmitSmsQualificationRequest
	GetLegalPersonIdCardBackSide() *string
	SetLegalPersonIdCardEffTime(v string) *SubmitSmsQualificationRequest
	GetLegalPersonIdCardEffTime() *string
	SetLegalPersonIdCardFrontSide(v string) *SubmitSmsQualificationRequest
	GetLegalPersonIdCardFrontSide() *string
	SetLegalPersonName(v string) *SubmitSmsQualificationRequest
	GetLegalPersonName() *string
	SetOrganizationCode(v string) *SubmitSmsQualificationRequest
	GetOrganizationCode() *string
	SetOtherFiles(v []*SubmitSmsQualificationRequestOtherFiles) *SubmitSmsQualificationRequest
	GetOtherFiles() []*SubmitSmsQualificationRequestOtherFiles
	SetOwnerId(v int64) *SubmitSmsQualificationRequest
	GetOwnerId() *int64
	SetQualificationName(v string) *SubmitSmsQualificationRequest
	GetQualificationName() *string
	SetRemark(v string) *SubmitSmsQualificationRequest
	GetRemark() *string
	SetResourceOwnerAccount(v string) *SubmitSmsQualificationRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *SubmitSmsQualificationRequest
	GetResourceOwnerId() *int64
	SetUseBySelf(v bool) *SubmitSmsQualificationRequest
	GetUseBySelf() *bool
	SetWhetherShare(v bool) *SubmitSmsQualificationRequest
	GetWhetherShare() *bool
}

type SubmitSmsQualificationRequest struct {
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
	BusinessLicensePics []*SubmitSmsQualificationRequestBusinessLicensePics `json:"BusinessLicensePics,omitempty" xml:"BusinessLicensePics,omitempty" type:"Repeated"`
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
	OtherFiles []*SubmitSmsQualificationRequestOtherFiles `json:"OtherFiles,omitempty" xml:"OtherFiles,omitempty" type:"Repeated"`
	OwnerId    *int64                                     `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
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

func (s SubmitSmsQualificationRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitSmsQualificationRequest) GoString() string {
	return s.String()
}

func (s *SubmitSmsQualificationRequest) GetAdminIDCardExpDate() *string {
	return s.AdminIDCardExpDate
}

func (s *SubmitSmsQualificationRequest) GetAdminIDCardFrontFace() *string {
	return s.AdminIDCardFrontFace
}

func (s *SubmitSmsQualificationRequest) GetAdminIDCardNo() *string {
	return s.AdminIDCardNo
}

func (s *SubmitSmsQualificationRequest) GetAdminIDCardPic() *string {
	return s.AdminIDCardPic
}

func (s *SubmitSmsQualificationRequest) GetAdminIDCardType() *string {
	return s.AdminIDCardType
}

func (s *SubmitSmsQualificationRequest) GetAdminName() *string {
	return s.AdminName
}

func (s *SubmitSmsQualificationRequest) GetAdminPhoneNo() *string {
	return s.AdminPhoneNo
}

func (s *SubmitSmsQualificationRequest) GetBusinessLicensePics() []*SubmitSmsQualificationRequestBusinessLicensePics {
	return s.BusinessLicensePics
}

func (s *SubmitSmsQualificationRequest) GetBussinessLicenseExpDate() *string {
	return s.BussinessLicenseExpDate
}

func (s *SubmitSmsQualificationRequest) GetCertifyCode() *string {
	return s.CertifyCode
}

func (s *SubmitSmsQualificationRequest) GetCompanyName() *string {
	return s.CompanyName
}

func (s *SubmitSmsQualificationRequest) GetCompanyType() *string {
	return s.CompanyType
}

func (s *SubmitSmsQualificationRequest) GetLegalPersonIDCardNo() *string {
	return s.LegalPersonIDCardNo
}

func (s *SubmitSmsQualificationRequest) GetLegalPersonIDCardType() *string {
	return s.LegalPersonIDCardType
}

func (s *SubmitSmsQualificationRequest) GetLegalPersonIdCardBackSide() *string {
	return s.LegalPersonIdCardBackSide
}

func (s *SubmitSmsQualificationRequest) GetLegalPersonIdCardEffTime() *string {
	return s.LegalPersonIdCardEffTime
}

func (s *SubmitSmsQualificationRequest) GetLegalPersonIdCardFrontSide() *string {
	return s.LegalPersonIdCardFrontSide
}

func (s *SubmitSmsQualificationRequest) GetLegalPersonName() *string {
	return s.LegalPersonName
}

func (s *SubmitSmsQualificationRequest) GetOrganizationCode() *string {
	return s.OrganizationCode
}

func (s *SubmitSmsQualificationRequest) GetOtherFiles() []*SubmitSmsQualificationRequestOtherFiles {
	return s.OtherFiles
}

func (s *SubmitSmsQualificationRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *SubmitSmsQualificationRequest) GetQualificationName() *string {
	return s.QualificationName
}

func (s *SubmitSmsQualificationRequest) GetRemark() *string {
	return s.Remark
}

func (s *SubmitSmsQualificationRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *SubmitSmsQualificationRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *SubmitSmsQualificationRequest) GetUseBySelf() *bool {
	return s.UseBySelf
}

func (s *SubmitSmsQualificationRequest) GetWhetherShare() *bool {
	return s.WhetherShare
}

func (s *SubmitSmsQualificationRequest) SetAdminIDCardExpDate(v string) *SubmitSmsQualificationRequest {
	s.AdminIDCardExpDate = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetAdminIDCardFrontFace(v string) *SubmitSmsQualificationRequest {
	s.AdminIDCardFrontFace = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetAdminIDCardNo(v string) *SubmitSmsQualificationRequest {
	s.AdminIDCardNo = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetAdminIDCardPic(v string) *SubmitSmsQualificationRequest {
	s.AdminIDCardPic = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetAdminIDCardType(v string) *SubmitSmsQualificationRequest {
	s.AdminIDCardType = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetAdminName(v string) *SubmitSmsQualificationRequest {
	s.AdminName = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetAdminPhoneNo(v string) *SubmitSmsQualificationRequest {
	s.AdminPhoneNo = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetBusinessLicensePics(v []*SubmitSmsQualificationRequestBusinessLicensePics) *SubmitSmsQualificationRequest {
	s.BusinessLicensePics = v
	return s
}

func (s *SubmitSmsQualificationRequest) SetBussinessLicenseExpDate(v string) *SubmitSmsQualificationRequest {
	s.BussinessLicenseExpDate = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetCertifyCode(v string) *SubmitSmsQualificationRequest {
	s.CertifyCode = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetCompanyName(v string) *SubmitSmsQualificationRequest {
	s.CompanyName = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetCompanyType(v string) *SubmitSmsQualificationRequest {
	s.CompanyType = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetLegalPersonIDCardNo(v string) *SubmitSmsQualificationRequest {
	s.LegalPersonIDCardNo = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetLegalPersonIDCardType(v string) *SubmitSmsQualificationRequest {
	s.LegalPersonIDCardType = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetLegalPersonIdCardBackSide(v string) *SubmitSmsQualificationRequest {
	s.LegalPersonIdCardBackSide = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetLegalPersonIdCardEffTime(v string) *SubmitSmsQualificationRequest {
	s.LegalPersonIdCardEffTime = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetLegalPersonIdCardFrontSide(v string) *SubmitSmsQualificationRequest {
	s.LegalPersonIdCardFrontSide = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetLegalPersonName(v string) *SubmitSmsQualificationRequest {
	s.LegalPersonName = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetOrganizationCode(v string) *SubmitSmsQualificationRequest {
	s.OrganizationCode = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetOtherFiles(v []*SubmitSmsQualificationRequestOtherFiles) *SubmitSmsQualificationRequest {
	s.OtherFiles = v
	return s
}

func (s *SubmitSmsQualificationRequest) SetOwnerId(v int64) *SubmitSmsQualificationRequest {
	s.OwnerId = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetQualificationName(v string) *SubmitSmsQualificationRequest {
	s.QualificationName = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetRemark(v string) *SubmitSmsQualificationRequest {
	s.Remark = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetResourceOwnerAccount(v string) *SubmitSmsQualificationRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetResourceOwnerId(v int64) *SubmitSmsQualificationRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetUseBySelf(v bool) *SubmitSmsQualificationRequest {
	s.UseBySelf = &v
	return s
}

func (s *SubmitSmsQualificationRequest) SetWhetherShare(v bool) *SubmitSmsQualificationRequest {
	s.WhetherShare = &v
	return s
}

func (s *SubmitSmsQualificationRequest) Validate() error {
	if s.BusinessLicensePics != nil {
		for _, item := range s.BusinessLicensePics {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.OtherFiles != nil {
		for _, item := range s.OtherFiles {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SubmitSmsQualificationRequestBusinessLicensePics struct {
	// The business license image. Only JPG, PNG, GIF, and JPEG formats are supported. The image size cannot exceed 5 MB. Enter the file path parameter of the file uploaded to OSS. The name of the file to be uploaded cannot contain Chinese characters or special characters. For more information about the upload operation, see [Upload objects](https://help.aliyun.com/document_detail/2833114.html).
	//
	//
	// 	Notice:
	//
	// The color original of the certificate does not need to be stamped. If you upload a photocopy or a black-and-white photo, you must affix the official red seal of the enterprise on the photocopy and upload the photo.
	//
	// example:
	//
	// 123456/111.png
	LicensePic *string `json:"LicensePic,omitempty" xml:"LicensePic,omitempty"`
	// The type of the business license. Valid values:
	//
	// - socialCreditLicense: Unified social credit code certificate.
	//
	// - businessLicense: Enterprise business license.
	//
	// - signLegalLicense: Legal person certificate of a public institution.
	//
	// - otherLicense: Other.
	//
	// Select one type to upload. The certificate must contain the enterprise name, unified social credit code, and certificate validity period.
	//
	// example:
	//
	// businessLicense
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s SubmitSmsQualificationRequestBusinessLicensePics) String() string {
	return dara.Prettify(s)
}

func (s SubmitSmsQualificationRequestBusinessLicensePics) GoString() string {
	return s.String()
}

func (s *SubmitSmsQualificationRequestBusinessLicensePics) GetLicensePic() *string {
	return s.LicensePic
}

func (s *SubmitSmsQualificationRequestBusinessLicensePics) GetType() *string {
	return s.Type
}

func (s *SubmitSmsQualificationRequestBusinessLicensePics) SetLicensePic(v string) *SubmitSmsQualificationRequestBusinessLicensePics {
	s.LicensePic = &v
	return s
}

func (s *SubmitSmsQualificationRequestBusinessLicensePics) SetType(v string) *SubmitSmsQualificationRequestBusinessLicensePics {
	s.Type = &v
	return s
}

func (s *SubmitSmsQualificationRequestBusinessLicensePics) Validate() error {
	return dara.Validate(s)
}

type SubmitSmsQualificationRequestOtherFiles struct {
	// The additional material file. Only PNG, JPG, JPEG, DOC, DOCX, and PDF formats are supported. The file size cannot exceed 5 MB. Enter the file path parameter of the file uploaded to OSS. The name of the file to be uploaded cannot contain Chinese characters or special characters. For more information about the upload operation, see [Upload objects](https://help.aliyun.com/document_detail/2833114.html).
	//
	// example:
	//
	// 123456/111.png
	LicensePic *string `json:"LicensePic,omitempty" xml:"LicensePic,omitempty"`
}

func (s SubmitSmsQualificationRequestOtherFiles) String() string {
	return dara.Prettify(s)
}

func (s SubmitSmsQualificationRequestOtherFiles) GoString() string {
	return s.String()
}

func (s *SubmitSmsQualificationRequestOtherFiles) GetLicensePic() *string {
	return s.LicensePic
}

func (s *SubmitSmsQualificationRequestOtherFiles) SetLicensePic(v string) *SubmitSmsQualificationRequestOtherFiles {
	s.LicensePic = &v
	return s
}

func (s *SubmitSmsQualificationRequestOtherFiles) Validate() error {
	return dara.Validate(s)
}
