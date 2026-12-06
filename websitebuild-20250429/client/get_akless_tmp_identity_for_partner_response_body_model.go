// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAklessTmpIdentityForPartnerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetAklessTmpIdentityForPartnerResponseBodyData) *GetAklessTmpIdentityForPartnerResponseBody
	GetData() *GetAklessTmpIdentityForPartnerResponseBodyData
	SetErrorCode(v string) *GetAklessTmpIdentityForPartnerResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetAklessTmpIdentityForPartnerResponseBody
	GetErrorMsg() *string
	SetRequestId(v string) *GetAklessTmpIdentityForPartnerResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetAklessTmpIdentityForPartnerResponseBody
	GetSuccess() *bool
}

type GetAklessTmpIdentityForPartnerResponseBody struct {
	// The business response data. If the call is successful, it contains the temporary credentials for the selected zero-trust role.
	Data *GetAklessTmpIdentityForPartnerResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The business error code. If the call fails, you can use this code along with the Code in the gateway response to identify the cause of the failure.
	//
	// example:
	//
	// Param.Validation.Error
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The business error message. If the call fails, you can troubleshoot the issue by using this message along with the Message and request ID in the gateway response.
	//
	// example:
	//
	// Parameter %s%s
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// The ID of the request. Provide this value for troubleshooting.
	//
	// example:
	//
	// 01234567-89AB-CDEF-0123-456789ABCDEF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the business call is successful. A value of true indicates that you can read Data.Credentials. A value of false indicates that credential retrieval failed.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetAklessTmpIdentityForPartnerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAklessTmpIdentityForPartnerResponseBody) GoString() string {
	return s.String()
}

func (s *GetAklessTmpIdentityForPartnerResponseBody) GetData() *GetAklessTmpIdentityForPartnerResponseBodyData {
	return s.Data
}

func (s *GetAklessTmpIdentityForPartnerResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetAklessTmpIdentityForPartnerResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetAklessTmpIdentityForPartnerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAklessTmpIdentityForPartnerResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetAklessTmpIdentityForPartnerResponseBody) SetData(v *GetAklessTmpIdentityForPartnerResponseBodyData) *GetAklessTmpIdentityForPartnerResponseBody {
	s.Data = v
	return s
}

func (s *GetAklessTmpIdentityForPartnerResponseBody) SetErrorCode(v string) *GetAklessTmpIdentityForPartnerResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetAklessTmpIdentityForPartnerResponseBody) SetErrorMsg(v string) *GetAklessTmpIdentityForPartnerResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetAklessTmpIdentityForPartnerResponseBody) SetRequestId(v string) *GetAklessTmpIdentityForPartnerResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAklessTmpIdentityForPartnerResponseBody) SetSuccess(v bool) *GetAklessTmpIdentityForPartnerResponseBody {
	s.Success = &v
	return s
}

func (s *GetAklessTmpIdentityForPartnerResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAklessTmpIdentityForPartnerResponseBodyData struct {
	// The ciphertext strings of the three temporary credentials returned in the same call. Decrypt them separately and use them as a set.
	Credentials *GetAklessTmpIdentityForPartnerResponseBodyDataCredentials `json:"Credentials,omitempty" xml:"Credentials,omitempty" type:"Struct"`
}

func (s GetAklessTmpIdentityForPartnerResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetAklessTmpIdentityForPartnerResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetAklessTmpIdentityForPartnerResponseBodyData) GetCredentials() *GetAklessTmpIdentityForPartnerResponseBodyDataCredentials {
	return s.Credentials
}

func (s *GetAklessTmpIdentityForPartnerResponseBodyData) SetCredentials(v *GetAklessTmpIdentityForPartnerResponseBodyDataCredentials) *GetAklessTmpIdentityForPartnerResponseBodyData {
	s.Credentials = v
	return s
}

func (s *GetAklessTmpIdentityForPartnerResponseBodyData) Validate() error {
	if s.Credentials != nil {
		if err := s.Credentials.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAklessTmpIdentityForPartnerResponseBodyDataCredentials struct {
	// The ciphertext of the temporary AccessKey ID. Decode it by using standard Base64, take the first 16 bytes as the initialization vector, and decrypt the remaining bytes by using AES/CBC/PKCS5Padding.
	//
	// example:
	//
	// AQEBAQEBAQEBAQEBAQEBATGaJNzEdbS0zT+Sgseto+jKej8wWgHwzjOczWVj8AGR
	EncryptedAccessKeyId *string `json:"EncryptedAccessKeyId,omitempty" xml:"EncryptedAccessKeyId,omitempty"`
	// The ciphertext of the temporary AccessKey secret. Decode it by using standard Base64, take the first 16 bytes as the initialization vector, and decrypt the remaining bytes by using AES/CBC/PKCS5Padding.
	//
	// example:
	//
	// AgICAgICAgICAgICAgICAs+sp9yHakZDA+poFujaJexJbkzXm6PqZwKvcU02cIpA
	EncryptedAccessKeySecret *string `json:"EncryptedAccessKeySecret,omitempty" xml:"EncryptedAccessKeySecret,omitempty"`
	// The ciphertext of the temporary security token. Decode it by using standard Base64, take the first 16 bytes as the initialization vector, and decrypt the remaining bytes by using AES/CBC/PKCS5Padding.
	//
	// example:
	//
	// AwMDAwMDAwMDAwMDAwMDAzRAieKgJULKm3/u+5GoCPQvvekE5/6+8sjz+1FNHYzA
	EncryptedSecurityToken *string `json:"EncryptedSecurityToken,omitempty" xml:"EncryptedSecurityToken,omitempty"`
}

func (s GetAklessTmpIdentityForPartnerResponseBodyDataCredentials) String() string {
	return dara.Prettify(s)
}

func (s GetAklessTmpIdentityForPartnerResponseBodyDataCredentials) GoString() string {
	return s.String()
}

func (s *GetAklessTmpIdentityForPartnerResponseBodyDataCredentials) GetEncryptedAccessKeyId() *string {
	return s.EncryptedAccessKeyId
}

func (s *GetAklessTmpIdentityForPartnerResponseBodyDataCredentials) GetEncryptedAccessKeySecret() *string {
	return s.EncryptedAccessKeySecret
}

func (s *GetAklessTmpIdentityForPartnerResponseBodyDataCredentials) GetEncryptedSecurityToken() *string {
	return s.EncryptedSecurityToken
}

func (s *GetAklessTmpIdentityForPartnerResponseBodyDataCredentials) SetEncryptedAccessKeyId(v string) *GetAklessTmpIdentityForPartnerResponseBodyDataCredentials {
	s.EncryptedAccessKeyId = &v
	return s
}

func (s *GetAklessTmpIdentityForPartnerResponseBodyDataCredentials) SetEncryptedAccessKeySecret(v string) *GetAklessTmpIdentityForPartnerResponseBodyDataCredentials {
	s.EncryptedAccessKeySecret = &v
	return s
}

func (s *GetAklessTmpIdentityForPartnerResponseBodyDataCredentials) SetEncryptedSecurityToken(v string) *GetAklessTmpIdentityForPartnerResponseBodyDataCredentials {
	s.EncryptedSecurityToken = &v
	return s
}

func (s *GetAklessTmpIdentityForPartnerResponseBodyDataCredentials) Validate() error {
	return dara.Validate(s)
}
