// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCertificatePrivateKeyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEncryptedCode(v string) *DescribeCertificatePrivateKeyRequest
	GetEncryptedCode() *string
	SetIdentifier(v string) *DescribeCertificatePrivateKeyRequest
	GetIdentifier() *string
	SetResourceGroupId(v string) *DescribeCertificatePrivateKeyRequest
	GetResourceGroupId() *string
}

type DescribeCertificatePrivateKeyRequest struct {
	// The password used to encrypt the private key. It can contain uppercase letters, lowercase letters, digits, and special characters such as `,`, `.`, `+`, `-`, `_`, and `#`. The maximum length is 32 bytes.
	//
	// 	Warning:  Remember the password that you specify. You will need this password to decrypt the private key in encrypted format. If you forget the password, you cannot decrypt the private key obtained in this call, and you must call this operation again.
	//
	// This parameter is required.
	//
	// example:
	//
	// !Demo@WS3ed
	EncryptedCode *string `json:"EncryptedCode,omitempty" xml:"EncryptedCode,omitempty"`
	// The unique identifier of the client certificate or server certificate whose private key you want to retrieve.
	//
	// > You can call the [ListClientCertificate](https://help.aliyun.com/document_detail/465990.html) operation to query the unique identifiers of all client and server certificates.
	//
	// END_ENTITY certificates are not supported by this operation. If you pass the identifier of an END_ENTITY certificate, NotFound is returned.
	//
	// The private keys of some CLIENT or SERVER certificates cannot be exported due to isolation policies. In this case, OperationDenied.NotSupport is returned. We recommend that you filter out END_ENTITY certificates based on the CertificateType parameter in the response of the ListClientCertificate operation before you call this operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// bc37133bb7ed68c7938d928fd26d****
	Identifier *string `json:"Identifier,omitempty" xml:"Identifier,omitempty"`
	// The ID of the resource group to which the certificate belongs.
	//
	// example:
	//
	// test
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s DescribeCertificatePrivateKeyRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCertificatePrivateKeyRequest) GoString() string {
	return s.String()
}

func (s *DescribeCertificatePrivateKeyRequest) GetEncryptedCode() *string {
	return s.EncryptedCode
}

func (s *DescribeCertificatePrivateKeyRequest) GetIdentifier() *string {
	return s.Identifier
}

func (s *DescribeCertificatePrivateKeyRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeCertificatePrivateKeyRequest) SetEncryptedCode(v string) *DescribeCertificatePrivateKeyRequest {
	s.EncryptedCode = &v
	return s
}

func (s *DescribeCertificatePrivateKeyRequest) SetIdentifier(v string) *DescribeCertificatePrivateKeyRequest {
	s.Identifier = &v
	return s
}

func (s *DescribeCertificatePrivateKeyRequest) SetResourceGroupId(v string) *DescribeCertificatePrivateKeyRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeCertificatePrivateKeyRequest) Validate() error {
	return dara.Validate(s)
}
