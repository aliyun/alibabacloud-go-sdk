// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAtiRegistrantRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCc(v string) *CreateAtiRegistrantRequest
	GetCc() *string
	SetCity(v string) *CreateAtiRegistrantRequest
	GetCity() *string
	SetClientToken(v string) *CreateAtiRegistrantRequest
	GetClientToken() *string
	SetDocumentCode(v string) *CreateAtiRegistrantRequest
	GetDocumentCode() *string
	SetDocumentImage(v string) *CreateAtiRegistrantRequest
	GetDocumentImage() *string
	SetDocumentType(v string) *CreateAtiRegistrantRequest
	GetDocumentType() *string
	SetEmail(v string) *CreateAtiRegistrantRequest
	GetEmail() *string
	SetName(v string) *CreateAtiRegistrantRequest
	GetName() *string
	SetPhone(v string) *CreateAtiRegistrantRequest
	GetPhone() *string
	SetState(v string) *CreateAtiRegistrantRequest
	GetState() *string
	SetStreet(v string) *CreateAtiRegistrantRequest
	GetStreet() *string
}

type CreateAtiRegistrantRequest struct {
	// The country or region to which the registrant belongs. Specify a two-letter country or region code based on GB/T 2659.1-2022.
	//
	// This parameter is required.
	//
	// example:
	//
	// China
	Cc *string `json:"Cc,omitempty" xml:"Cc,omitempty"`
	// The city where the registrant is located. The city name can be up to 255 characters in length. If the country is China, the city name must comply with GB/T 2260-2007.
	//
	// This parameter is required.
	//
	// example:
	//
	// Hangzhou
	City *string `json:"City,omitempty" xml:"City,omitempty"`
	// Ensures the idempotence of the request. Generate a unique value from your client to ensure that the value is unique across different requests. ClientToken supports only ASCII characters and can be up to 64 characters in length.
	//
	// > If you do not specify this parameter, the system automatically uses the RequestId of the API request as the ClientToken. The RequestId of each API request may vary.
	//
	// example:
	//
	// eyJhbGciOiJIUzI1NiIsInR5cC.....
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The identity document number of the registrant. The number can be up to 50 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// 110123456789122341
	DocumentCode *string `json:"DocumentCode,omitempty" xml:"DocumentCode,omitempty"`
	// The Base64-encoded image of the identity document of the registrant. The original file size must be 50 KB to 3 MB.
	//
	// This parameter is required.
	//
	// example:
	//
	// Identity document image
	DocumentImage *string `json:"DocumentImage,omitempty" xml:"DocumentImage,omitempty"`
	// The type of the identity document of the registrant.
	//
	// | Field | Description |
	//
	// | --- | --- |
	//
	// | SFZ | Resident Identity Card |
	//
	// | HZ | Passport |
	//
	// | ORG | Organization Code Certificate |
	//
	// | YYZZ | Business License |
	//
	// | BDDM | Military Unit Code |
	//
	// | CHNSHXYD | Unified Social Credit Code Certificate of the People\"s Republic of China |
	//
	// | GAJMTX | Mainland Travel Permit for Hong Kong and Macao Residents |
	//
	// | GAJZZ | Residence Permit for Hong Kong and Macao Residents |
	//
	// | GATLYCZD | Approval and Registration Certificate for Resident Representative Offices of Tourism Departments in Hong Kong, Macao, and Taiwan Regions |
	//
	// | GAXWZNDJ | Registration Certificate for Resident Journalist Offices of Hong Kong and Macao News Agencies in the Mainland |
	//
	// | GZJGZY | Notary Public Practice Certificate |
	//
	// | JDDWFW | License for Paid External Services of Military Units |
	//
	// | JGZ | Military Officer Certificate |
	//
	// | JJHFR | Registration Certificate for Foundation Legal Persons |
	//
	// | LSZY | Law Firm Practice License |
	//
	// | MBFQY | Registration Certificate for Private Non-Enterprise Units |
	//
	// | MBXXBX | School Running License for Private Schools |
	//
	// | NCJTJJZZ | Registration Certificate for Rural Collective Economic Organizations |
	//
	// | QTTYDM | Other - Unified Social Credit Code |
	//
	// | SFJD | Judicial Appraisal License |
	//
	// | SHTTFR | Registration Certificate for Social Group Legal Persons |
	//
	// | SHFWJG | Registration Certificate for Social Service Agencies |
	//
	// | SYDWFR | Legal Person Certificate for Public Institutions |
	//
	// | TYDM | Unified Social Credit Code Certificate |
	//
	// | YLJGZY | Medical Institution Practice License |
	//
	// | ZCWYHDJZ | Registration Certificate for Arbitration Commissions |
	//
	// | ZJCS | Registration Certificate for Religious Activity Venues |
	//
	// | BJWSXX | School Running License for Children\"s Schools of Foreign Diplomatic Missions in Beijing |
	//
	// | JWJG | Certificate of Overseas Institution |
	//
	// | JWFZFDBJ | Registration Certificate for Representative Offices of Overseas Non-Governmental Organizations |
	//
	// | WGCZJG | Registration Certificate for Resident Representative Offices of Foreign Enterprises |
	//
	// | WGZHWH | Registration Certificate for Foreign Cultural Centers in China |
	//
	// | WGZHXWJG | Certificate for Foreign News Agencies in China |
	//
	// | WJLSFZ | Foreign Permanent Resident ID Card |
	//
	// | WLCZJG | Approval and Registration Certificate for Resident Representative Offices of Foreign Government Tourism Departments |
	//
	// | QT | Other |
	//
	// This parameter is required.
	//
	// example:
	//
	// SFZ
	DocumentType *string `json:"DocumentType,omitempty" xml:"DocumentType,omitempty"`
	// The email address. The email address can be up to 300 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// example@example.com
	Email *string `json:"Email,omitempty" xml:"Email,omitempty"`
	// The name of the registrant. The name can be up to 255 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// John Doe
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The contact phone number of the registrant. The phone number can be up to 128 characters in length. If the country is China, the area code for non-mobile phone numbers must match the city.
	//
	// This parameter is required.
	//
	// example:
	//
	// 13112345678
	Phone *string `json:"Phone,omitempty" xml:"Phone,omitempty"`
	// The province where the registrant is located. The province name can be up to 255 characters in length. If the country is China, the province name must comply with GB/T 2260-2007.
	//
	// This parameter is required.
	//
	// example:
	//
	// Zhejiang
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// The street address of the registrant. The address can be up to 255 characters in length.
	//
	// example:
	//
	// XX District, XX Street
	Street *string `json:"Street,omitempty" xml:"Street,omitempty"`
}

