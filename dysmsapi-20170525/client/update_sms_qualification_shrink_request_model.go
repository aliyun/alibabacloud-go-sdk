// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSmsQualificationShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAdminIDCardExpDate(v string) *UpdateSmsQualificationShrinkRequest
	GetAdminIDCardExpDate() *string
	SetAdminIDCardFrontFace(v string) *UpdateSmsQualificationShrinkRequest
	GetAdminIDCardFrontFace() *string
	SetAdminIDCardNo(v string) *UpdateSmsQualificationShrinkRequest
	GetAdminIDCardNo() *string
	SetAdminIDCardPic(v string) *UpdateSmsQualificationShrinkRequest
	GetAdminIDCardPic() *string
	SetAdminIDCardType(v string) *UpdateSmsQualificationShrinkRequest
	GetAdminIDCardType() *string
	SetAdminName(v string) *UpdateSmsQualificationShrinkRequest
	GetAdminName() *string
	SetAdminPhoneNo(v string) *UpdateSmsQualificationShrinkRequest
	GetAdminPhoneNo() *string
	SetBusinessLicensePicsShrink(v string) *UpdateSmsQualificationShrinkRequest
	GetBusinessLicensePicsShrink() *string
	SetBussinessLicenseExpDate(v string) *UpdateSmsQualificationShrinkRequest
	GetBussinessLicenseExpDate() *string
	SetCertifyCode(v string) *UpdateSmsQualificationShrinkRequest
	GetCertifyCode() *string
	SetCompanyName(v string) *UpdateSmsQualificationShrinkRequest
	GetCompanyName() *string
	SetLegalPersonIDCardNo(v string) *UpdateSmsQualificationShrinkRequest
	GetLegalPersonIDCardNo() *string
	SetLegalPersonIDCardType(v string) *UpdateSmsQualificationShrinkRequest
	GetLegalPersonIDCardType() *string
	SetLegalPersonIdCardBackSide(v string) *UpdateSmsQualificationShrinkRequest
	GetLegalPersonIdCardBackSide() *string
	SetLegalPersonIdCardEffTime(v string) *UpdateSmsQualificationShrinkRequest
	GetLegalPersonIdCardEffTime() *string
	SetLegalPersonIdCardFrontSide(v string) *UpdateSmsQualificationShrinkRequest
	GetLegalPersonIdCardFrontSide() *string
	SetLegalPersonName(v string) *UpdateSmsQualificationShrinkRequest
	GetLegalPersonName() *string
	SetOrderId(v int64) *UpdateSmsQualificationShrinkRequest
	GetOrderId() *int64
	SetOtherFilesShrink(v string) *UpdateSmsQualificationShrinkRequest
	GetOtherFilesShrink() *string
	SetOwnerId(v int64) *UpdateSmsQualificationShrinkRequest
	GetOwnerId() *int64
	SetQualificationGroupId(v int64) *UpdateSmsQualificationShrinkRequest
	GetQualificationGroupId() *int64
	SetResourceOwnerAccount(v string) *UpdateSmsQualificationShrinkRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *UpdateSmsQualificationShrinkRequest
	GetResourceOwnerId() *int64
}

