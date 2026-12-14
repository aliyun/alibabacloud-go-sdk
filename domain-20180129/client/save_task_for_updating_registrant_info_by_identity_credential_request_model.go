// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddress(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetAddress() *string
	SetCity(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetCity() *string
	SetCountry(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetCountry() *string
	SetDomainName(v []*string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetDomainName() []*string
	SetEmail(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetEmail() *string
	SetIdentityCredential(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetIdentityCredential() *string
	SetIdentityCredentialNo(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetIdentityCredentialNo() *string
	SetIdentityCredentialType(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetIdentityCredentialType() *string
	SetLang(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetLang() *string
	SetPostalCode(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetPostalCode() *string
	SetProvince(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetProvince() *string
	SetRegistrantName(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetRegistrantName() *string
	SetRegistrantOrganization(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetRegistrantOrganization() *string
	SetRegistrantType(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetRegistrantType() *string
	SetTelArea(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetTelArea() *string
	SetTelExt(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetTelExt() *string
	SetTelephone(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetTelephone() *string
	SetTransferOutProhibited(v bool) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetTransferOutProhibited() *bool
	SetUserClientIp(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetUserClientIp() *string
	SetZhAddress(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetZhAddress() *string
	SetZhCity(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetZhCity() *string
	SetZhProvince(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetZhProvince() *string
	SetZhRegistrantName(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetZhRegistrantName() *string
	SetZhRegistrantOrganization(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest
	GetZhRegistrantOrganization() *string
}

type SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest struct {
	// The detailed address.
	//
	// example:
	//
	// chao yang qu
	Address *string `json:"Address,omitempty" xml:"Address,omitempty"`
	// The city.
	//
	// example:
	//
	// bei jing shi
	City *string `json:"City,omitempty" xml:"City,omitempty"`
	// The country code, such as **CN*	- and **US**.
	//
	// example:
	//
	// CN
	Country *string `json:"Country,omitempty" xml:"Country,omitempty"`
	// The list of domain names.
	//
	// This parameter is required.
	//
	// example:
	//
	// alibabacloud.com
	DomainName []*string `json:"DomainName,omitempty" xml:"DomainName,omitempty" type:"Repeated"`
	// The email address.
	//
	// example:
	//
	// test@aliyun.com
	Email *string `json:"Email,omitempty" xml:"Email,omitempty"`
	// The Base64-encoded image of the identity verification certificate. The image must meet the following requirements:
	//
	// - The image is in **jpg*	- or **bmp*	- format.
	//
	// - The size of the original image is **55 KB to 1 MB**.
	//
	// This parameter is required.
	//
	// example:
	//
	// h6UPhXz/ADP/2Q==
	IdentityCredential *string `json:"IdentityCredential,omitempty" xml:"IdentityCredential,omitempty"`
	// The number of the identity verification certificate, such as the ID card number or Unified Social Credit Code.
	//
	// This parameter is required.
	//
	// example:
	//
	// 5****************9
	IdentityCredentialNo *string `json:"IdentityCredentialNo,omitempty" xml:"IdentityCredentialNo,omitempty"`
	// The type of the identity verification certificate. Valid values:
	//
	// - **SFZ**: ID card.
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
	// If the certificate you use is not listed above, see [Supported identity verification certificate types](https://help.aliyun.com/document_detail/72209.html) for the values of the corresponding certificate types.
	//
	// > Make sure that the selected certificate type matches the certificate you provide.
	//
	// This parameter is required.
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
	// example:
	//
	// 123456
	PostalCode *string `json:"PostalCode,omitempty" xml:"PostalCode,omitempty"`
	// The province.
	//
	// example:
	//
	// bei jing
	Province *string `json:"Province,omitempty" xml:"Province,omitempty"`
	// The name of the contact.
	//
	// example:
	//
	// ce shi
	RegistrantName *string `json:"RegistrantName,omitempty" xml:"RegistrantName,omitempty"`
	// The name of the domain name registrant.
	//
	// example:
	//
	// ce shi
	RegistrantOrganization *string `json:"RegistrantOrganization,omitempty" xml:"RegistrantOrganization,omitempty"`
	// The type of the domain name registrant. Valid values:
	//
	// - **1**: Individual.
	//
	// - **2**: Enterprise.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	RegistrantType *string `json:"RegistrantType,omitempty" xml:"RegistrantType,omitempty"`
	// The country code for the telephone number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 86
	TelArea *string `json:"TelArea,omitempty" xml:"TelArea,omitempty"`
	// The extension number.
	//
	// example:
	//
	// 12345
	TelExt *string `json:"TelExt,omitempty" xml:"TelExt,omitempty"`
	// The telephone number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345678
	Telephone *string `json:"Telephone,omitempty" xml:"Telephone,omitempty"`
	// Specifies whether to add a transfer prohibition lock, which restricts the domain name from being transferred out within 60 days after the registrant information is updated. Default value: **false**, which indicates that the transfer-out is not restricted.
	//
	// This parameter is required.
	//
	// example:
	//
	// false
	TransferOutProhibited *bool `json:"TransferOutProhibited,omitempty" xml:"TransferOutProhibited,omitempty"`
	// The IP address of the user.
	//
	// example:
	//
	// 127.0.0.1
	UserClientIp *string `json:"UserClientIp,omitempty" xml:"UserClientIp,omitempty"`
	// The address in Chinese.
	//
	// example:
	//
	// 朝阳区
	ZhAddress *string `json:"ZhAddress,omitempty" xml:"ZhAddress,omitempty"`
	// The city name in Chinese.
	//
	// example:
	//
	// 北京市
	ZhCity *string `json:"ZhCity,omitempty" xml:"ZhCity,omitempty"`
	// The province name in Chinese.
	//
	// example:
	//
	// 北京
	ZhProvince *string `json:"ZhProvince,omitempty" xml:"ZhProvince,omitempty"`
	// The name of the contact in Chinese.
	//
	// example:
	//
	// 测试
	ZhRegistrantName *string `json:"ZhRegistrantName,omitempty" xml:"ZhRegistrantName,omitempty"`
	// The name of the domain name registrant in Chinese.
	//
	// example:
	//
	// 测试
	ZhRegistrantOrganization *string `json:"ZhRegistrantOrganization,omitempty" xml:"ZhRegistrantOrganization,omitempty"`
}

func (s SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) String() string {
	return dara.Prettify(s)
}

func (s SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GoString() string {
	return s.String()
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetAddress() *string {
	return s.Address
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetCity() *string {
	return s.City
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetCountry() *string {
	return s.Country
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetDomainName() []*string {
	return s.DomainName
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetEmail() *string {
	return s.Email
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetIdentityCredential() *string {
	return s.IdentityCredential
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetIdentityCredentialNo() *string {
	return s.IdentityCredentialNo
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetIdentityCredentialType() *string {
	return s.IdentityCredentialType
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetLang() *string {
	return s.Lang
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetPostalCode() *string {
	return s.PostalCode
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetProvince() *string {
	return s.Province
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetRegistrantName() *string {
	return s.RegistrantName
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetRegistrantOrganization() *string {
	return s.RegistrantOrganization
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetRegistrantType() *string {
	return s.RegistrantType
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetTelArea() *string {
	return s.TelArea
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetTelExt() *string {
	return s.TelExt
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetTelephone() *string {
	return s.Telephone
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetTransferOutProhibited() *bool {
	return s.TransferOutProhibited
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetUserClientIp() *string {
	return s.UserClientIp
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetZhAddress() *string {
	return s.ZhAddress
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetZhCity() *string {
	return s.ZhCity
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetZhProvince() *string {
	return s.ZhProvince
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetZhRegistrantName() *string {
	return s.ZhRegistrantName
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) GetZhRegistrantOrganization() *string {
	return s.ZhRegistrantOrganization
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetAddress(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.Address = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetCity(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.City = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetCountry(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.Country = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetDomainName(v []*string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.DomainName = v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetEmail(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.Email = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetIdentityCredential(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.IdentityCredential = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetIdentityCredentialNo(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.IdentityCredentialNo = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetIdentityCredentialType(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.IdentityCredentialType = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetLang(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.Lang = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetPostalCode(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.PostalCode = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetProvince(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.Province = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetRegistrantName(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.RegistrantName = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetRegistrantOrganization(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.RegistrantOrganization = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetRegistrantType(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.RegistrantType = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetTelArea(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.TelArea = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetTelExt(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.TelExt = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetTelephone(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.Telephone = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetTransferOutProhibited(v bool) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.TransferOutProhibited = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetUserClientIp(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.UserClientIp = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetZhAddress(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.ZhAddress = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetZhCity(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.ZhCity = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetZhProvince(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.ZhProvince = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetZhRegistrantName(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.ZhRegistrantName = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) SetZhRegistrantOrganization(v string) *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest {
	s.ZhRegistrantOrganization = &v
	return s
}

func (s *SaveTaskForUpdatingRegistrantInfoByIdentityCredentialRequest) Validate() error {
	return dara.Validate(s)
}
