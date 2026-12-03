// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSmsQualificationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAdminIDCardExpDate(v string) *UpdateSmsQualificationRequest
	GetAdminIDCardExpDate() *string
	SetAdminIDCardFrontFace(v string) *UpdateSmsQualificationRequest
	GetAdminIDCardFrontFace() *string
	SetAdminIDCardNo(v string) *UpdateSmsQualificationRequest
	GetAdminIDCardNo() *string
	SetAdminIDCardPic(v string) *UpdateSmsQualificationRequest
	GetAdminIDCardPic() *string
	SetAdminIDCardType(v string) *UpdateSmsQualificationRequest
	GetAdminIDCardType() *string
	SetAdminName(v string) *UpdateSmsQualificationRequest
	GetAdminName() *string
	SetAdminPhoneNo(v string) *UpdateSmsQualificationRequest
	GetAdminPhoneNo() *string
	SetBusinessLicensePics(v []*UpdateSmsQualificationRequestBusinessLicensePics) *UpdateSmsQualificationRequest
	GetBusinessLicensePics() []*UpdateSmsQualificationRequestBusinessLicensePics
	SetBussinessLicenseExpDate(v string) *UpdateSmsQualificationRequest
	GetBussinessLicenseExpDate() *string
	SetCertifyCode(v string) *UpdateSmsQualificationRequest
	GetCertifyCode() *string
	SetCompanyName(v string) *UpdateSmsQualificationRequest
	GetCompanyName() *string
	SetLegalPersonIDCardNo(v string) *UpdateSmsQualificationRequest
	GetLegalPersonIDCardNo() *string
	SetLegalPersonIDCardType(v string) *UpdateSmsQualificationRequest
	GetLegalPersonIDCardType() *string
	SetLegalPersonIdCardBackSide(v string) *UpdateSmsQualificationRequest
	GetLegalPersonIdCardBackSide() *string
	SetLegalPersonIdCardEffTime(v string) *UpdateSmsQualificationRequest
	GetLegalPersonIdCardEffTime() *string
	SetLegalPersonIdCardFrontSide(v string) *UpdateSmsQualificationRequest
	GetLegalPersonIdCardFrontSide() *string
	SetLegalPersonName(v string) *UpdateSmsQualificationRequest
	GetLegalPersonName() *string
	SetOrderId(v int64) *UpdateSmsQualificationRequest
	GetOrderId() *int64
	SetOtherFiles(v []*UpdateSmsQualificationRequestOtherFiles) *UpdateSmsQualificationRequest
	GetOtherFiles() []*UpdateSmsQualificationRequestOtherFiles
	SetOwnerId(v int64) *UpdateSmsQualificationRequest
	GetOwnerId() *int64
	SetQualificationGroupId(v int64) *UpdateSmsQualificationRequest
	GetQualificationGroupId() *int64
	SetResourceOwnerAccount(v string) *UpdateSmsQualificationRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *UpdateSmsQualificationRequest
	GetResourceOwnerId() *int64
}