type UpdateSmsQualificationShrinkRequest struct {
	// The validity period of the administrator\"s ID card. Format: YYYY-MM-DD~YYYY-MM-DD.
	//
	// > If the ID card has a long-term validity period, you can set the end date to 2099-12-31.
	//
	// example:
	//
	// 2023-01-01~2033-01-01
	AdminIDCardExpDate *string `json:"AdminIDCardExpDate,omitempty" xml:"AdminIDCardExpDate,omitempty"`
	// The front photo of the administrator\"s ID card (the side with the national emblem). Only JPG, PNG, GIF, and JPEG formats are supported. The image size cannot exceed 5 MB. Specify the file path of the image uploaded to OSS. The file name cannot contain Chinese characters or special characters. For more information about the upload operation, see [Upload objects to OSS](https://help.aliyun.com/document_detail/2833114.html).
	//
	// 	Notice:
	//
	// Color originals of the certificate do not require a seal. If you upload a photocopy or a black-and-white photo, you must affix the official red seal of the enterprise on the photocopy and upload a photo of it.
	//
	// example:
	//
	// 123456/111.png
	AdminIDCardFrontFace *string `json:"AdminIDCardFrontFace,omitempty" xml:"AdminIDCardFrontFace,omitempty"`
	// The ID card number of the administrator.
	//
	// example:
	//
	// 511391********5123
	AdminIDCardNo *string `json:"AdminIDCardNo,omitempty" xml:"AdminIDCardNo,omitempty"`
	// The back photo of the administrator\"s ID card (the side with the portrait). Only JPG, PNG, GIF, and JPEG formats are supported. The image size cannot exceed 5 MB. Specify the file path of the image uploaded to OSS. The file name cannot contain Chinese characters or special characters. For more information about the upload operation, see [Upload objects to OSS](https://help.aliyun.com/document_detail/2833114.html).
	//
	// 	Notice:
	//
	// Color originals of the certificate do not require a seal. If you upload a photocopy or a black-and-white photo, you must affix the official red seal of the enterprise on the photocopy and upload a photo of it.
	//
	// example:
	//
	// 123456/111.png
	AdminIDCardPic *string `json:"AdminIDCardPic,omitempty" xml:"AdminIDCardPic,omitempty"`
	// The ID card type of the administrator. Valid values:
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
	// example:
	//
	// identityCard
	AdminIDCardType *string `json:"AdminIDCardType,omitempty" xml:"AdminIDCardType,omitempty"`
	// The name of the administrator.
	//
	// > The administrator (also known as the handler) refers to the person who logs on to the Alibaba Cloud account and manages the SMS business. This is typically the operations personnel who manages the qualifications, signatures, and templates under the Alibaba Cloud account, sends SMS messages, and can receive verification codes on their mobile phone. The administrator is not necessarily the account administrator of the Alibaba Cloud account, and the administrator can be the same person as the legal representative of the enterprise.
	//
	// example:
	//
	// Li Hua
	AdminName *string `json:"AdminName,omitempty" xml:"AdminName,omitempty"`
	// The mobile phone number of the administrator. Format: a mobile phone number with the +, +86, 0086, or 86 prefix, or without any prefix, such as 1390000****.
	//
	// This parameter is required.
	//
	// example:
	//
	// 137********
	AdminPhoneNo *string `json:"AdminPhoneNo,omitempty" xml:"AdminPhoneNo,omitempty"`
	// The enterprise business certificate information. This parameter is required when the purpose of the qualification to be modified is for third-party use.
	BusinessLicensePicsShrink *string `json:"BusinessLicensePics,omitempty" xml:"BusinessLicensePics,omitempty"`
	// The validity period of the business certificate. Format: YYYY-MM-DD~YYYY-MM-DD.
	//
	// > If the certificate has a long-term validity period, you can set the end date to 2099-12-31.
	//
	// example:
	//
	// 2023-01-01~2033-01-01
	BussinessLicenseExpDate *string `json:"BussinessLicenseExpDate,omitempty" xml:"BussinessLicenseExpDate,omitempty"`
	// The mobile phone verification code. Call the [RequiredPhoneCode](~~RequiredPhoneCode~~) operation and pass in the **administrator mobile phone number**, and then enter the received SMS verification code here.
	//
	// > You can use [ValidPhoneCode](~~ValidPhoneCode~~) to verify whether the SMS verification code is correct before passing it in.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1234
	CertifyCode *string `json:"CertifyCode,omitempty" xml:"CertifyCode,omitempty"`
	// The enterprise name. Supported symbols include the middle dot (·), Chinese brackets (【】 and （）), English parentheses (()), and spaces. The name cannot contain other symbols or consist only of digits. The maximum length is 150 characters.
	//
	// example:
	//
	// Alibaba Cloud Communications Co., Ltd
	CompanyName *string `json:"CompanyName,omitempty" xml:"CompanyName,omitempty"`
	// The ID card number of the legal representative.
	//
	// example:
	//
	// 511391********5123
	LegalPersonIDCardNo *string `json:"LegalPersonIDCardNo,omitempty" xml:"LegalPersonIDCardNo,omitempty"`
	// The ID card type of the legal representative. Valid values:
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
	// example:
	//
	// identityCard
	LegalPersonIDCardType *string `json:"LegalPersonIDCardType,omitempty" xml:"LegalPersonIDCardType,omitempty"`
	// The back photo of the legal representative\"s ID card (the side with the portrait). Only JPG, PNG, GIF, and JPEG formats are supported. The image size cannot exceed 5 MB. Specify the file path of the image uploaded to OSS. The file name cannot contain Chinese characters or special characters. For more information about the upload operation, see [Upload objects to OSS](https://help.aliyun.com/document_detail/2833114.html).
	//
	// > The system verifies the information based on the legal representative\"s name and ID card number that you provide. If the verification fails, you must upload the photo of the legal representative\"s ID card.
	//
	// example:
	//
	// 123456/111.png
	LegalPersonIdCardBackSide *string `json:"LegalPersonIdCardBackSide,omitempty" xml:"LegalPersonIdCardBackSide,omitempty"`
	// The validity period of the legal representative\"s ID card. Format: YYYY-MM-DD~YYYY-MM-DD.
	//
	// > If the ID card has a long-term validity period, you can set the end date to 2099-12-31.
	//
	// example:
	//
	// 2023-01-01~2033-01-01
	LegalPersonIdCardEffTime *string `json:"LegalPersonIdCardEffTime,omitempty" xml:"LegalPersonIdCardEffTime,omitempty"`
	// The front photo of the legal representative\"s ID card (the side with the national emblem). Only JPG, PNG, GIF, and JPEG formats are supported. The image size cannot exceed 5 MB. Specify the file path of the image uploaded to OSS. The file name cannot contain Chinese characters or special characters. For more information about the upload operation, see [Upload objects to OSS](https://help.aliyun.com/document_detail/2833114.html).
	//
	// > The system verifies the information based on the legal representative\"s name and ID card number that you provide. If the verification fails, you must upload the photo of the legal representative\"s ID card.
	//
	// example:
	//
	// 123456/111.png
	LegalPersonIdCardFrontSide *string `json:"LegalPersonIdCardFrontSide,omitempty" xml:"LegalPersonIdCardFrontSide,omitempty"`
	// The name of the legal representative.
	//
	// > - If the organization certificate does not contain information about the legal representative but contains information about the person in charge or chief representative, prepare the ID card photo of the corresponding person in charge or chief representative on the certificate.
	//
	// > - If the organization certificate does not contain information about the legal representative or any person in charge, prepare the name and ID card photo of the primary person in charge of the business.
	//
	// example:
	//
	// Li Hua
	LegalPersonName *string `json:"LegalPersonName,omitempty" xml:"LegalPersonName,omitempty"`
	// The review order ID. You can obtain the qualifications and their corresponding review order IDs under the current account by [querying the qualification list](~~QuerySmsQualificationRecord~~).
	//
	// This parameter is required.
	//
	// example:
	//
	// 2001*****
	OrderId *int64 `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
	// The additional materials. If you have other supporting documents, remark materials, or photos, you can upload them here.
	OtherFilesShrink *string `json:"OtherFiles,omitempty" xml:"OtherFiles,omitempty"`
	OwnerId          *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The qualification ID, which is the ID returned when you [apply for an SMS qualification](~~SubmitSmsQualification~~). You can obtain the qualification IDs under the current account by [querying the qualification list](~~QuerySmsQualificationRecord~~).
	//
	// This parameter is required.
	//
	// example:
	//
	// 10000****
	QualificationGroupId *int64  `json:"QualificationGroupId,omitempty" xml:"QualificationGroupId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s UpdateSmsQualificationShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSmsQualificationShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateSmsQualificationShrinkRequest) GetAdminIDCardExpDate() *string {
	return s.AdminIDCardExpDate
}

