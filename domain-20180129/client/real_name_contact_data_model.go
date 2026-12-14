// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRealNameContactData interface {
	dara.Model
	String() string
	GoString() string
	SetContactor(v *RealNameContactDataContactor) *RealNameContactData
	GetContactor() *RealNameContactDataContactor
	SetKey(v string) *RealNameContactData
	GetKey() *string
	SetProductContacts(v []*RealNameContactDataProductContacts) *RealNameContactData
	GetProductContacts() []*RealNameContactDataProductContacts
	SetRealNameCredentials(v []*RealNameContactDataRealNameCredentials) *RealNameContactData
	GetRealNameCredentials() []*RealNameContactDataRealNameCredentials
	SetRealNameEvidence(v *RealNameContactDataRealNameEvidence) *RealNameContactData
	GetRealNameEvidence() *RealNameContactDataRealNameEvidence
}

type RealNameContactData struct {
	// The registrant and contact information, including names or organization names in Chinese and English, as well as telephone and fax numbers.
	//
	// This parameter is required.
	Contactor *RealNameContactDataContactor `json:"Contactor,omitempty" xml:"Contactor,omitempty" type:"Struct"`
	// The unique non-empty alias for the information within the current request, which is referenced by ContactInfoKey in the domain name details.
	//
	// This parameter is required.
	//
	// example:
	//
	// contact-1
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The additional information provided by full suffix and optional target product. This parameter is optional if not needed.
	ProductContacts []*RealNameContactDataProductContacts `json:"ProductContacts,omitempty" xml:"ProductContacts,omitempty" type:"Repeated"`
	// The existing set of real-name certificates for the contact.
	RealNameCredentials []*RealNameContactDataRealNameCredentials `json:"RealNameCredentials,omitempty" xml:"RealNameCredentials,omitempty" type:"Repeated"`
	// The existing real-name verification results of the contact. A single audit artifact comes from the same applicable successful result.
	RealNameEvidence *RealNameContactDataRealNameEvidence `json:"RealNameEvidence,omitempty" xml:"RealNameEvidence,omitempty" type:"Struct"`
}

func (s RealNameContactData) String() string {
	return dara.Prettify(s)
}

func (s RealNameContactData) GoString() string {
	return s.String()
}

func (s *RealNameContactData) GetContactor() *RealNameContactDataContactor {
	return s.Contactor
}

func (s *RealNameContactData) GetKey() *string {
	return s.Key
}

func (s *RealNameContactData) GetProductContacts() []*RealNameContactDataProductContacts {
	return s.ProductContacts
}

func (s *RealNameContactData) GetRealNameCredentials() []*RealNameContactDataRealNameCredentials {
	return s.RealNameCredentials
}

func (s *RealNameContactData) GetRealNameEvidence() *RealNameContactDataRealNameEvidence {
	return s.RealNameEvidence
}

func (s *RealNameContactData) SetContactor(v *RealNameContactDataContactor) *RealNameContactData {
	s.Contactor = v
	return s
}

func (s *RealNameContactData) SetKey(v string) *RealNameContactData {
	s.Key = &v
	return s
}

func (s *RealNameContactData) SetProductContacts(v []*RealNameContactDataProductContacts) *RealNameContactData {
	s.ProductContacts = v
	return s
}

func (s *RealNameContactData) SetRealNameCredentials(v []*RealNameContactDataRealNameCredentials) *RealNameContactData {
	s.RealNameCredentials = v
	return s
}

func (s *RealNameContactData) SetRealNameEvidence(v *RealNameContactDataRealNameEvidence) *RealNameContactData {
	s.RealNameEvidence = v
	return s
}

