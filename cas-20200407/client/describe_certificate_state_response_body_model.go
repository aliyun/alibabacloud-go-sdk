// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCertificateStateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCertId(v string) *DescribeCertificateStateResponseBody
	GetCertId() *string
	SetCertificate(v string) *DescribeCertificateStateResponseBody
	GetCertificate() *string
	SetContent(v string) *DescribeCertificateStateResponseBody
	GetContent() *string
	SetDomain(v string) *DescribeCertificateStateResponseBody
	GetDomain() *string
	SetPrivateKey(v string) *DescribeCertificateStateResponseBody
	GetPrivateKey() *string
	SetRecordDomain(v string) *DescribeCertificateStateResponseBody
	GetRecordDomain() *string
	SetRecordType(v string) *DescribeCertificateStateResponseBody
	GetRecordType() *string
	SetRecordValue(v string) *DescribeCertificateStateResponseBody
	GetRecordValue() *string
	SetRequestId(v string) *DescribeCertificateStateResponseBody
	GetRequestId() *string
	SetType(v string) *DescribeCertificateStateResponseBody
	GetType() *string
	SetUri(v string) *DescribeCertificateStateResponseBody
	GetUri() *string
	SetValidateType(v string) *DescribeCertificateStateResponseBody
	GetValidateType() *string
}