type UpdateSmsQualificationRequest struct {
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
	BusinessLicensePics []*UpdateSmsQualificationRequestBusinessLicensePics `json:"BusinessLicensePics,omitempty" xml:"BusinessLicensePics,omitempty" type:"Repeated"`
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
	OtherFiles []*UpdateSmsQualificationRequestOtherFiles `json:"OtherFiles,omitempty" xml:"OtherFiles,omitempty" type:"Repeated"`
	OwnerId    *int64                                     `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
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

func (s UpdateSmsQualificationRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSmsQualificationRequest) GoString() string {
	return s.String()
}

func (s *UpdateSmsQualificationRequest) GetAdminIDCardExpDate() *string {
	return s.AdminIDCardExpDate
}

func (s *UpdateSmsQualificationRequest) GetAdminIDCardFrontFace() *string {
	return s.AdminIDCardFrontFace
}

func (s *UpdateSmsQualificationRequest) GetAdminIDCardNo() *string {
	return s.AdminIDCardNo
}

func (s *UpdateSmsQualificationRequest) GetAdminIDCardPic() *string {
	return s.AdminIDCardPic
}

func (s *UpdateSmsQualificationRequest) GetAdminIDCardType() *string {
	return s.AdminIDCardType
}

func (s *UpdateSmsQualificationRequest) GetAdminName() *string {
	return s.AdminName
}

func (s *UpdateSmsQualificationRequest) GetAdminPhoneNo() *string {
	return s.AdminPhoneNo
}

func (s *UpdateSmsQualificationRequest) GetBusinessLicensePics() []*UpdateSmsQualificationRequestBusinessLicensePics {
	return s.BusinessLicensePics
}

func (s *UpdateSmsQualificationRequest) GetBussinessLicenseExpDate() *string {
	return s.BussinessLicenseExpDate
}

func (s *UpdateSmsQualificationRequest) GetCertifyCode() *string {
	return s.CertifyCode
}

func (s *UpdateSmsQualificationRequest) GetCompanyName() *string {
	return s.CompanyName
}

func (s *UpdateSmsQualificationRequest) GetLegalPersonIDCardNo() *string {
	return s.LegalPersonIDCardNo
}

func (s *UpdateSmsQualificationRequest) GetLegalPersonIDCardType() *string {
	return s.LegalPersonIDCardType
}

func (s *UpdateSmsQualificationRequest) GetLegalPersonIdCardBackSide() *string {
	return s.LegalPersonIdCardBackSide
}

func (s *UpdateSmsQualificationRequest) GetLegalPersonIdCardEffTime() *string {
	return s.LegalPersonIdCardEffTime
}

func (s *UpdateSmsQualificationRequest) GetLegalPersonIdCardFrontSide() *string {
	return s.LegalPersonIdCardFrontSide
}

func (s *UpdateSmsQualificationRequest) GetLegalPersonName() *string {
	return s.LegalPersonName
}

func (s *UpdateSmsQualificationRequest) GetOrderId() *int64 {
	return s.OrderId
}

func (s *UpdateSmsQualificationRequest) GetOtherFiles() []*UpdateSmsQualificationRequestOtherFiles {
	return s.OtherFiles
}

func (s *UpdateSmsQualificationRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *UpdateSmsQualificationRequest) GetQualificationGroupId() *int64 {
	return s.QualificationGroupId
}

func (s *UpdateSmsQualificationRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *UpdateSmsQualificationRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *UpdateSmsQualificationRequest) SetAdminIDCardExpDate(v string) *UpdateSmsQualificationRequest {
	s.AdminIDCardExpDate = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetAdminIDCardFrontFace(v string) *UpdateSmsQualificationRequest {
	s.AdminIDCardFrontFace = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetAdminIDCardNo(v string) *UpdateSmsQualificationRequest {
	s.AdminIDCardNo = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetAdminIDCardPic(v string) *UpdateSmsQualificationRequest {
	s.AdminIDCardPic = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetAdminIDCardType(v string) *UpdateSmsQualificationRequest {
	s.AdminIDCardType = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetAdminName(v string) *UpdateSmsQualificationRequest {
	s.AdminName = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetAdminPhoneNo(v string) *UpdateSmsQualificationRequest {
	s.AdminPhoneNo = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetBusinessLicensePics(v []*UpdateSmsQualificationRequestBusinessLicensePics) *UpdateSmsQualificationRequest {
	s.BusinessLicensePics = v
	return s
}

func (s *UpdateSmsQualificationRequest) SetBussinessLicenseExpDate(v string) *UpdateSmsQualificationRequest {
	s.BussinessLicenseExpDate = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetCertifyCode(v string) *UpdateSmsQualificationRequest {
	s.CertifyCode = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetCompanyName(v string) *UpdateSmsQualificationRequest {
	s.CompanyName = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetLegalPersonIDCardNo(v string) *UpdateSmsQualificationRequest {
	s.LegalPersonIDCardNo = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetLegalPersonIDCardType(v string) *UpdateSmsQualificationRequest {
	s.LegalPersonIDCardType = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetLegalPersonIdCardBackSide(v string) *UpdateSmsQualificationRequest {
	s.LegalPersonIdCardBackSide = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetLegalPersonIdCardEffTime(v string) *UpdateSmsQualificationRequest {
	s.LegalPersonIdCardEffTime = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetLegalPersonIdCardFrontSide(v string) *UpdateSmsQualificationRequest {
	s.LegalPersonIdCardFrontSide = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetLegalPersonName(v string) *UpdateSmsQualificationRequest {
	s.LegalPersonName = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetOrderId(v int64) *UpdateSmsQualificationRequest {
	s.OrderId = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetOtherFiles(v []*UpdateSmsQualificationRequestOtherFiles) *UpdateSmsQualificationRequest {
	s.OtherFiles = v
	return s
}

func (s *UpdateSmsQualificationRequest) SetOwnerId(v int64) *UpdateSmsQualificationRequest {
	s.OwnerId = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetQualificationGroupId(v int64) *UpdateSmsQualificationRequest {
	s.QualificationGroupId = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetResourceOwnerAccount(v string) *UpdateSmsQualificationRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *UpdateSmsQualificationRequest) SetResourceOwnerId(v int64) *UpdateSmsQualificationRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *UpdateSmsQualificationRequest) Validate() error {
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

type UpdateSmsQualificationRequestBusinessLicensePics struct {
	// The business certificate image. Only JPG, PNG, GIF, and JPEG formats are supported. The image size cannot exceed 5 MB. Specify the file path of the image uploaded to OSS. The file name cannot contain Chinese characters or special characters. For more information about the upload operation, see [Upload objects to OSS](https://help.aliyun.com/document_detail/2833114.html).
	//
	// 	Notice:
	//
	// Color originals of the certificate do not require a seal. If you upload a photocopy or a black-and-white photo, you must affix the official red seal of the enterprise on the photocopy and upload a photo of it.
	//
	// example:
	//
	// 123456/111.png
	LicensePic *string `json:"LicensePic,omitempty" xml:"LicensePic,omitempty"`
	// The business certificate type. Valid values:
	//
	// - socialCreditLicense: Social credit code certificate.
	//
	// - businessLicense: Enterprise business license.
	//
	// - signLegalLicense: Legal person certificate of a public institution.
	//
	// - otherLicense: Other.
	//
	// Upload one of the preceding certificates. The certificate must contain the enterprise name, unified social credit code, and certificate validity period.
	//
	// example:
	//
	// businessLicense
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s UpdateSmsQualificationRequestBusinessLicensePics) String() string {
	return dara.Prettify(s)
}

func (s UpdateSmsQualificationRequestBusinessLicensePics) GoString() string {
	return s.String()
}

func (s *UpdateSmsQualificationRequestBusinessLicensePics) GetLicensePic() *string {
	return s.LicensePic
}

func (s *UpdateSmsQualificationRequestBusinessLicensePics) GetType() *string {
	return s.Type
}

func (s *UpdateSmsQualificationRequestBusinessLicensePics) SetLicensePic(v string) *UpdateSmsQualificationRequestBusinessLicensePics {
	s.LicensePic = &v
	return s
}

func (s *UpdateSmsQualificationRequestBusinessLicensePics) SetType(v string) *UpdateSmsQualificationRequestBusinessLicensePics {
	s.Type = &v
	return s
}

func (s *UpdateSmsQualificationRequestBusinessLicensePics) Validate() error {
	return dara.Validate(s)
}

type UpdateSmsQualificationRequestOtherFiles struct {
	// The additional material file. Only PNG, JPG, JPEG, DOC, DOCX, and PDF formats are supported. The file size cannot exceed 5 MB. Specify the file path of the file uploaded to OSS. The file name cannot contain Chinese characters or special characters. For more information about the upload operation, see [Upload objects to OSS](https://help.aliyun.com/document_detail/2833114.html).
	//
	// example:
	//
	// 123456/111.png
	LicensePic *string `json:"LicensePic,omitempty" xml:"LicensePic,omitempty"`
}

func (s UpdateSmsQualificationRequestOtherFiles) String() string {
	return dara.Prettify(s)
}

func (s UpdateSmsQualificationRequestOtherFiles) GoString() string {
	return s.String()
}

func (s *UpdateSmsQualificationRequestOtherFiles) GetLicensePic() *string {
	return s.LicensePic
}

func (s *UpdateSmsQualificationRequestOtherFiles) SetLicensePic(v string) *UpdateSmsQualificationRequestOtherFiles {
	s.LicensePic = &v
	return s
}

func (s *UpdateSmsQualificationRequestOtherFiles) Validate() error {
	return dara.Validate(s)
}
