// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadUserCertificateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCert(v string) *UploadUserCertificateRequest
	GetCert() *string
	SetClientToken(v string) *UploadUserCertificateRequest
	GetClientToken() *string
	SetDryRun(v bool) *UploadUserCertificateRequest
	GetDryRun() *bool
	SetEncryptCert(v string) *UploadUserCertificateRequest
	GetEncryptCert() *string
	SetEncryptPrivateKey(v string) *UploadUserCertificateRequest
	GetEncryptPrivateKey() *string
	SetInstanceId(v string) *UploadUserCertificateRequest
	GetInstanceId() *string
	SetKey(v string) *UploadUserCertificateRequest
	GetKey() *string
	SetName(v string) *UploadUserCertificateRequest
	GetName() *string
	SetResourceGroupId(v string) *UploadUserCertificateRequest
	GetResourceGroupId() *string
	SetSignCert(v string) *UploadUserCertificateRequest
	GetSignCert() *string
	SetSignPrivateKey(v string) *UploadUserCertificateRequest
	GetSignPrivateKey() *string
	SetTags(v []*UploadUserCertificateRequestTags) *UploadUserCertificateRequest
	GetTags() []*UploadUserCertificateRequestTags
}

type UploadUserCertificateRequest struct {
	// The content of the non-ShangMi (SM) certificate in PEM format.
	//
	// example:
	//
	// -----BEGIN CERTIFICATE----- MIIF...... -----END CERTIFICATE-----
	Cert *string `json:"Cert,omitempty" xml:"Cert,omitempty"`
	// The client token that is used to ensure the idempotence of the request.
	//
	// example:
	//
	// upload-cert-20261110-9b7c4d2e
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run on this request. Valid values:
	//
	// - **true**: sends a check request and does not create an application load balancing instance. The check items include whether required parameters are specified, the request format, and service limits. If the check fails, the corresponding error is returned. If the check succeeds, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): sends a normal request. If the check succeeds, the HTTP 2xx status code is returned and the operation is directly performed.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The content of the ShangMi (SM) encryption certificate in PEM format. This field is ignored if Cert and Key are not empty.
	//
	// example:
	//
	// -----BEGIN CERTIFICATE-----
	//
	// MIICDzCCA***
	//
	// -----END CERTIFICATE-----
	EncryptCert *string `json:"EncryptCert,omitempty" xml:"EncryptCert,omitempty"`
	// The private key content of the ShangMi (SM) encryption certificate in PEM format. This field is ignored if Cert and Key are not empty.
	//
	// example:
	//
	// -----BEGIN EC PRIVATE KEY-----
	//
	// MHcCAQEEI****
	//
	// -----END EC PRIVATE KEY-----
	EncryptPrivateKey *string `json:"EncryptPrivateKey,omitempty" xml:"EncryptPrivateKey,omitempty"`
	// The identifier of the upload instance after certificate upload hosting is enabled.
	//
	// example:
	//
	// cas-upload-566ecc695fe349829e29
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The private key content of the non-ShangMi (SM) certificate in PEM format.
	//
	// example:
	//
	// -----BEGIN CERTIFICATE-----
	//
	// MIICDzCCAbagAw
	//
	// -----END CERTIFICATE-----
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The custom certificate name. Maximum length: 63 characters. All character types are supported, including letters, digits, and underscores.
	//
	// > The certificate name must be unique within the same account.
	//
	// This parameter is required.
	//
	// example:
	//
	// cert-1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-ae****vty
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The content of the ShangMi (SM) signing certificate in PEM format. This field is ignored if Cert and Key are not empty.
	//
	// example:
	//
	// -----BEGIN CERTIFICATE-----
	//
	// MIICDzCCAbagAw****
	//
	// -----END CERTIFICATE-----
	SignCert *string `json:"SignCert,omitempty" xml:"SignCert,omitempty"`
	// The private key content of the ShangMi (SM) signing certificate in PEM format. This field is ignored if Cert and Key are not empty.
	//
	// example:
	//
	// -----BEGIN EC PRIVATE KEY-----
	//
	// MHcCAQEEILR****
	//
	// -----END EC PRIVATE KEY-----
	SignPrivateKey *string `json:"SignPrivateKey,omitempty" xml:"SignPrivateKey,omitempty"`
	// The list of tags.
	Tags []*UploadUserCertificateRequestTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
}