func (s *UpdateSmsQualificationShrinkRequest) GetAdminIDCardFrontFace() *string {
	return s.AdminIDCardFrontFace
}

func (s *UpdateSmsQualificationShrinkRequest) GetAdminIDCardNo() *string {
	return s.AdminIDCardNo
}

func (s *UpdateSmsQualificationShrinkRequest) GetAdminIDCardPic() *string {
	return s.AdminIDCardPic
}

func (s *UpdateSmsQualificationShrinkRequest) GetAdminIDCardType() *string {
	return s.AdminIDCardType
}

func (s *UpdateSmsQualificationShrinkRequest) GetAdminName() *string {
	return s.AdminName
}

func (s *UpdateSmsQualificationShrinkRequest) GetAdminPhoneNo() *string {
	return s.AdminPhoneNo
}

func (s *UpdateSmsQualificationShrinkRequest) GetBusinessLicensePicsShrink() *string {
	return s.BusinessLicensePicsShrink
}

func (s *UpdateSmsQualificationShrinkRequest) GetBussinessLicenseExpDate() *string {
	return s.BussinessLicenseExpDate
}

func (s *UpdateSmsQualificationShrinkRequest) GetCertifyCode() *string {
	return s.CertifyCode
}

func (s *UpdateSmsQualificationShrinkRequest) GetCompanyName() *string {
	return s.CompanyName
}

