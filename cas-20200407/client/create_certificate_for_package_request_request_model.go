// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCertificateForPackageRequestRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCompanyName(v string) *CreateCertificateForPackageRequestRequest
	GetCompanyName() *string
	SetCsr(v string) *CreateCertificateForPackageRequestRequest
	GetCsr() *string
	SetDomain(v string) *CreateCertificateForPackageRequestRequest
	GetDomain() *string
	SetEmail(v string) *CreateCertificateForPackageRequestRequest
	GetEmail() *string
	SetPhone(v string) *CreateCertificateForPackageRequestRequest
	GetPhone() *string
	SetProductCode(v string) *CreateCertificateForPackageRequestRequest
	GetProductCode() *string
	SetTags(v []*CreateCertificateForPackageRequestRequestTags) *CreateCertificateForPackageRequestRequest
	GetTags() []*CreateCertificateForPackageRequestRequestTags
	SetUsername(v string) *CreateCertificateForPackageRequestRequest
	GetUsername() *string
	SetValidateType(v string) *CreateCertificateForPackageRequestRequest
	GetValidateType() *string
}

type CreateCertificateForPackageRequestRequest struct {
	// The name of the company that applies for the certificate.
	//
	// > This parameter applies only to OV certificates. When you apply for an OV certificate, you must first add the company information in the **Information Management*	- module of the [Certificate Management Service console](https://yundun.console.aliyun.com/?p=cas#/). For more information, see [Manage company information](https://help.aliyun.com/document_detail/198289.html). When you apply for a DV certificate, you do not need to add company information.
	//
	// When you apply for an OV certificate, if you specify the company name here, the corresponding company information in the **Information Management*	- module is used. If you do not specify this parameter, the latest company information added in the **Information Management*	- module is used.
	//
	// example:
	//
	// Example Company
	CompanyName *string `json:"CompanyName,omitempty" xml:"CompanyName,omitempty"`
	// The content of the certificate signing request (CSR) file that you manually generated for the domain name by using OpenSSL or Keytool. The key type of the CSR file must be RSA or ECC, and the key length of the RSA algorithm must be greater than or equal to 2048 bits. For more information about how to create a CSR file, see [Create a CSR](https://help.aliyun.com/document_detail/313297.html). If you do not specify this parameter, Certificate Management Service automatically creates a CSR for you.
	//
	// A CSR is a certificate signing request file that contains your server and company information. When you apply for a certificate, you must submit the CSR file to the certificate authority (CA) for review. After the CA signs the CSR file by using the private key of the root certificate, a certificate public key file (the SSL certificate issued to you) is generated.
	//
	// 	Notice:
	//
	// The **CN*	- field in the CSR indicates the domain name bound to the certificate. This field is required when you specify the CSR parameter.
	//
	// example:
	//
	// -----BEGIN CERTIFICATE REQUEST----- ...... -----END CERTIFICATE REQUEST-----
	Csr *string `json:"Csr,omitempty" xml:"Csr,omitempty"`
	// The domain name to be bound to the certificate. Requirements:
	//
	// - You can specify a single domain name or a wildcard domain name, such as `*.aliyundoc.com`.
	//
	// - You can specify multiple domain names. Separate multiple domain names with commas (,). You can specify up to five domain names.
	//
	// - If you specify multiple domain names, all the domain names must be single domain names or wildcard domain names. You cannot specify both single domain names and wildcard domain names at the same time.
	//
	// 	Notice:
	//
	// If you bind multiple domain names to the certificate, this parameter is required. This parameter and the **Csr*	- parameter cannot be left empty at the same time. If you specify both this parameter and the **Csr*	- parameter, the value of the **CN*	- field in the **Csr*	- parameter is used as the domain name bound to the certificate.
	//
	// example:
	//
	// aliyundoc.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The email address of the contact for the application. After the CA receives your certificate application, the CA sends a certificate application verification email to this email address. You must log on to the email account, check the email, and complete the verification as prompted in the email.
	//
	// If you do not specify this parameter, the latest contact information added in the **Information Management*	- module is used. For more information about how to add a contact in the **Information Management*	- module, see [Manage contacts](https://help.aliyun.com/document_detail/198262.html).
	//
	// example:
	//
	// username@example.com
	Email *string `json:"Email,omitempty" xml:"Email,omitempty"`
	// The mobile phone number of the contact for the application. The CA staff may contact you at this phone number to verify your certificate application information.
	//
	// If you do not specify this parameter, the latest contact information added in the **Information Management*	- module is used. For more information about how to add a contact in the **Information Management*	- module, see [Manage contacts](https://help.aliyun.com/document_detail/198262.html).
	//
	// example:
	//
	// 1390000****
	Phone *string `json:"Phone,omitempty" xml:"Phone,omitempty"`
	// The specifications of the certificate for which you want to apply. Valid values:
	//
	// - **digicert-free-1-free*	- (default): a 3-month personal test certificate (free edition). Available only on the China site.
	//
	// - **symantec-free-1-free**: a 12-month personal test certificate (pro). Available only on the China site.
	//
	// - **symantec-dv-1-starter**: a DigiCert DV wildcard certificate.
	//
	// - **symantec-ov-1-personal**: a DigiCert OV single-domain certificate.
	//
	// - **symantec-ov-w-personal**: a DigiCert OV wildcard certificate.
	//
	// - **geotrust-dv-1-starter**: a GeoTrust DV single-domain certificate.
	//
	// - **geotrust-dv-w-starter**: a GeoTrust DV wildcard certificate.
	//
	// - **geotrust-ov-1-personal**: a GeoTrust OV single-domain certificate.
	//
	// - **geotrust-ov-w-personal**: a GeoTrust OV wildcard certificate.
	//
	// - **globalsign-dv-1-personal**: a GlobalSign DV single-domain certificate.
	//
	// - **globalsign-dv-w-advanced**: a GlobalSign DV wildcard certificate.
	//
	// - **globalsign-ov-1-personal**: a GlobalSign OV single-domain certificate.
	//
	// - **globalsign-ov-w-advanced**: a GlobalSign OV wildcard certificate.
	//
	//
	// - **cfca-ov-1-personal**: a CFCA OV single-domain certificate (available only on the China site).
	//
	// - **cfca-ev-w-advanced**: a CFCA OV wildcard certificate (available only on the China site).
	//
	// example:
	//
	// digicert-free-1-free
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// The list of tags.
	Tags []*CreateCertificateForPackageRequestRequestTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The name of the contact for the application.
	//
	// If you do not specify this parameter, the latest contact information added in the **Information Management*	- module is used. For more information about how to add a contact in the **Information Management*	- module, see [Manage contacts](https://help.aliyun.com/document_detail/198262.html).
	//
	// example:
	//
	// Tom
	Username *string `json:"Username,omitempty" xml:"Username,omitempty"`
	// The verification method for domain name ownership. Valid values:
	//
	// - **DNS**: DNS verification. You can verify the ownership of the domain name by adding a TXT record for the domain name on the DNS management platform. You must have the management permissions on DNS resolution to complete the verification.
	//
	// - **FILE**: file verification. You can verify the ownership of the domain name by creating a specified file on the domain name server. You must have the administrator permissions on the domain name server to complete the verification.
	//
	// For more information about the two verification methods, see [How do I configure domain name authorization verification?](https://help.aliyun.com/document_detail/48016.html).
	//
	// example:
	//
	// DNS
	ValidateType *string `json:"ValidateType,omitempty" xml:"ValidateType,omitempty"`
}

func (s CreateCertificateForPackageRequestRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCertificateForPackageRequestRequest) GoString() string {
	return s.String()
}

func (s *CreateCertificateForPackageRequestRequest) GetCompanyName() *string {
	return s.CompanyName
}

func (s *CreateCertificateForPackageRequestRequest) GetCsr() *string {
	return s.Csr
}

func (s *CreateCertificateForPackageRequestRequest) GetDomain() *string {
	return s.Domain
}

func (s *CreateCertificateForPackageRequestRequest) GetEmail() *string {
	return s.Email
}

func (s *CreateCertificateForPackageRequestRequest) GetPhone() *string {
	return s.Phone
}

func (s *CreateCertificateForPackageRequestRequest) GetProductCode() *string {
	return s.ProductCode
}

func (s *CreateCertificateForPackageRequestRequest) GetTags() []*CreateCertificateForPackageRequestRequestTags {
	return s.Tags
}

func (s *CreateCertificateForPackageRequestRequest) GetUsername() *string {
	return s.Username
}

func (s *CreateCertificateForPackageRequestRequest) GetValidateType() *string {
	return s.ValidateType
}

func (s *CreateCertificateForPackageRequestRequest) SetCompanyName(v string) *CreateCertificateForPackageRequestRequest {
	s.CompanyName = &v
	return s
}

func (s *CreateCertificateForPackageRequestRequest) SetCsr(v string) *CreateCertificateForPackageRequestRequest {
	s.Csr = &v
	return s
}

func (s *CreateCertificateForPackageRequestRequest) SetDomain(v string) *CreateCertificateForPackageRequestRequest {
	s.Domain = &v
	return s
}

func (s *CreateCertificateForPackageRequestRequest) SetEmail(v string) *CreateCertificateForPackageRequestRequest {
	s.Email = &v
	return s
}

func (s *CreateCertificateForPackageRequestRequest) SetPhone(v string) *CreateCertificateForPackageRequestRequest {
	s.Phone = &v
	return s
}

func (s *CreateCertificateForPackageRequestRequest) SetProductCode(v string) *CreateCertificateForPackageRequestRequest {
	s.ProductCode = &v
	return s
}

func (s *CreateCertificateForPackageRequestRequest) SetTags(v []*CreateCertificateForPackageRequestRequestTags) *CreateCertificateForPackageRequestRequest {
	s.Tags = v
	return s
}

func (s *CreateCertificateForPackageRequestRequest) SetUsername(v string) *CreateCertificateForPackageRequestRequest {
	s.Username = &v
	return s
}

func (s *CreateCertificateForPackageRequestRequest) SetValidateType(v string) *CreateCertificateForPackageRequestRequest {
	s.ValidateType = &v
	return s
}

func (s *CreateCertificateForPackageRequestRequest) Validate() error {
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

type CreateCertificateForPackageRequestRequestTags struct {
	// The tag key.
	//
	// example:
	//
	// runtime
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value. You can query multiple tag values.
	//
	// example:
	//
	// 1
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateCertificateForPackageRequestRequestTags) String() string {
	return dara.Prettify(s)
}

func (s CreateCertificateForPackageRequestRequestTags) GoString() string {
	return s.String()
}

func (s *CreateCertificateForPackageRequestRequestTags) GetKey() *string {
	return s.Key
}

func (s *CreateCertificateForPackageRequestRequestTags) GetValue() *string {
	return s.Value
}

func (s *CreateCertificateForPackageRequestRequestTags) SetKey(v string) *CreateCertificateForPackageRequestRequestTags {
	s.Key = &v
	return s
}

func (s *CreateCertificateForPackageRequestRequestTags) SetValue(v string) *CreateCertificateForPackageRequestRequestTags {
	s.Value = &v
	return s
}

func (s *CreateCertificateForPackageRequestRequestTags) Validate() error {
	return dara.Validate(s)
}