func (s CreateAtiRegistrantRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAtiRegistrantRequest) GoString() string {
	return s.String()
}

func (s *CreateAtiRegistrantRequest) GetCc() *string {
	return s.Cc
}

func (s *CreateAtiRegistrantRequest) GetCity() *string {
	return s.City
}

func (s *CreateAtiRegistrantRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateAtiRegistrantRequest) GetDocumentCode() *string {
	return s.DocumentCode
}

func (s *CreateAtiRegistrantRequest) GetDocumentImage() *string {
	return s.DocumentImage
}

func (s *CreateAtiRegistrantRequest) GetDocumentType() *string {
	return s.DocumentType
}

func (s *CreateAtiRegistrantRequest) GetEmail() *string {
	return s.Email
}

func (s *CreateAtiRegistrantRequest) GetName() *string {
	return s.Name
}

func (s *CreateAtiRegistrantRequest) GetPhone() *string {
	return s.Phone
}

func (s *CreateAtiRegistrantRequest) GetState() *string {
	return s.State
}

func (s *CreateAtiRegistrantRequest) GetStreet() *string {
	return s.Street
}

func (s *CreateAtiRegistrantRequest) SetCc(v string) *CreateAtiRegistrantRequest {
	s.Cc = &v
	return s
}

func (s *CreateAtiRegistrantRequest) SetCity(v string) *CreateAtiRegistrantRequest {
	s.City = &v
	return s
}

func (s *CreateAtiRegistrantRequest) SetClientToken(v string) *CreateAtiRegistrantRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateAtiRegistrantRequest) SetDocumentCode(v string) *CreateAtiRegistrantRequest {
	s.DocumentCode = &v
	return s
}

func (s *CreateAtiRegistrantRequest) SetDocumentImage(v string) *CreateAtiRegistrantRequest {
	s.DocumentImage = &v
	return s
}

func (s *CreateAtiRegistrantRequest) SetDocumentType(v string) *CreateAtiRegistrantRequest {
	s.DocumentType = &v
	return s
}

func (s *CreateAtiRegistrantRequest) SetEmail(v string) *CreateAtiRegistrantRequest {
	s.Email = &v
	return s
}

func (s *CreateAtiRegistrantRequest) SetName(v string) *CreateAtiRegistrantRequest {
	s.Name = &v
	return s
}

func (s *CreateAtiRegistrantRequest) SetPhone(v string) *CreateAtiRegistrantRequest {
	s.Phone = &v
	return s
}

func (s *CreateAtiRegistrantRequest) SetState(v string) *CreateAtiRegistrantRequest {
	s.State = &v
	return s
}

func (s *CreateAtiRegistrantRequest) SetStreet(v string) *CreateAtiRegistrantRequest {
	s.Street = &v
	return s
}

func (s *CreateAtiRegistrantRequest) Validate() error {
	return dara.Validate(s)
}