func (s *UpdateSmsQualificationShrinkRequest) GetLegalPersonIDCardNo() *string {
	return s.LegalPersonIDCardNo
}

func (s *UpdateSmsQualificationShrinkRequest) GetLegalPersonIDCardType() *string {
	return s.LegalPersonIDCardType
}

func (s *UpdateSmsQualificationShrinkRequest) GetLegalPersonIdCardBackSide() *string {
	return s.LegalPersonIdCardBackSide
}

func (s *UpdateSmsQualificationShrinkRequest) GetLegalPersonIdCardEffTime() *string {
	return s.LegalPersonIdCardEffTime
}

func (s *UpdateSmsQualificationShrinkRequest) GetLegalPersonIdCardFrontSide() *string {
	return s.LegalPersonIdCardFrontSide
}

func (s *UpdateSmsQualificationShrinkRequest) GetLegalPersonName() *string {
	return s.LegalPersonName
}

func (s *UpdateSmsQualificationShrinkRequest) GetOrderId() *int64 {
	return s.OrderId
}

func (s *UpdateSmsQualificationShrinkRequest) GetOtherFilesShrink() *string {
	return s.OtherFilesShrink
}

func (s *UpdateSmsQualificationShrinkRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *UpdateSmsQualificationShrinkRequest) GetQualificationGroupId() *int64 {
	return s.QualificationGroupId
}

func (s *UpdateSmsQualificationShrinkRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *UpdateSmsQualificationShrinkRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *UpdateSmsQualificationShrinkRequest) SetAdminIDCardExpDate(v string) *UpdateSmsQualificationShrinkRequest {
	s.AdminIDCardExpDate = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetAdminIDCardFrontFace(v string) *UpdateSmsQualificationShrinkRequest {
	s.AdminIDCardFrontFace = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetAdminIDCardNo(v string) *UpdateSmsQualificationShrinkRequest {
	s.AdminIDCardNo = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetAdminIDCardPic(v string) *UpdateSmsQualificationShrinkRequest {
	s.AdminIDCardPic = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetAdminIDCardType(v string) *UpdateSmsQualificationShrinkRequest {
	s.AdminIDCardType = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetAdminName(v string) *UpdateSmsQualificationShrinkRequest {
	s.AdminName = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetAdminPhoneNo(v string) *UpdateSmsQualificationShrinkRequest {
	s.AdminPhoneNo = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetBusinessLicensePicsShrink(v string) *UpdateSmsQualificationShrinkRequest {
	s.BusinessLicensePicsShrink = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetBussinessLicenseExpDate(v string) *UpdateSmsQualificationShrinkRequest {
	s.BussinessLicenseExpDate = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetCertifyCode(v string) *UpdateSmsQualificationShrinkRequest {
	s.CertifyCode = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetCompanyName(v string) *UpdateSmsQualificationShrinkRequest {
	s.CompanyName = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetLegalPersonIDCardNo(v string) *UpdateSmsQualificationShrinkRequest {
	s.LegalPersonIDCardNo = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetLegalPersonIDCardType(v string) *UpdateSmsQualificationShrinkRequest {
	s.LegalPersonIDCardType = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetLegalPersonIdCardBackSide(v string) *UpdateSmsQualificationShrinkRequest {
	s.LegalPersonIdCardBackSide = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetLegalPersonIdCardEffTime(v string) *UpdateSmsQualificationShrinkRequest {
	s.LegalPersonIdCardEffTime = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetLegalPersonIdCardFrontSide(v string) *UpdateSmsQualificationShrinkRequest {
	s.LegalPersonIdCardFrontSide = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetLegalPersonName(v string) *UpdateSmsQualificationShrinkRequest {
	s.LegalPersonName = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetOrderId(v int64) *UpdateSmsQualificationShrinkRequest {
	s.OrderId = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetOtherFilesShrink(v string) *UpdateSmsQualificationShrinkRequest {
	s.OtherFilesShrink = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetOwnerId(v int64) *UpdateSmsQualificationShrinkRequest {
	s.OwnerId = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetQualificationGroupId(v int64) *UpdateSmsQualificationShrinkRequest {
	s.QualificationGroupId = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetResourceOwnerAccount(v string) *UpdateSmsQualificationShrinkRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) SetResourceOwnerId(v int64) *UpdateSmsQualificationShrinkRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *UpdateSmsQualificationShrinkRequest) Validate() error {
	return dara.Validate(s)
}