func (s *RealNameContactData) Validate() error {
	if s.Contactor != nil {
		if err := s.Contactor.Validate(); err != nil {
			return err
		}
	}
	if s.ProductContacts != nil {
		for _, item := range s.ProductContacts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RealNameCredentials != nil {
		for _, item := range s.RealNameCredentials {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RealNameEvidence != nil {
		if err := s.RealNameEvidence.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type RealNameContactDataContactor struct {
	// The address in English.
	//
	// example:
	//
	// 1 Example Road
	Address *string `json:"Address,omitempty" xml:"Address,omitempty"`
	// The city in English.
	//
	// example:
	//
	// Hangzhou
	City *string `json:"City,omitempty" xml:"City,omitempty"`
	// The pinyin of the registrant name.
	//
	// example:
	//
	// Shi Li Ke Ji You Xian Gong Si
	CompanyPinyin *string `json:"CompanyPinyin,omitempty" xml:"CompanyPinyin,omitempty"`
	// The abbreviation of the registrant name.
	//
	// example:
	//
	// SLKJ
	CompanySuoxie *string `json:"CompanySuoxie,omitempty" xml:"CompanySuoxie,omitempty"`
	// The organization type.
	//
	// example:
	//
	// S18
	CompanyType *string `json:"CompanyType,omitempty" xml:"CompanyType,omitempty"`
	// The country or region code.
	//
	// example:
	//
	// CN
	Country *string `json:"Country,omitempty" xml:"Country,omitempty"`
	// The email address of the new registrant.
	//
	// example:
	//
	// holder@example.com
	Email *string `json:"Email,omitempty" xml:"Email,omitempty"`
	// The international area code of the fax number.
	//
	// example:
	//
	// 86
	FaxArea *string `json:"FaxArea,omitempty" xml:"FaxArea,omitempty"`
	// The fax extension number.
	//
	// example:
	//
	// 1234
	FaxExt *string `json:"FaxExt,omitempty" xml:"FaxExt,omitempty"`
	// The fax number.
	//
	// example:
	//
	// 00000000
	FaxNumber *string `json:"FaxNumber,omitempty" xml:"FaxNumber,omitempty"`
	// The regional area code of the fax number.
	//
	// example:
	//
	// 571
	FaxZone *string `json:"FaxZone,omitempty" xml:"FaxZone,omitempty"`
	// The first name of the contact in English.
	//
	// example:
	//
	// Example
	FirstName *string `json:"FirstName,omitempty" xml:"FirstName,omitempty"`
	// The last name of the contact in English.
	//
	// example:
	//
	// Li
	LastName *string `json:"LastName,omitempty" xml:"LastName,omitempty"`
	// The person in charge.
	//
	// example:
	//
	// Sample person in charge
	Leader *string `json:"Leader,omitempty" xml:"Leader,omitempty"`
	// The mobile phone number.
	//
	// example:
	//
	// 1380000****
	Mobile *string `json:"Mobile,omitempty" xml:"Mobile,omitempty"`
	// The postal code.
	//
	// example:
	//
	// 310000
	PostalCode *string `json:"PostalCode,omitempty" xml:"PostalCode,omitempty"`
	// The province in English.
	//
	// example:
	//
	// Zhejiang
	Province *string `json:"Province,omitempty" xml:"Province,omitempty"`
	// The purpose of the domain name.
	//
	// example:
	//
	// Corporate website
	Purpose *string `json:"Purpose,omitempty" xml:"Purpose,omitempty"`
	// The name of the registrant in English.
	//
	// example:
	//
	// Example Technology Co., Ltd.
	RegistrantOrganization *string `json:"RegistrantOrganization,omitempty" xml:"RegistrantOrganization,omitempty"`
	// The registrant type. Valid values: 1: Individual. 2: Enterprise.
	//
	// example:
	//
	// 2
	RegistrantType *string `json:"RegistrantType,omitempty" xml:"RegistrantType,omitempty"`
	// The international area code of the telephone number.
	//
	// example:
	//
	// 86
	TelArea *string `json:"TelArea,omitempty" xml:"TelArea,omitempty"`
	// The telephone extension number.
	//
	// example:
	//
	// 1234
	TelExt *string `json:"TelExt,omitempty" xml:"TelExt,omitempty"`
	// The regional area code of the telephone number.
	//
	// example:
	//
	// 571
	TelZone *string `json:"TelZone,omitempty" xml:"TelZone,omitempty"`
	// The telephone number.
	//
	// example:
	//
	// 00000000
	Telephone *string `json:"Telephone,omitempty" xml:"Telephone,omitempty"`
	// The website address.
	//
	// example:
	//
	// https://www.example.com
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
	// The address in Chinese.
	//
	// example:
	//
	// 示例路 1 号
	ZhAddress *string `json:"ZhAddress,omitempty" xml:"ZhAddress,omitempty"`
	// The city in Chinese.
	//
	// example:
	//
	// 杭州
	ZhCity *string `json:"ZhCity,omitempty" xml:"ZhCity,omitempty"`
	// The province in Chinese.
	//
	// example:
	//
	// 浙江
	ZhProvince *string `json:"ZhProvince,omitempty" xml:"ZhProvince,omitempty"`
	// The name of the contact in Chinese.
	//
	// example:
	//
	// 示例联系人
	ZhRegistrantName *string `json:"ZhRegistrantName,omitempty" xml:"ZhRegistrantName,omitempty"`
	// The name of the registrant in Chinese.
	//
	// example:
	//
	// 示例科技有限公司
	ZhRegistrantOrganization *string `json:"ZhRegistrantOrganization,omitempty" xml:"ZhRegistrantOrganization,omitempty"`
}

func (s RealNameContactDataContactor) String() string {
	return dara.Prettify(s)
}

func (s RealNameContactDataContactor) GoString() string {
	return s.String()
}

func (s *RealNameContactDataContactor) GetAddress() *string {
	return s.Address
}

func (s *RealNameContactDataContactor) GetCity() *string {
	return s.City
}

func (s *RealNameContactDataContactor) GetCompanyPinyin() *string {
	return s.CompanyPinyin
}

func (s *RealNameContactDataContactor) GetCompanySuoxie() *string {
	return s.CompanySuoxie
}

func (s *RealNameContactDataContactor) GetCompanyType() *string {
	return s.CompanyType
}

func (s *RealNameContactDataContactor) GetCountry() *string {
	return s.Country
}

func (s *RealNameContactDataContactor) GetEmail() *string {
	return s.Email
}

func (s *RealNameContactDataContactor) GetFaxArea() *string {
	return s.FaxArea
}

func (s *RealNameContactDataContactor) GetFaxExt() *string {
	return s.FaxExt
}

func (s *RealNameContactDataContactor) GetFaxNumber() *string {
	return s.FaxNumber
}

func (s *RealNameContactDataContactor) GetFaxZone() *string {
	return s.FaxZone
}

func (s *RealNameContactDataContactor) GetFirstName() *string {
	return s.FirstName
}

func (s *RealNameContactDataContactor) GetLastName() *string {
	return s.LastName
}

func (s *RealNameContactDataContactor) GetLeader() *string {
	return s.Leader
}

func (s *RealNameContactDataContactor) GetMobile() *string {
	return s.Mobile
}

func (s *RealNameContactDataContactor) GetPostalCode() *string {
	return s.PostalCode
}

func (s *RealNameContactDataContactor) GetProvince() *string {
	return s.Province
}

func (s *RealNameContactDataContactor) GetPurpose() *string {
	return s.Purpose
}

func (s *RealNameContactDataContactor) GetRegistrantOrganization() *string {
	return s.RegistrantOrganization
}

func (s *RealNameContactDataContactor) GetRegistrantType() *string {
	return s.RegistrantType
}

func (s *RealNameContactDataContactor) GetTelArea() *string {
	return s.TelArea
}

func (s *RealNameContactDataContactor) GetTelExt() *string {
	return s.TelExt
}

func (s *RealNameContactDataContactor) GetTelZone() *string {
	return s.TelZone
}

func (s *RealNameContactDataContactor) GetTelephone() *string {
	return s.Telephone
}

func (s *RealNameContactDataContactor) GetUrl() *string {
	return s.Url
}

func (s *RealNameContactDataContactor) GetZhAddress() *string {
	return s.ZhAddress
}

func (s *RealNameContactDataContactor) GetZhCity() *string {
	return s.ZhCity
}

func (s *RealNameContactDataContactor) GetZhProvince() *string {
	return s.ZhProvince
}

func (s *RealNameContactDataContactor) GetZhRegistrantName() *string {
	return s.ZhRegistrantName
}

func (s *RealNameContactDataContactor) GetZhRegistrantOrganization() *string {
	return s.ZhRegistrantOrganization
}

func (s *RealNameContactDataContactor) SetAddress(v string) *RealNameContactDataContactor {
	s.Address = &v
	return s
}

func (s *RealNameContactDataContactor) SetCity(v string) *RealNameContactDataContactor {
	s.City = &v
	return s
}

func (s *RealNameContactDataContactor) SetCompanyPinyin(v string) *RealNameContactDataContactor {
	s.CompanyPinyin = &v
	return s
}

func (s *RealNameContactDataContactor) SetCompanySuoxie(v string) *RealNameContactDataContactor {
	s.CompanySuoxie = &v
	return s
}

func (s *RealNameContactDataContactor) SetCompanyType(v string) *RealNameContactDataContactor {
	s.CompanyType = &v
	return s
}

func (s *RealNameContactDataContactor) SetCountry(v string) *RealNameContactDataContactor {
	s.Country = &v
	return s
}

func (s *RealNameContactDataContactor) SetEmail(v string) *RealNameContactDataContactor {
	s.Email = &v
	return s
}

func (s *RealNameContactDataContactor) SetFaxArea(v string) *RealNameContactDataContactor {
	s.FaxArea = &v
	return s
}

func (s *RealNameContactDataContactor) SetFaxExt(v string) *RealNameContactDataContactor {
	s.FaxExt = &v
	return s
}

func (s *RealNameContactDataContactor) SetFaxNumber(v string) *RealNameContactDataContactor {
	s.FaxNumber = &v
	return s
}

func (s *RealNameContactDataContactor) SetFaxZone(v string) *RealNameContactDataContactor {
	s.FaxZone = &v
	return s
}

func (s *RealNameContactDataContactor) SetFirstName(v string) *RealNameContactDataContactor {
	s.FirstName = &v
	return s
}

func (s *RealNameContactDataContactor) SetLastName(v string) *RealNameContactDataContactor {
	s.LastName = &v
	return s
}

func (s *RealNameContactDataContactor) SetLeader(v string) *RealNameContactDataContactor {
	s.Leader = &v
	return s
}

func (s *RealNameContactDataContactor) SetMobile(v string) *RealNameContactDataContactor {
	s.Mobile = &v
	return s
}

func (s *RealNameContactDataContactor) SetPostalCode(v string) *RealNameContactDataContactor {
	s.PostalCode = &v
	return s
}

func (s *RealNameContactDataContactor) SetProvince(v string) *RealNameContactDataContactor {
	s.Province = &v
	return s
}

func (s *RealNameContactDataContactor) SetPurpose(v string) *RealNameContactDataContactor {
	s.Purpose = &v
	return s
}

func (s *RealNameContactDataContactor) SetRegistrantOrganization(v string) *RealNameContactDataContactor {
	s.RegistrantOrganization = &v
	return s
}

func (s *RealNameContactDataContactor) SetRegistrantType(v string) *RealNameContactDataContactor {
	s.RegistrantType = &v
	return s
}

func (s *RealNameContactDataContactor) SetTelArea(v string) *RealNameContactDataContactor {
	s.TelArea = &v
	return s
}

func (s *RealNameContactDataContactor) SetTelExt(v string) *RealNameContactDataContactor {
	s.TelExt = &v
	return s
}

func (s *RealNameContactDataContactor) SetTelZone(v string) *RealNameContactDataContactor {
	s.TelZone = &v
	return s
}

func (s *RealNameContactDataContactor) SetTelephone(v string) *RealNameContactDataContactor {
	s.Telephone = &v
	return s
}

func (s *RealNameContactDataContactor) SetUrl(v string) *RealNameContactDataContactor {
	s.Url = &v
	return s
}

func (s *RealNameContactDataContactor) SetZhAddress(v string) *RealNameContactDataContactor {
	s.ZhAddress = &v
	return s
}

func (s *RealNameContactDataContactor) SetZhCity(v string) *RealNameContactDataContactor {
	s.ZhCity = &v
	return s
}

func (s *RealNameContactDataContactor) SetZhProvince(v string) *RealNameContactDataContactor {
	s.ZhProvince = &v
	return s
}

func (s *RealNameContactDataContactor) SetZhRegistrantName(v string) *RealNameContactDataContactor {
	s.ZhRegistrantName = &v
	return s
}

func (s *RealNameContactDataContactor) SetZhRegistrantOrganization(v string) *RealNameContactDataContactor {
	s.ZhRegistrantOrganization = &v
	return s
}

func (s *RealNameContactDataContactor) Validate() error {
	return dara.Validate(s)
}

type RealNameContactDataProductContacts struct {
	// The extension fields for the suffix and applicable product, passed as a JSON object while retaining the value types and nested structure.
	//
	// example:
	//
	// {"nexusCategory":"C21","appPurpose":"P2"}
	Extensions map[string]interface{} `json:"Extensions,omitempty" xml:"Extensions,omitempty"`
	// The optional target product ID. An empty value indicates general information for the suffix, and a non-empty value indicates product-specific information.
	//
	// example:
	//
	// 123456
	ProductId *string `json:"ProductId,omitempty" xml:"ProductId,omitempty"`
	// The full domain name suffix without a leading dot, such as com and com.cn.
	//
	// This parameter is required.
	//
	// example:
	//
	// us
	Suffix *string `json:"Suffix,omitempty" xml:"Suffix,omitempty"`
}

func (s RealNameContactDataProductContacts) String() string {
	return dara.Prettify(s)
}

func (s RealNameContactDataProductContacts) GoString() string {
	return s.String()
}

func (s *RealNameContactDataProductContacts) GetExtensions() map[string]interface{} {
	return s.Extensions
}

func (s *RealNameContactDataProductContacts) GetProductId() *string {
	return s.ProductId
}

func (s *RealNameContactDataProductContacts) GetSuffix() *string {
	return s.Suffix
}

func (s *RealNameContactDataProductContacts) SetExtensions(v map[string]interface{}) *RealNameContactDataProductContacts {
	s.Extensions = v
	return s
}

func (s *RealNameContactDataProductContacts) SetProductId(v string) *RealNameContactDataProductContacts {
	s.ProductId = &v
	return s
}

func (s *RealNameContactDataProductContacts) SetSuffix(v string) *RealNameContactDataProductContacts {
	s.Suffix = &v
	return s
}

func (s *RealNameContactDataProductContacts) Validate() error {
	return dara.Validate(s)
}

type RealNameContactDataRealNameCredentials struct {
	// The standard Base64 content of the original file bytes, encoded in a single line.
	//
	// This parameter is required.
	//
	// example:
	//
	// iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+aR2kAAAAASUVORK5CYII=
	CredentialsFileContent *string `json:"CredentialsFileContent,omitempty" xml:"CredentialsFileContent,omitempty"`
	// The file name of the material, including the file name extension. This parameter is optional if the original material has no name.
	//
	// example:
	//
	// business-license.png
	CredentialsFileName *string `json:"CredentialsFileName,omitempty" xml:"CredentialsFileName,omitempty"`
	// The certificate number. This parameter is optional for SQB and QT, but required for other types.
	//
	// example:
	//
	// 91330000**********
	CredentialsNo *string `json:"CredentialsNo,omitempty" xml:"CredentialsNo,omitempty"`
	// The code of the original certificate type, validated against the types supported by the common module.
	//
	// This parameter is required.
	//
	// example:
	//
	// YYZZ
	CredentialsType *string `json:"CredentialsType,omitempty" xml:"CredentialsType,omitempty"`
	// The existing certificate purpose for the current material. For registration, you can pass SUBJECT, CONTACT, or SUPPLEMENT. This parameter is optional if missing.
	//
	// example:
	//
	// SUBJECT
	RealNameRole *string `json:"RealNameRole,omitempty" xml:"RealNameRole,omitempty"`
}

func (s RealNameContactDataRealNameCredentials) String() string {
	return dara.Prettify(s)
}

func (s RealNameContactDataRealNameCredentials) GoString() string {
	return s.String()
}

func (s *RealNameContactDataRealNameCredentials) GetCredentialsFileContent() *string {
	return s.CredentialsFileContent
}

func (s *RealNameContactDataRealNameCredentials) GetCredentialsFileName() *string {
	return s.CredentialsFileName
}

func (s *RealNameContactDataRealNameCredentials) GetCredentialsNo() *string {
	return s.CredentialsNo
}

func (s *RealNameContactDataRealNameCredentials) GetCredentialsType() *string {
	return s.CredentialsType
}

func (s *RealNameContactDataRealNameCredentials) GetRealNameRole() *string {
	return s.RealNameRole
}

func (s *RealNameContactDataRealNameCredentials) SetCredentialsFileContent(v string) *RealNameContactDataRealNameCredentials {
	s.CredentialsFileContent = &v
	return s
}

func (s *RealNameContactDataRealNameCredentials) SetCredentialsFileName(v string) *RealNameContactDataRealNameCredentials {
	s.CredentialsFileName = &v
	return s
}

func (s *RealNameContactDataRealNameCredentials) SetCredentialsNo(v string) *RealNameContactDataRealNameCredentials {
	s.CredentialsNo = &v
	return s
}

func (s *RealNameContactDataRealNameCredentials) SetCredentialsType(v string) *RealNameContactDataRealNameCredentials {
	s.CredentialsType = &v
	return s
}

func (s *RealNameContactDataRealNameCredentials) SetRealNameRole(v string) *RealNameContactDataRealNameCredentials {
	s.RealNameRole = &v
	return s
}

func (s *RealNameContactDataRealNameCredentials) Validate() error {
	return dara.Validate(s)
}

type RealNameContactDataRealNameEvidence struct {
	// The real-name verification results for each audit target, passed as a JSON array.
	//
	// This parameter is required.
	Results []*RealNameContactDataRealNameEvidenceResults `json:"Results,omitempty" xml:"Results,omitempty" type:"Repeated"`
	// The status of the entire set of real-name verification results, which uses the status values of Basic.
	//
	// This parameter is required.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s RealNameContactDataRealNameEvidence) String() string {
	return dara.Prettify(s)
}

func (s RealNameContactDataRealNameEvidence) GoString() string {
	return s.String()
}

func (s *RealNameContactDataRealNameEvidence) GetResults() []*RealNameContactDataRealNameEvidenceResults {
	return s.Results
}

func (s *RealNameContactDataRealNameEvidence) GetStatus() *string {
	return s.Status
}

func (s *RealNameContactDataRealNameEvidence) SetResults(v []*RealNameContactDataRealNameEvidenceResults) *RealNameContactDataRealNameEvidence {
	s.Results = v
	return s
}

func (s *RealNameContactDataRealNameEvidence) SetStatus(v string) *RealNameContactDataRealNameEvidence {
	s.Status = &v
	return s
}

func (s *RealNameContactDataRealNameEvidence) Validate() error {
	if s.Results != nil {
		for _, item := range s.Results {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type RealNameContactDataRealNameEvidenceResults struct {
	// The actual audit channel. Available successful results must include the channel.
	//
	// example:
	//
	// cn
	AuditInterface *string `json:"AuditInterface,omitempty" xml:"AuditInterface,omitempty"`
	// The failure category of the original audit result.
	//
	// example:
	//
	// RealNameVerificationFailed
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The security failure description of the original audit result.
	//
	// example:
	//
	// Real-name verification failed
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The IANA ID of the registrar, keeping the actual value.
	//
	// example:
	//
	// 1599
	IanaId *int32 `json:"IanaId,omitempty" xml:"IanaId,omitempty"`
	// The registry contact ID of the successful result.
	//
	// example:
	//
	// EXAMPLE-REGISTRANT
	RegistrantId *string `json:"RegistrantId,omitempty" xml:"RegistrantId,omitempty"`
	// The initial audit status, which uses the Basic result.
	//
	// example:
	//
	// SUCCESS
	RegistrarAuditStatus *string `json:"RegistrarAuditStatus,omitempty" xml:"RegistrarAuditStatus,omitempty"`
	// The registry to which the real-name verification result applies, such as cnnic and cnnic_intl.
	//
	// example:
	//
	// cnnic
	Registry *string `json:"Registry,omitempty" xml:"Registry,omitempty"`
	// The identifier of the actual audit result. This parameter is optional if the result is not generated or is missing historically.
	//
	// example:
	//
	// 123456789
	ResultId *string `json:"ResultId,omitempty" xml:"ResultId,omitempty"`
	// The real-name verification code of the successful result.
	//
	// example:
	//
	// EXAMPLE-RNVC
	Rnvc *string `json:"Rnvc,omitempty" xml:"Rnvc,omitempty"`
	// The actual audit stage of the audit target.
	//
	// example:
	//
	// COMPLETED
	Stage *string `json:"Stage,omitempty" xml:"Stage,omitempty"`
	// The result status of the audit target, which uses the status values of Basic.
	//
	// This parameter is required.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The vendor contact ID of the successful result.
	//
	// example:
	//
	// 12345678
	VspContactId *string `json:"VspContactId,omitempty" xml:"VspContactId,omitempty"`
}

func (s RealNameContactDataRealNameEvidenceResults) String() string {
	return dara.Prettify(s)
}

func (s RealNameContactDataRealNameEvidenceResults) GoString() string {
	return s.String()
}

func (s *RealNameContactDataRealNameEvidenceResults) GetAuditInterface() *string {
	return s.AuditInterface
}

func (s *RealNameContactDataRealNameEvidenceResults) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *RealNameContactDataRealNameEvidenceResults) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *RealNameContactDataRealNameEvidenceResults) GetIanaId() *int32 {
	return s.IanaId
}

func (s *RealNameContactDataRealNameEvidenceResults) GetRegistrantId() *string {
	return s.RegistrantId
}

func (s *RealNameContactDataRealNameEvidenceResults) GetRegistrarAuditStatus() *string {
	return s.RegistrarAuditStatus
}

func (s *RealNameContactDataRealNameEvidenceResults) GetRegistry() *string {
	return s.Registry
}

func (s *RealNameContactDataRealNameEvidenceResults) GetResultId() *string {
	return s.ResultId
}

func (s *RealNameContactDataRealNameEvidenceResults) GetRnvc() *string {
	return s.Rnvc
}

func (s *RealNameContactDataRealNameEvidenceResults) GetStage() *string {
	return s.Stage
}

func (s *RealNameContactDataRealNameEvidenceResults) GetStatus() *string {
	return s.Status
}

func (s *RealNameContactDataRealNameEvidenceResults) GetVspContactId() *string {
	return s.VspContactId
}

func (s *RealNameContactDataRealNameEvidenceResults) SetAuditInterface(v string) *RealNameContactDataRealNameEvidenceResults {
	s.AuditInterface = &v
	return s
}

func (s *RealNameContactDataRealNameEvidenceResults) SetErrorCode(v string) *RealNameContactDataRealNameEvidenceResults {
	s.ErrorCode = &v
	return s
}

func (s *RealNameContactDataRealNameEvidenceResults) SetErrorMessage(v string) *RealNameContactDataRealNameEvidenceResults {
	s.ErrorMessage = &v
	return s
}

func (s *RealNameContactDataRealNameEvidenceResults) SetIanaId(v int32) *RealNameContactDataRealNameEvidenceResults {
	s.IanaId = &v
	return s
}

func (s *RealNameContactDataRealNameEvidenceResults) SetRegistrantId(v string) *RealNameContactDataRealNameEvidenceResults {
	s.RegistrantId = &v
	return s
}

func (s *RealNameContactDataRealNameEvidenceResults) SetRegistrarAuditStatus(v string) *RealNameContactDataRealNameEvidenceResults {
	s.RegistrarAuditStatus = &v
	return s
}

func (s *RealNameContactDataRealNameEvidenceResults) SetRegistry(v string) *RealNameContactDataRealNameEvidenceResults {
	s.Registry = &v
	return s
}

func (s *RealNameContactDataRealNameEvidenceResults) SetResultId(v string) *RealNameContactDataRealNameEvidenceResults {
	s.ResultId = &v
	return s
}

func (s *RealNameContactDataRealNameEvidenceResults) SetRnvc(v string) *RealNameContactDataRealNameEvidenceResults {
	s.Rnvc = &v
	return s
}

func (s *RealNameContactDataRealNameEvidenceResults) SetStage(v string) *RealNameContactDataRealNameEvidenceResults {
	s.Stage = &v
	return s
}

func (s *RealNameContactDataRealNameEvidenceResults) SetStatus(v string) *RealNameContactDataRealNameEvidenceResults {
	s.Status = &v
	return s
}

func (s *RealNameContactDataRealNameEvidenceResults) SetVspContactId(v string) *RealNameContactDataRealNameEvidenceResults {
	s.VspContactId = &v
	return s
}

func (s *RealNameContactDataRealNameEvidenceResults) Validate() error {
	return dara.Validate(s)
}
