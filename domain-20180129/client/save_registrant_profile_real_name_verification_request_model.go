// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveRegistrantProfileRealNameVerificationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddress(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetAddress() *string
	SetCity(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetCity() *string
	SetCountry(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetCountry() *string
	SetEmail(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetEmail() *string
	SetIdentityCredential(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetIdentityCredential() *string
	SetIdentityCredentialNo(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetIdentityCredentialNo() *string
	SetIdentityCredentialType(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetIdentityCredentialType() *string
	SetLang(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetLang() *string
	SetPostalCode(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetPostalCode() *string
	SetProvince(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetProvince() *string
	SetRegistrantName(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetRegistrantName() *string
	SetRegistrantOrganization(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetRegistrantOrganization() *string
	SetRegistrantProfileId(v int64) *SaveRegistrantProfileRealNameVerificationRequest
	GetRegistrantProfileId() *int64
	SetRegistrantProfileType(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetRegistrantProfileType() *string
	SetRegistrantType(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetRegistrantType() *string
	SetTelArea(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetTelArea() *string
	SetTelExt(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetTelExt() *string
	SetTelephone(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetTelephone() *string
	SetUserClientIp(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetUserClientIp() *string
	SetZhAddress(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetZhAddress() *string
	SetZhCity(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetZhCity() *string
	SetZhProvince(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetZhProvince() *string
	SetZhRegistrantName(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetZhRegistrantName() *string
	SetZhRegistrantOrganization(v string) *SaveRegistrantProfileRealNameVerificationRequest
	GetZhRegistrantOrganization() *string
}

type SaveRegistrantProfileRealNameVerificationRequest struct {
	// The detailed address in English.
	//
	// > This parameter is available and required only when the **RegistrantProfileId*	- parameter is not specified. If this parameter is not specified, domain name registration fails.
	//
	// example:
	//
	// chao yang qu
	Address *string `json:"Address,omitempty" xml:"Address,omitempty"`
	// The city name in English.
	//
	// > This parameter is available and required only when the **RegistrantProfileId*	- parameter is not specified. If this parameter is not specified, domain name registration fails.
	//
	// example:
	//
	// bei jing shi
	City *string `json:"City,omitempty" xml:"City,omitempty"`
	// The country code, such as **CN**.
	//
	// > This parameter is available and required only when the **RegistrantProfileId*	- parameter is not specified. If this parameter is not specified, domain name registration fails.
	//
	// example:
	//
	// CN
	Country *string `json:"Country,omitempty" xml:"Country,omitempty"`
	// The email address.
	//
	// > This parameter is available and required only when the **RegistrantProfileId*	- parameter is not specified. If this parameter is not specified, domain name registration fails.
	//
	// example:
	//
	// username@example.com
	Email *string `json:"Email,omitempty" xml:"Email,omitempty"`
	// The Base64-encoded image of the real-name verification material. The image must meet the following requirements:
	//
	// - The image is in **JPG*	- or **BMP*	- format.
	//
	// - The size of the original image is **55 KB to 1 MB**.
	//
	// example:
	//
	// dGVzdA==
	IdentityCredential *string `json:"IdentityCredential,omitempty" xml:"IdentityCredential,omitempty"`
	// The certificate number for real-name verification.
	//
	// example:
	//
	// 4111111111111110**
	IdentityCredentialNo *string `json:"IdentityCredentialNo,omitempty" xml:"IdentityCredentialNo,omitempty"`
	// The type of the certificate for real-name verification. Valid values:
	//
	// - **SFZ**: Resident identity card.
	//
	// - **HZ**: Passport.
	//
	// - **YYZZ**: Business license.
	//
	// - **ORG**: Organization code certificate.
	//
	// - **XYDM**: Unified Social Credit Code certificate.
	//
	// - **TXZ**: Mainland Travel Permit for Hong Kong and Macao Residents.
	//
	// > For more information about valid values for other certificate types, see [Certificate types that support real-name verification](https://help.aliyun.com/document_detail/72209.html).
	//
	// example:
	//
	// SFZ
	IdentityCredentialType *string `json:"IdentityCredentialType,omitempty" xml:"IdentityCredentialType,omitempty"`
	// The language of the error message returned by the API operation. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// Default value: **en**.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The postal code.
	//
	// > This parameter is available and required only when the **RegistrantProfileId*	- parameter is not specified. If this parameter is not specified, domain name registration fails.
	//
	// example:
	//
	// 1234567
	PostalCode *string `json:"PostalCode,omitempty" xml:"PostalCode,omitempty"`
	// The province name in English.
	//
	// > This parameter is available and required only when the **RegistrantProfileId*	- parameter is not specified. If this parameter is not specified, domain name registration fails.
	//
	// example:
	//
	// bei jing
	Province *string `json:"Province,omitempty" xml:"Province,omitempty"`
	// The name of the domain name contact in English.
	//
	// > This parameter is available and required only when the **RegistrantProfileId*	- parameter is not specified. If this parameter is not specified, domain name registration fails.
	//
	// example:
	//
	// ce shi
	RegistrantName *string `json:"RegistrantName,omitempty" xml:"RegistrantName,omitempty"`
	// The name of the domain name registrant in English.
	//
	// > This parameter is available and required only when the **RegistrantProfileId*	- parameter is not specified. If this parameter is not specified, domain name registration fails.
	//
	// example:
	//
	// ce shi
	RegistrantOrganization *string `json:"RegistrantOrganization,omitempty" xml:"RegistrantOrganization,omitempty"`
	// The ID of the domain name registrant profile to be saved.
	//
	// The ID is automatically generated by the system after the registrant profile is created. You can call the [QueryRegistrantProfiles](https://help.aliyun.com/document_detail/67701.html) operation to query the ID of the registrant profile.
	//
	// example:
	//
	// 1234567
	RegistrantProfileId *int64 `json:"RegistrantProfileId,omitempty" xml:"RegistrantProfileId,omitempty"`
	// The templatetype of the registrant profile. Valid values:
	//
	// - **common**: General template.
	//
	// - **cnnic**: CNNIC template.
	//
	// > The CNNIC template is supported only on the Alibaba Cloud International site. Domain names registered under the CNNIC registry, such as ".cn", on the Alibaba Cloud International site must use the CNNIC template. Other domain names use the general template.
	//
	// example:
	//
	// common
	RegistrantProfileType *string `json:"RegistrantProfileType,omitempty" xml:"RegistrantProfileType,omitempty"`
	// The type of the domain name registrant. Valid values:
	//
	// - **1**: Individual.
	//
	// - **2**: Enterprise or organization.
	//
	// > This parameter is available and required only when the **RegistrantProfileId*	- parameter is not specified. If this parameter is not specified, domain name registration fails.
	//
	// example:
	//
	// 1
	RegistrantType *string `json:"RegistrantType,omitempty" xml:"RegistrantType,omitempty"`
	// The country code for the phone number.
	//
	// > For example, the country code for China is **86**.
	//
	// example:
	//
	// 86
	TelArea *string `json:"TelArea,omitempty" xml:"TelArea,omitempty"`
	// The extension number.
	//
	// > This parameter is available and required only when the **RegistrantProfileId*	- parameter is not specified. If this parameter is not specified, domain name registration fails.
	//
	// example:
	//
	// 1234
	TelExt *string `json:"TelExt,omitempty" xml:"TelExt,omitempty"`
	// The phone number.
	//
	// > This parameter is available and required only when the **RegistrantProfileId*	- parameter is not specified. If this parameter is not specified, domain name registration fails.
	//
	// example:
	//
	// 12345678
	Telephone *string `json:"Telephone,omitempty" xml:"Telephone,omitempty"`
	// The IP address of the user. You can set this parameter to **127.0.0.1**.
	//
	// example:
	//
	// 127.0.0.1
	UserClientIp *string `json:"UserClientIp,omitempty" xml:"UserClientIp,omitempty"`
	// The detailed address in Chinese.
	//
	// > This parameter is applicable only to the Alibaba Cloud China site. This parameter is available and required only when the **RegistrantProfileId*	- parameter is not specified. If this parameter is not specified, domain name registration fails.
	//
	// example:
	//
	// 朝阳区
	ZhAddress *string `json:"ZhAddress,omitempty" xml:"ZhAddress,omitempty"`
	// The city name in Chinese.
	//
	// > This parameter is applicable only to the Alibaba Cloud China site. This parameter is available and required only when the **RegistrantProfileId*	- parameter is not specified. If this parameter is not specified, domain name registration fails.
	//
	// example:
	//
	// 北京市
	ZhCity *string `json:"ZhCity,omitempty" xml:"ZhCity,omitempty"`
	// The province name in Chinese.
	//
	// > This parameter is applicable only to the Alibaba Cloud China site. This parameter is available and required only when the **RegistrantProfileId*	- parameter is not specified. If this parameter is not specified, domain name registration fails.
	//
	// example:
	//
	// 北京
	ZhProvince *string `json:"ZhProvince,omitempty" xml:"ZhProvince,omitempty"`
	// The name of the domain name contact in Chinese.
	//
	// > This parameter is applicable only to the Alibaba Cloud China site. This parameter is available and required only when the **RegistrantProfileId*	- parameter is not specified. If this parameter is not specified, domain name registration fails.
	//
	// example:
	//
	// 测试
	ZhRegistrantName *string `json:"ZhRegistrantName,omitempty" xml:"ZhRegistrantName,omitempty"`
	// The name of the domain name registrant in Chinese.
	//
	// > This parameter is applicable only to the Alibaba Cloud China site. This parameter is available and required only when the **RegistrantProfileId*	- parameter is not specified. If this parameter is not specified, domain name registration fails.
	//
	// example:
	//
	// 测试
	ZhRegistrantOrganization *string `json:"ZhRegistrantOrganization,omitempty" xml:"ZhRegistrantOrganization,omitempty"`
}

func (s SaveRegistrantProfileRealNameVerificationRequest) String() string {
	return dara.Prettify(s)
}

func (s SaveRegistrantProfileRealNameVerificationRequest) GoString() string {
	return s.String()
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetAddress() *string {
	return s.Address
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetCity() *string {
	return s.City
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetCountry() *string {
	return s.Country
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetEmail() *string {
	return s.Email
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetIdentityCredential() *string {
	return s.IdentityCredential
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetIdentityCredentialNo() *string {
	return s.IdentityCredentialNo
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetIdentityCredentialType() *string {
	return s.IdentityCredentialType
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetLang() *string {
	return s.Lang
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetPostalCode() *string {
	return s.PostalCode
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetProvince() *string {
	return s.Province
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetRegistrantName() *string {
	return s.RegistrantName
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetRegistrantOrganization() *string {
	return s.RegistrantOrganization
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetRegistrantProfileId() *int64 {
	return s.RegistrantProfileId
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetRegistrantProfileType() *string {
	return s.RegistrantProfileType
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetRegistrantType() *string {
	return s.RegistrantType
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetTelArea() *string {
	return s.TelArea
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetTelExt() *string {
	return s.TelExt
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetTelephone() *string {
	return s.Telephone
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetUserClientIp() *string {
	return s.UserClientIp
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetZhAddress() *string {
	return s.ZhAddress
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetZhCity() *string {
	return s.ZhCity
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetZhProvince() *string {
	return s.ZhProvince
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetZhRegistrantName() *string {
	return s.ZhRegistrantName
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) GetZhRegistrantOrganization() *string {
	return s.ZhRegistrantOrganization
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetAddress(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.Address = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetCity(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.City = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetCountry(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.Country = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetEmail(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.Email = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetIdentityCredential(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.IdentityCredential = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetIdentityCredentialNo(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.IdentityCredentialNo = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetIdentityCredentialType(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.IdentityCredentialType = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetLang(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.Lang = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetPostalCode(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.PostalCode = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetProvince(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.Province = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetRegistrantName(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.RegistrantName = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetRegistrantOrganization(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.RegistrantOrganization = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetRegistrantProfileId(v int64) *SaveRegistrantProfileRealNameVerificationRequest {
	s.RegistrantProfileId = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetRegistrantProfileType(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.RegistrantProfileType = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetRegistrantType(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.RegistrantType = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetTelArea(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.TelArea = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetTelExt(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.TelExt = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetTelephone(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.Telephone = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetUserClientIp(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.UserClientIp = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetZhAddress(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.ZhAddress = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetZhCity(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.ZhCity = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetZhProvince(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.ZhProvince = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetZhRegistrantName(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.ZhRegistrantName = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) SetZhRegistrantOrganization(v string) *SaveRegistrantProfileRealNameVerificationRequest {
	s.ZhRegistrantOrganization = &v
	return s
}

func (s *SaveRegistrantProfileRealNameVerificationRequest) Validate() error {
	return dara.Validate(s)
}
