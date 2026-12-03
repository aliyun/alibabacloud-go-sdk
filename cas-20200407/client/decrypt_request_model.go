// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDecryptRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlgorithm(v string) *DecryptRequest
	GetAlgorithm() *string
	SetCertIdentifier(v string) *DecryptRequest
	GetCertIdentifier() *string
	SetCiphertextBlob(v string) *DecryptRequest
	GetCiphertextBlob() *string
	SetCustomIdentifier(v string) *DecryptRequest
	GetCustomIdentifier() *string
	SetMessageType(v string) *DecryptRequest
	GetMessageType() *string
	SetWarehouseId(v int64) *DecryptRequest
	GetWarehouseId() *int64
}

type DecryptRequest struct {
	// The encryption algorithm. Valid values:
	//
	// - **RSAES_OAEP_SHA_1**
	//
	// - **RSAES_OAEP_SHA_256**
	//
	// - **SM2PKE**
	//
	// This parameter is required.
	//
	// example:
	//
	// RSAESOAEPSHA_1
	Algorithm *string `json:"Algorithm,omitempty" xml:"Algorithm,omitempty"`
	// The unique identifier of the certificate. You can obtain this parameter by calling the [ListCert](https://help.aliyun.com/document_detail/455806.html) operation.
	//
	// - The identifier of an SSL certificate is typically in the {Certificate ID}-cn-hangzhou format.
	//
	// - The identifier of a PCA certificate is the Identifier field of the corresponding private certificate.
	//
	// example:
	//
	// 1ef1da5f-38ed-69b3-****-037781890265
	CertIdentifier *string `json:"CertIdentifier,omitempty" xml:"CertIdentifier,omitempty"`
	// The data to be decrypted. The data is Base64-encoded.
	//
	// This parameter is required.
	//
	// example:
	//
	// ZOyIygCyaOW6Gj****MlNKiuyjfzw=
	CiphertextBlob *string `json:"CiphertextBlob,omitempty" xml:"CiphertextBlob,omitempty"`
	// The custom user identifier, which is a unique key.
	//
	// example:
	//
	// ****6bb538d538c70c01f81jh2****
	CustomIdentifier *string `json:"CustomIdentifier,omitempty" xml:"CustomIdentifier,omitempty"`
	// The message type. Valid values:
	//
	// - RAW: The plaintext result encoded in UTF-8 is returned.
	//
	// - Base64: The Base64-encoded result is returned. This is the default value.
	//
	// example:
	//
	// Base64
	MessageType *string `json:"MessageType,omitempty" xml:"MessageType,omitempty"`
	// The repository ID.
	//
	// > You can obtain this ID by calling the [ListCertWarehouse](https://help.aliyun.com/document_detail/455805.html) operation.
	//
	// example:
	//
	// 1
	WarehouseId *int64 `json:"WarehouseId,omitempty" xml:"WarehouseId,omitempty"`
}

func (s DecryptRequest) String() string {
	return dara.Prettify(s)
}

func (s DecryptRequest) GoString() string {
	return s.String()
}

func (s *DecryptRequest) GetAlgorithm() *string {
	return s.Algorithm
}

func (s *DecryptRequest) GetCertIdentifier() *string {
	return s.CertIdentifier
}

func (s *DecryptRequest) GetCiphertextBlob() *string {
	return s.CiphertextBlob
}

func (s *DecryptRequest) GetCustomIdentifier() *string {
	return s.CustomIdentifier
}

func (s *DecryptRequest) GetMessageType() *string {
	return s.MessageType
}

func (s *DecryptRequest) GetWarehouseId() *int64 {
	return s.WarehouseId
}

func (s *DecryptRequest) SetAlgorithm(v string) *DecryptRequest {
	s.Algorithm = &v
	return s
}

func (s *DecryptRequest) SetCertIdentifier(v string) *DecryptRequest {
	s.CertIdentifier = &v
	return s
}

func (s *DecryptRequest) SetCiphertextBlob(v string) *DecryptRequest {
	s.CiphertextBlob = &v
	return s
}

func (s *DecryptRequest) SetCustomIdentifier(v string) *DecryptRequest {
	s.CustomIdentifier = &v
	return s
}

func (s *DecryptRequest) SetMessageType(v string) *DecryptRequest {
	s.MessageType = &v
	return s
}

func (s *DecryptRequest) SetWarehouseId(v int64) *DecryptRequest {
	s.WarehouseId = &v
	return s
}

func (s *DecryptRequest) Validate() error {
	return dara.Validate(s)
}