func (s UploadUserCertificateRequest) String() string {
	return dara.Prettify(s)
}

func (s UploadUserCertificateRequest) GoString() string {
	return s.String()
}

func (s *UploadUserCertificateRequest) GetCert() *string {
	return s.Cert
}

func (s *UploadUserCertificateRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UploadUserCertificateRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UploadUserCertificateRequest) GetEncryptCert() *string {
	return s.EncryptCert
}

func (s *UploadUserCertificateRequest) GetEncryptPrivateKey() *string {
	return s.EncryptPrivateKey
}

func (s *UploadUserCertificateRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UploadUserCertificateRequest) GetKey() *string {
	return s.Key
}

func (s *UploadUserCertificateRequest) GetName() *string {
	return s.Name
}

func (s *UploadUserCertificateRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *UploadUserCertificateRequest) GetSignCert() *string {
	return s.SignCert
}

func (s *UploadUserCertificateRequest) GetSignPrivateKey() *string {
	return s.SignPrivateKey
}

func (s *UploadUserCertificateRequest) GetTags() []*UploadUserCertificateRequestTags {
	return s.Tags
}

func (s *UploadUserCertificateRequest) SetCert(v string) *UploadUserCertificateRequest {
	s.Cert = &v
	return s
}

func (s *UploadUserCertificateRequest) SetClientToken(v string) *UploadUserCertificateRequest {
	s.ClientToken = &v
	return s
}

func (s *UploadUserCertificateRequest) SetDryRun(v bool) *UploadUserCertificateRequest {
	s.DryRun = &v
	return s
}

func (s *UploadUserCertificateRequest) SetEncryptCert(v string) *UploadUserCertificateRequest {
	s.EncryptCert = &v
	return s
}

func (s *UploadUserCertificateRequest) SetEncryptPrivateKey(v string) *UploadUserCertificateRequest {
	s.EncryptPrivateKey = &v
	return s
}

func (s *UploadUserCertificateRequest) SetInstanceId(v string) *UploadUserCertificateRequest {
	s.InstanceId = &v
	return s
}

func (s *UploadUserCertificateRequest) SetKey(v string) *UploadUserCertificateRequest {
	s.Key = &v
	return s
}

func (s *UploadUserCertificateRequest) SetName(v string) *UploadUserCertificateRequest {
	s.Name = &v
	return s
}

func (s *UploadUserCertificateRequest) SetResourceGroupId(v string) *UploadUserCertificateRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *UploadUserCertificateRequest) SetSignCert(v string) *UploadUserCertificateRequest {
	s.SignCert = &v
	return s
}

func (s *UploadUserCertificateRequest) SetSignPrivateKey(v string) *UploadUserCertificateRequest {
	s.SignPrivateKey = &v
	return s
}

func (s *UploadUserCertificateRequest) SetTags(v []*UploadUserCertificateRequestTags) *UploadUserCertificateRequest {
	s.Tags = v
	return s
}

func (s *UploadUserCertificateRequest) Validate() error {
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

type UploadUserCertificateRequestTags struct {
	// The tag key.
	//
	// example:
	//
	// testKey
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// 1
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s UploadUserCertificateRequestTags) String() string {
	return dara.Prettify(s)
}

func (s UploadUserCertificateRequestTags) GoString() string {
	return s.String()
}

func (s *UploadUserCertificateRequestTags) GetKey() *string {
	return s.Key
}

func (s *UploadUserCertificateRequestTags) GetValue() *string {
	return s.Value
}

func (s *UploadUserCertificateRequestTags) SetKey(v string) *UploadUserCertificateRequestTags {
	s.Key = &v
	return s
}

func (s *UploadUserCertificateRequestTags) SetValue(v string) *UploadUserCertificateRequestTags {
	s.Value = &v
	return s
}

func (s *UploadUserCertificateRequestTags) Validate() error {
	return dara.Validate(s)
}
