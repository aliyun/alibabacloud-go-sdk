// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAtiRegistrantRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCc(v string) *UpdateAtiRegistrantRequest
	GetCc() *string
	SetCity(v string) *UpdateAtiRegistrantRequest
	GetCity() *string
	SetClientToken(v string) *UpdateAtiRegistrantRequest
	GetClientToken() *string
	SetDocumentCode(v string) *UpdateAtiRegistrantRequest
	GetDocumentCode() *string
	SetDocumentImage(v string) *UpdateAtiRegistrantRequest
	GetDocumentImage() *string
	SetDocumentType(v string) *UpdateAtiRegistrantRequest
	GetDocumentType() *string
	SetEmail(v string) *UpdateAtiRegistrantRequest
	GetEmail() *string
	SetName(v string) *UpdateAtiRegistrantRequest
	GetName() *string
	SetPhone(v string) *UpdateAtiRegistrantRequest
	GetPhone() *string
	SetRegistrantId(v string) *UpdateAtiRegistrantRequest
	GetRegistrantId() *string
	SetState(v string) *UpdateAtiRegistrantRequest
	GetState() *string
	SetStreet(v string) *UpdateAtiRegistrantRequest
	GetStreet() *string
}

type UpdateAtiRegistrantRequest struct {
	// The country.
	//
	// example:
	//
	// China
	Cc *string `json:"Cc,omitempty" xml:"Cc,omitempty"`
	// The city.
	//
	// example:
	//
	// Hangzhou
	City *string `json:"City,omitempty" xml:"City,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the token, but you must make sure that the token is unique among different requests. The token can contain only ASCII characters and cannot exceed 64 characters in length.
	//
	// If you do not specify this parameter, the system automatically uses the RequestId of the API request as the client token. The RequestId of each API request may be different.
	//
	// example:
	//
	// eyJhbGciOiJIUzI1NiIsInR5cC.....
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The identity document number of the registrant. The number cannot exceed 50 characters in length.
	//
	// example:
	//
	// 11011239900307663x
	DocumentCode *string `json:"DocumentCode,omitempty" xml:"DocumentCode,omitempty"`
	// The Base64-encoded image of the identity document of the registrant. The original file size must be 50 KB to 3 MB.
	//
	// example:
	//
	// Identity document image
	DocumentImage *string `json:"DocumentImage,omitempty" xml:"DocumentImage,omitempty"`
	// The type of the identity document of the registrant. For more information, see the appendix for identity document types.
	//
	// example:
	//
	// SFZ
	DocumentType *string `json:"DocumentType,omitempty" xml:"DocumentType,omitempty"`
	// The email address. The email address cannot exceed 300 characters in length.
	//
	// example:
	//
	// example@example.com
	Email *string `json:"Email,omitempty" xml:"Email,omitempty"`
	// The name of the registrant. The name cannot exceed 255 characters in length.
	//
	// example:
	//
	// John Doe
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The phone number of the registrant. The phone number cannot exceed 128 characters in length. If the country is China, the area code for non-mobile phone numbers must match the city.
	//
	// example:
	//
	// 13112345678
	Phone *string `json:"Phone,omitempty" xml:"Phone,omitempty"`
	// The ID of the real-name registrant.
	//
	// example:
	//
	// 2072277378616354816
	RegistrantId *string `json:"RegistrantId,omitempty" xml:"RegistrantId,omitempty"`
	// The state.
	//
	// example:
	//
	// Zhejiang Province
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// The street.
	//
	// example:
	//
	// XX District, XX Street
	Street *string `json:"Street,omitempty" xml:"Street,omitempty"`
}

func (s UpdateAtiRegistrantRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAtiRegistrantRequest) GoString() string {
	return s.String()
}

func (s *UpdateAtiRegistrantRequest) GetCc() *string {
	return s.Cc
}

func (s *UpdateAtiRegistrantRequest) GetCity() *string {
	return s.City
}

func (s *UpdateAtiRegistrantRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateAtiRegistrantRequest) GetDocumentCode() *string {
	return s.DocumentCode
}

func (s *UpdateAtiRegistrantRequest) GetDocumentImage() *string {
	return s.DocumentImage
}

func (s *UpdateAtiRegistrantRequest) GetDocumentType() *string {
	return s.DocumentType
}

func (s *UpdateAtiRegistrantRequest) GetEmail() *string {
	return s.Email
}

func (s *UpdateAtiRegistrantRequest) GetName() *string {
	return s.Name
}

func (s *UpdateAtiRegistrantRequest) GetPhone() *string {
	return s.Phone
}

func (s *UpdateAtiRegistrantRequest) GetRegistrantId() *string {
	return s.RegistrantId
}

func (s *UpdateAtiRegistrantRequest) GetState() *string {
	return s.State
}

func (s *UpdateAtiRegistrantRequest) GetStreet() *string {
	return s.Street
}

func (s *UpdateAtiRegistrantRequest) SetCc(v string) *UpdateAtiRegistrantRequest {
	s.Cc = &v
	return s
}

func (s *UpdateAtiRegistrantRequest) SetCity(v string) *UpdateAtiRegistrantRequest {
	s.City = &v
	return s
}

func (s *UpdateAtiRegistrantRequest) SetClientToken(v string) *UpdateAtiRegistrantRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateAtiRegistrantRequest) SetDocumentCode(v string) *UpdateAtiRegistrantRequest {
	s.DocumentCode = &v
	return s
}

func (s *UpdateAtiRegistrantRequest) SetDocumentImage(v string) *UpdateAtiRegistrantRequest {
	s.DocumentImage = &v
	return s
}

func (s *UpdateAtiRegistrantRequest) SetDocumentType(v string) *UpdateAtiRegistrantRequest {
	s.DocumentType = &v
	return s
}

func (s *UpdateAtiRegistrantRequest) SetEmail(v string) *UpdateAtiRegistrantRequest {
	s.Email = &v
	return s
}

func (s *UpdateAtiRegistrantRequest) SetName(v string) *UpdateAtiRegistrantRequest {
	s.Name = &v
	return s
}

func (s *UpdateAtiRegistrantRequest) SetPhone(v string) *UpdateAtiRegistrantRequest {
	s.Phone = &v
	return s
}

func (s *UpdateAtiRegistrantRequest) SetRegistrantId(v string) *UpdateAtiRegistrantRequest {
	s.RegistrantId = &v
	return s
}

func (s *UpdateAtiRegistrantRequest) SetState(v string) *UpdateAtiRegistrantRequest {
	s.State = &v
	return s
}

func (s *UpdateAtiRegistrantRequest) SetStreet(v string) *UpdateAtiRegistrantRequest {
	s.Street = &v
	return s
}

func (s *UpdateAtiRegistrantRequest) Validate() error {
	return dara.Validate(s)
}