type DescribeCertificateStateResponseBody struct {
	// The ID of the certificate.
	//
	// > This parameter is returned when the certificate is issued.
	//
	// example:
	//
	// 111111
	CertId *string `json:"CertId,omitempty" xml:"CertId,omitempty"`
	// The content of the certificate in PEM format. For more information about the PEM format and how to transform the certificate format (Convert the format of a certificate), refer to [What are the formats of mainstream digital certificates?](https://help.aliyun.com/document_detail/42214.html).
	//
	// > This parameter is returned only when **Type*	- is set to **certificate*	- (which indicates that the certificate is issued).
	//
	// example:
	//
	// -----BEGIN CERTIFICATE----- …… -----END CERTIFICATE-----
	Certificate *string `json:"Certificate,omitempty" xml:"Certificate,omitempty"`
	// The content that you must write to the newly created file when file verification is used for domain name verification.
	//
	// > This parameter is returned only when **Type*	- is set to **domain_verify*	- (which indicates the domain name verification stage) and **ValidateType*	- is set to **FILE*	- (which indicates file verification).
	//
	// example:
	//
	// http://example.com/.well-known/pki-validation/fileauth.txt
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The domain name to be verified when file verification is used for domain name verification. You must connect to the server corresponding to the domain name and create a specified file (that is, **Uri**) on the server.
	//
	// > This parameter is returned only when **Type*	- is set to **domain_verify*	- (which indicates the domain name verification stage) and **ValidateType*	- is set to **FILE*	- (which indicates file verification).
	//
	// example:
	//
	// www.example.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The content of the certificate private key in PEM format. For more information about the PEM format and how to transform the certificate format (Convert the format of a certificate), refer to [What are the formats of mainstream digital certificates?](https://help.aliyun.com/document_detail/42214.html).
	//
	// > This parameter is returned only when **Type*	- is set to **certificate*	- (which indicates that the certificate is issued).
	//
	// example:
	//
	// -----BEGIN RSA PRIVATE KEY-----…… -----END RSA PRIVATE KEY-----
	PrivateKey *string `json:"PrivateKey,omitempty" xml:"PrivateKey,omitempty"`
	// The host record that you must configure when DNS verification is used for domain name verification.
	//
	// > This parameter is returned only when **Type*	- is set to **domain_verify*	- (which indicates the domain name verification stage) and **ValidateType*	- is set to **DNS*	- (which indicates DNS verification).
	//
	// example:
	//
	// _dnsauth
	RecordDomain *string `json:"RecordDomain,omitempty" xml:"RecordDomain,omitempty"`
	// The type of the DNS record that you must add when DNS verification is used for domain name verification. Valid values:
	//
	// - **TXT**: indicates a text record.
	//
	// - **CNAME**: indicates a canonical name (CNAME) record.
	//
	// > This parameter is returned only when **Type*	- is set to **domain_verify*	- (which indicates the domain name verification stage) and **ValidateType*	- is set to **DNS*	- (which indicates DNS verification).
	//
	// example:
	//
	// TXT
	RecordType *string `json:"RecordType,omitempty" xml:"RecordType,omitempty"`
	// The value of the DNS record that you must add when DNS verification is used for domain name verification.
	//
	// > This parameter is returned only when **Type*	- is set to **domain_verify*	- (which indicates the domain name verification stage) and **ValidateType*	- is set to **DNS*	- (which indicates DNS verification).
	//
	// example:
	//
	// 20200420000000223erigacv46uhaubchcm0o7spxi7i2isvjq59mlx9lucnkqcy
	RecordValue *string `json:"RecordValue,omitempty" xml:"RecordValue,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 082FAB35-6AB9-4FD5-8750-D36673548E76
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status of the certificate application order. Valid values:
	//
	// - **domain_verify**: **Pending verification**. This value indicates that you have not completed domain name verification after submitting the certificate application.
	//
	//     > After you submit a certificate application, you must manually complete domain name ownership verification before the application can enter the review process. If you have not completed the domain name verification, you can refer to the response data of this operation to complete the verification.
	//
	// - **process**: **Under review**. This value indicates that the certificate application is under review by the CA.
	//
	// - **verify_fail**: **Review failed**. This value indicates that the certificate application failed the review.
	//
	//     > The review may fail because the certificate application information you submitted is incorrect. We recommend that you call the [DeleteCertificateRequest](https://help.aliyun.com/document_detail/455294.html) operation to delete the order that failed the review (deleted orders do not consume the quota of the certificate resource plan) and resubmit the certificate application.
	//
	// - **certificate**: **Issued**. This value indicates that the certificate is issued.
	//
	// - **payed**: **Pending application**. This value indicates that the certificate is pending application.
	//
	// - **unknow**: **Unknown status**.
	//
	// example:
	//
	// domain_verify
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The file that you must create on the domain name server when file verification is used for domain name verification. **Uri*	- includes the file path and name.
	//
	// > This parameter is returned only when **Type*	- is set to **domain_verify*	- (which indicates the domain name verification stage) and **ValidateType*	- is set to **FILE*	- (which indicates file verification).
	//
	// example:
	//
	// /.well-known/pki-validation/fileauth.txt
	Uri *string `json:"Uri,omitempty" xml:"Uri,omitempty"`
	// The domain name verification method selected when the certificate application is submitted. Valid values:
	//
	// - **DNS**: indicates DNS verification. This method verifies domain name ownership by adding a specified DNS record for the domain name on the DNS management platform of the domain name.
	//
	// - **FILE**: indicates file verification. This method verifies domain name ownership by creating a specified file on the domain name server.
	//
	// > This parameter is returned only when **Type*	- is set to **domain_verify*	- (which indicates the domain name verification stage).
	//
	// example:
	//
	// FILE
	ValidateType *string `json:"ValidateType,omitempty" xml:"ValidateType,omitempty"`
}

func (s DescribeCertificateStateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeCertificateStateResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeCertificateStateResponseBody) GetCertId() *string {
	return s.CertId
}

func (s *DescribeCertificateStateResponseBody) GetCertificate() *string {
	return s.Certificate
}

func (s *DescribeCertificateStateResponseBody) GetContent() *string {
	return s.Content
}

func (s *DescribeCertificateStateResponseBody) GetDomain() *string {
	return s.Domain
}

func (s *DescribeCertificateStateResponseBody) GetPrivateKey() *string {
	return s.PrivateKey
}

func (s *DescribeCertificateStateResponseBody) GetRecordDomain() *string {
	return s.RecordDomain
}

func (s *DescribeCertificateStateResponseBody) GetRecordType() *string {
	return s.RecordType
}

func (s *DescribeCertificateStateResponseBody) GetRecordValue() *string {
	return s.RecordValue
}

func (s *DescribeCertificateStateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeCertificateStateResponseBody) GetType() *string {
	return s.Type
}

func (s *DescribeCertificateStateResponseBody) GetUri() *string {
	return s.Uri
}

func (s *DescribeCertificateStateResponseBody) GetValidateType() *string {
	return s.ValidateType
}

func (s *DescribeCertificateStateResponseBody) SetCertId(v string) *DescribeCertificateStateResponseBody {
	s.CertId = &v
	return s
}

func (s *DescribeCertificateStateResponseBody) SetCertificate(v string) *DescribeCertificateStateResponseBody {
	s.Certificate = &v
	return s
}

func (s *DescribeCertificateStateResponseBody) SetContent(v string) *DescribeCertificateStateResponseBody {
	s.Content = &v
	return s
}

func (s *DescribeCertificateStateResponseBody) SetDomain(v string) *DescribeCertificateStateResponseBody {
	s.Domain = &v
	return s
}

func (s *DescribeCertificateStateResponseBody) SetPrivateKey(v string) *DescribeCertificateStateResponseBody {
	s.PrivateKey = &v
	return s
}

func (s *DescribeCertificateStateResponseBody) SetRecordDomain(v string) *DescribeCertificateStateResponseBody {
	s.RecordDomain = &v
	return s
}

func (s *DescribeCertificateStateResponseBody) SetRecordType(v string) *DescribeCertificateStateResponseBody {
	s.RecordType = &v
	return s
}

func (s *DescribeCertificateStateResponseBody) SetRecordValue(v string) *DescribeCertificateStateResponseBody {
	s.RecordValue = &v
	return s
}

func (s *DescribeCertificateStateResponseBody) SetRequestId(v string) *DescribeCertificateStateResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeCertificateStateResponseBody) SetType(v string) *DescribeCertificateStateResponseBody {
	s.Type = &v
	return s
}

func (s *DescribeCertificateStateResponseBody) SetUri(v string) *DescribeCertificateStateResponseBody {
	s.Uri = &v
	return s
}

func (s *DescribeCertificateStateResponseBody) SetValidateType(v string) *DescribeCertificateStateResponseBody {
	s.ValidateType = &v
	return s
}

func (s *DescribeCertificateStateResponseBody) Validate() error {
	return dara.Validate(s)
}
