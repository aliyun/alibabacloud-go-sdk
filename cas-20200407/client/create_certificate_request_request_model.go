// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCertificateRequestRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomain(v string) *CreateCertificateRequestRequest
	GetDomain() *string
	SetEmail(v string) *CreateCertificateRequestRequest
	GetEmail() *string
	SetPhone(v string) *CreateCertificateRequestRequest
	GetPhone() *string
	SetProductCode(v string) *CreateCertificateRequestRequest
	GetProductCode() *string
	SetTags(v []*CreateCertificateRequestRequestTags) *CreateCertificateRequestRequest
	GetTags() []*CreateCertificateRequestRequestTags
	SetUsername(v string) *CreateCertificateRequestRequest
	GetUsername() *string
	SetValidateType(v string) *CreateCertificateRequestRequest
	GetValidateType() *string
}

type CreateCertificateRequestRequest struct {
	// The domain name to bind to the certificate. You can specify only one domain name.
	//
	// > The domain name must match the specification of the certificate to apply for, which is specified by the **ProductCode*	- parameter. When you apply for a single-domain certificate, you must specify a single domain name. When you apply for a wildcard certificate, you must specify a wildcard domain name, such as `*.aliyundoc.com`.
	//
	// This parameter is required.
	//
	// example:
	//
	// www.aliyundoc.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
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
	// The specification of the certificate to apply for. Valid values:
	//
	// - **digicert-free-1-free*	- (default): a free 3-month DV certificate for individual testing. Available only on the Alibaba Cloud China site.
	//
	// - **symantec-free-1-free**: a 12-month DV certificate for individual testing (Pro). Available only on the Alibaba Cloud China site.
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
	// symantec-dv-1-starter
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// The list of tags.
	Tags []*CreateCertificateRequestRequestTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The name of the contact for the application.
	//
	// This parameter is required.
	//
	// example:
	//
	// Tom
	Username *string `json:"Username,omitempty" xml:"Username,omitempty"`
	// The verification method for domain name ownership. Valid values:
	//
	// - **DNS**: DNS verification. You can verify the ownership of the domain name by adding a TXT DNS record for the domain name on the DNS management platform. You must have the management permissions on DNS resolution to complete the verification.
	//
	// - **FILE**: file verification. You can verify the ownership of the domain name by creating a specified file on the domain name server. You must have the administrator permissions on the domain name server to complete the verification.
	//
	// For more information about the two verification methods, see [How do I configure domain name authorization verification?](https://help.aliyun.com/document_detail/48016.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// DNS
	ValidateType *string `json:"ValidateType,omitempty" xml:"ValidateType,omitempty"`
}

func (s CreateCertificateRequestRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCertificateRequestRequest) GoString() string {
	return s.String()
}

func (s *CreateCertificateRequestRequest) GetDomain() *string {
	return s.Domain
}

func (s *CreateCertificateRequestRequest) GetEmail() *string {
	return s.Email
}

func (s *CreateCertificateRequestRequest) GetPhone() *string {
	return s.Phone
}

func (s *CreateCertificateRequestRequest) GetProductCode() *string {
	return s.ProductCode
}

func (s *CreateCertificateRequestRequest) GetTags() []*CreateCertificateRequestRequestTags {
	return s.Tags
}

func (s *CreateCertificateRequestRequest) GetUsername() *string {
	return s.Username
}

func (s *CreateCertificateRequestRequest) GetValidateType() *string {
	return s.ValidateType
}

func (s *CreateCertificateRequestRequest) SetDomain(v string) *CreateCertificateRequestRequest {
	s.Domain = &v
	return s
}

func (s *CreateCertificateRequestRequest) SetEmail(v string) *CreateCertificateRequestRequest {
	s.Email = &v
	return s
}

func (s *CreateCertificateRequestRequest) SetPhone(v string) *CreateCertificateRequestRequest {
	s.Phone = &v
	return s
}

func (s *CreateCertificateRequestRequest) SetProductCode(v string) *CreateCertificateRequestRequest {
	s.ProductCode = &v
	return s
}

func (s *CreateCertificateRequestRequest) SetTags(v []*CreateCertificateRequestRequestTags) *CreateCertificateRequestRequest {
	s.Tags = v
	return s
}

func (s *CreateCertificateRequestRequest) SetUsername(v string) *CreateCertificateRequestRequest {
	s.Username = &v
	return s
}

func (s *CreateCertificateRequestRequest) SetValidateType(v string) *CreateCertificateRequestRequest {
	s.ValidateType = &v
	return s
}

func (s *CreateCertificateRequestRequest) Validate() error {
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

type CreateCertificateRequestRequestTags struct {
	// The tag key.
	//
	// example:
	//
	// acs:rm:rgId
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// test
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateCertificateRequestRequestTags) String() string {
	return dara.Prettify(s)
}

func (s CreateCertificateRequestRequestTags) GoString() string {
	return s.String()
}

func (s *CreateCertificateRequestRequestTags) GetKey() *string {
	return s.Key
}

func (s *CreateCertificateRequestRequestTags) GetValue() *string {
	return s.Value
}

func (s *CreateCertificateRequestRequestTags) SetKey(v string) *CreateCertificateRequestRequestTags {
	s.Key = &v
	return s
}

func (s *CreateCertificateRequestRequestTags) SetValue(v string) *CreateCertificateRequestRequestTags {
	s.Value = &v
	return s
}

func (s *CreateCertificateRequestRequestTags) Validate() error {
	return dara.Validate(s)
}
