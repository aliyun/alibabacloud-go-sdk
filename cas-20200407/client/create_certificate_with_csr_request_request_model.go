// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCertificateWithCsrRequestRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCsr(v string) *CreateCertificateWithCsrRequestRequest
	GetCsr() *string
	SetEmail(v string) *CreateCertificateWithCsrRequestRequest
	GetEmail() *string
	SetPhone(v string) *CreateCertificateWithCsrRequestRequest
	GetPhone() *string
	SetProductCode(v string) *CreateCertificateWithCsrRequestRequest
	GetProductCode() *string
	SetTags(v []*CreateCertificateWithCsrRequestRequestTags) *CreateCertificateWithCsrRequestRequest
	GetTags() []*CreateCertificateWithCsrRequestRequestTags
	SetUsername(v string) *CreateCertificateWithCsrRequestRequest
	GetUsername() *string
	SetValidateType(v string) *CreateCertificateWithCsrRequestRequest
	GetValidateType() *string
}

type CreateCertificateWithCsrRequestRequest struct {
	// The content of the existing CSR file.
	//
	// The key type of the CSR file must be RSA or ECC. If the RSA algorithm is used, the key length must be greater than or equal to 2048 bits. For more information about how to create a CSR file, see [How to create a CSR file](https://help.aliyun.com/document_detail/42218.html).  <props="china">You can also create a CSR in the [Certificate Management Service console](https://yundunnext.console.aliyun.com/?&p=cas). For more information, see [Create a CSR](https://help.aliyun.com/document_detail/313297.html).
	//
	// A CSR is digital certificate signing request file that contains your server and company information. When you apply for digital certificate, you must submit the CSR file to the CA for review. After the CA signs the CSR file with the private key of the root certificate, digital certificate public key file (the SSL certificate issued to you) is generated.
	//
	// > The **CN*	- field in the CSR specifies the domain name bound to the certificate.
	//
	// This parameter is required.
	//
	// example:
	//
	// -----BEGIN CERTIFICATE REQUEST----- ...... -----END CERTIFICATE REQUEST-----
	Csr *string `json:"Csr,omitempty" xml:"Csr,omitempty"`
	// The email address of the contact for the application.
	//
	// This parameter is required.
	//
	// example:
	//
	// username@example.com
	Email *string `json:"Email,omitempty" xml:"Email,omitempty"`
	// The mobile phone number of the contact for the application.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1390000****
	Phone *string `json:"Phone,omitempty" xml:"Phone,omitempty"`
	// The certificate specification for which you want to apply. Valid values:
	//
	// - **digicert-free-1-free*	- (default): a 3-month free DV certificate for individual testing. Available only on the China site.
	//
	// - **symantec-free-1-free**: a 12-month pro DV certificate for individual testing. Available only on the China site.
	//
	// - **symantec-dv-1-starter**: a DigiCert DV wildcard certificate.
	//
	// - **geotrust-dv-1-starter**: a GeoTrust DV single-domain certificate.
	//
	// - **geotrust-dv-w-starter**: a GeoTrust DV wildcard certificate.
	//
	// - **globalsign-dv-1-personal**: a GlobalSign DV single-domain certificate.
	//
	// - **globalsign-dv-w-advanced**: a GlobalSign DV wildcard certificate.
	//
	// example:
	//
	// digicert-free-1-free
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// The list of tags.
	Tags []*CreateCertificateWithCsrRequestRequestTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The name of the contact for the application.
	//
	// This parameter is required.
	//
	// example:
	//
	// Tom
	Username *string `json:"Username,omitempty" xml:"Username,omitempty"`
	// The validation method for domain name ownership. Valid values:
	//
	// - **DNS**: DNS validation. You can validate the ownership of the domain name by adding a TXT DNS record for the domain name on the DNS management platform. You must have the management permissions on DNS resolution to complete the validation.
	//
	// - **FILE**: file validation. You can validate the ownership of the domain name by creating a specified file on the domain name server. You must have the administrator permissions on the domain name server to complete the validation.
	//
	// For more information about the two validation methods, see [How do I configure domain name ownership validation?](https://help.aliyun.com/document_detail/48016.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// DNS
	ValidateType *string `json:"ValidateType,omitempty" xml:"ValidateType,omitempty"`
}

func (s CreateCertificateWithCsrRequestRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCertificateWithCsrRequestRequest) GoString() string {
	return s.String()
}

func (s *CreateCertificateWithCsrRequestRequest) GetCsr() *string {
	return s.Csr
}

func (s *CreateCertificateWithCsrRequestRequest) GetEmail() *string {
	return s.Email
}

func (s *CreateCertificateWithCsrRequestRequest) GetPhone() *string {
	return s.Phone
}

func (s *CreateCertificateWithCsrRequestRequest) GetProductCode() *string {
	return s.ProductCode
}

func (s *CreateCertificateWithCsrRequestRequest) GetTags() []*CreateCertificateWithCsrRequestRequestTags {
	return s.Tags
}

func (s *CreateCertificateWithCsrRequestRequest) GetUsername() *string {
	return s.Username
}

func (s *CreateCertificateWithCsrRequestRequest) GetValidateType() *string {
	return s.ValidateType
}

func (s *CreateCertificateWithCsrRequestRequest) SetCsr(v string) *CreateCertificateWithCsrRequestRequest {
	s.Csr = &v
	return s
}

func (s *CreateCertificateWithCsrRequestRequest) SetEmail(v string) *CreateCertificateWithCsrRequestRequest {
	s.Email = &v
	return s
}

func (s *CreateCertificateWithCsrRequestRequest) SetPhone(v string) *CreateCertificateWithCsrRequestRequest {
	s.Phone = &v
	return s
}

func (s *CreateCertificateWithCsrRequestRequest) SetProductCode(v string) *CreateCertificateWithCsrRequestRequest {
	s.ProductCode = &v
	return s
}

func (s *CreateCertificateWithCsrRequestRequest) SetTags(v []*CreateCertificateWithCsrRequestRequestTags) *CreateCertificateWithCsrRequestRequest {
	s.Tags = v
	return s
}

func (s *CreateCertificateWithCsrRequestRequest) SetUsername(v string) *CreateCertificateWithCsrRequestRequest {
	s.Username = &v
	return s
}

func (s *CreateCertificateWithCsrRequestRequest) SetValidateType(v string) *CreateCertificateWithCsrRequestRequest {
	s.ValidateType = &v
	return s
}

func (s *CreateCertificateWithCsrRequestRequest) Validate() error {
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateCertificateWithCsrRequestRequestTags struct {
	// The tag key.
	//
	// example:
	//
	// database
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// 1
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateCertificateWithCsrRequestRequestTags) String() string {
	return dara.Prettify(s)
}

func (s CreateCertificateWithCsrRequestRequestTags) GoString() string {
	return s.String()
}

func (s *CreateCertificateWithCsrRequestRequestTags) GetKey() *string {
	return s.Key
}

func (s *CreateCertificateWithCsrRequestRequestTags) GetValue() *string {
	return s.Value
}

func (s *CreateCertificateWithCsrRequestRequestTags) SetKey(v string) *CreateCertificateWithCsrRequestRequestTags {
	s.Key = &v
	return s
}

func (s *CreateCertificateWithCsrRequestRequestTags) SetValue(v string) *CreateCertificateWithCsrRequestRequestTags {
	s.Value = &v
	return s
}

func (s *CreateCertificateWithCsrRequestRequestTags) Validate() error {
	return dara.Validate(s)
}
