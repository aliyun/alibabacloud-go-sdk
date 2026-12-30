// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSubCACertificateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlgorithm(v string) *CreateSubCACertificateRequest
	GetAlgorithm() *string
	SetCertMaxTime(v int32) *CreateSubCACertificateRequest
	GetCertMaxTime() *int32
	SetClientToken(v string) *CreateSubCACertificateRequest
	GetClientToken() *string
	SetCommonName(v string) *CreateSubCACertificateRequest
	GetCommonName() *string
	SetCountryCode(v string) *CreateSubCACertificateRequest
	GetCountryCode() *string
	SetCrlDay(v int32) *CreateSubCACertificateRequest
	GetCrlDay() *int32
	SetEnableCrl(v bool) *CreateSubCACertificateRequest
	GetEnableCrl() *bool
	SetExtendedKeyUsages(v []*string) *CreateSubCACertificateRequest
	GetExtendedKeyUsages() []*string
	SetLocality(v string) *CreateSubCACertificateRequest
	GetLocality() *string
	SetOrganization(v string) *CreateSubCACertificateRequest
	GetOrganization() *string
	SetOrganizationUnit(v string) *CreateSubCACertificateRequest
	GetOrganizationUnit() *string
	SetParentIdentifier(v string) *CreateSubCACertificateRequest
	GetParentIdentifier() *string
	SetPathLenConstraint(v int32) *CreateSubCACertificateRequest
	GetPathLenConstraint() *int32
	SetResourceGroupId(v string) *CreateSubCACertificateRequest
	GetResourceGroupId() *string
	SetState(v string) *CreateSubCACertificateRequest
	GetState() *string
	SetTags(v []*CreateSubCACertificateRequestTags) *CreateSubCACertificateRequest
	GetTags() []*CreateSubCACertificateRequestTags
	SetYears(v int32) *CreateSubCACertificateRequest
	GetYears() *int32
}

type CreateSubCACertificateRequest struct {
	// The key algorithm type of the subordinate CA certificate. The key algorithm is represented in the <Encryption algorithm>_<Key length> format. Valid values:
	//
	// - **RSA_1024**: corresponds to the Sha256WithRSA signature algorithm.
	//
	// - **RSA_2048**: corresponds to the Sha256WithRSA signature algorithm.
	//
	// - **RSA_4096**: corresponds to the Sha256WithRSA signature algorithm.
	//
	// - **ECC_256**: corresponds to the Sha256WithECDSA signature algorithm.
	//
	// - **SM2_256**: corresponds to the SM3WithSM2 signature algorithm.
	//
	//
	// The encryption algorithm of the subordinate CA certificate must be the same as that of the root CA certificate, but the key length can be different. For example, if the key algorithm of the root CA certificate is **RSA_2048**, the key algorithm of the subordinate CA certificate must be **RSA_1024**, **RSA_2048**, or **RSA_4096**.
	//
	// > You can call [DescribeCACertificate](https://help.aliyun.com/document_detail/465954.html) to query the key algorithm of the root CA certificate.
	//
	// This parameter is required.
	//
	// example:
	//
	// RSA_2048
	Algorithm *string `json:"Algorithm,omitempty" xml:"Algorithm,omitempty"`
	// The maximum validity period of the issued certificate, which is specified by the certMaxTime parameter of the CA. Unit: days.
	//
	// example:
	//
	// 30
	CertMaxTime *int32 `json:"CertMaxTime,omitempty" xml:"CertMaxTime,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, but you must ensure that it is unique among different requests. The token can contain a maximum of 64 ASCII characters and cannot contain non-ASCII characters.
	//
	// example:
	//
	// create-sub-ca-20261110-6e2b9f4a
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The common name or abbreviation of the organization. Chinese and English characters are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// Aliyun
	CommonName *string `json:"CommonName,omitempty" xml:"CommonName,omitempty"`
	// The code of the country or region where the organization is located, represented by a two-letter or three-letter uppercase English abbreviation. For example, **CN*	- indicates China, and **US*	- indicates the United States.
	//
	// For more information about country codes, see the **International codes*	- section in [Manage company information](https://help.aliyun.com/document_detail/198289.html).
	//
	// example:
	//
	// CN
	CountryCode *string `json:"CountryCode,omitempty" xml:"CountryCode,omitempty"`
	// The validity period of the CRL. Valid values: 1 to 365. Unit: days.
	//
	// example:
	//
	// 30
	CrlDay *int32 `json:"CrlDay,omitempty" xml:"CrlDay,omitempty"`
	// Specifies whether to enable the Certificate Revocation List (CRL) service. Valid values:
	//
	// - false: No.
	//
	// - true: Yes.
	//
	// example:
	//
	// true
	EnableCrl *bool `json:"EnableCrl,omitempty" xml:"EnableCrl,omitempty"`
	// The extended key usages.
	ExtendedKeyUsages []*string `json:"ExtendedKeyUsages,omitempty" xml:"ExtendedKeyUsages,omitempty" type:"Repeated"`
	// The name of the city where the organization is located. Chinese and English characters are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// Hangzhou
	Locality *string `json:"Locality,omitempty" xml:"Locality,omitempty"`
	// The name of the organization (corresponding to your enterprise or institution) associated with the subordinate CA certificate. Chinese and English characters are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alibaba
	Organization *string `json:"Organization,omitempty" xml:"Organization,omitempty"`
	// The name of the department or branch under the organization. Chinese and English characters are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// Security
	OrganizationUnit *string `json:"OrganizationUnit,omitempty" xml:"OrganizationUnit,omitempty"`
	// The unique identifier of the root CA certificate.
	//
	//
	// > You can call [DescribeCACertificateList](https://help.aliyun.com/document_detail/465957.html) to query the unique identifiers of all CA certificates.
	//
	// example:
	//
	// 1a83bcbb89e562885e40aa0108f5****
	ParentIdentifier *string `json:"ParentIdentifier,omitempty" xml:"ParentIdentifier,omitempty"`
	// The path length constraint of the certificate. Default value: 0.
	//
	// example:
	//
	// 0
	PathLenConstraint *int32 `json:"PathLenConstraint,omitempty" xml:"PathLenConstraint,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-ae****vty
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// <props="china">The name of the province, municipality, or autonomous region where the organization is located. Chinese and English characters are supported.
	//
	// <props="intl">The name of the province or state where the organization is located. Chinese and English characters are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// Zhejiang
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// The list of tags.
	Tags []*CreateSubCACertificateRequestTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The validity period of the subordinate CA certificate. Unit: years.
	//
	// Set this parameter to a value from 5 to 10.
	//
	//
	// > The validity period of the subordinate CA certificate cannot exceed the validity period of the root CA certificate. You can call [DescribeCACertificate](https://help.aliyun.com/document_detail/465954.html) to query the validity period of the root CA certificate.
	//
	// This parameter is required.
	//
	// example:
	//
	// 5
	Years *int32 `json:"Years,omitempty" xml:"Years,omitempty"`
}

func (s CreateSubCACertificateRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSubCACertificateRequest) GoString() string {
	return s.String()
}

func (s *CreateSubCACertificateRequest) GetAlgorithm() *string {
	return s.Algorithm
}

func (s *CreateSubCACertificateRequest) GetCertMaxTime() *int32 {
	return s.CertMaxTime
}

func (s *CreateSubCACertificateRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateSubCACertificateRequest) GetCommonName() *string {
	return s.CommonName
}

func (s *CreateSubCACertificateRequest) GetCountryCode() *string {
	return s.CountryCode
}

func (s *CreateSubCACertificateRequest) GetCrlDay() *int32 {
	return s.CrlDay
}

func (s *CreateSubCACertificateRequest) GetEnableCrl() *bool {
	return s.EnableCrl
}

func (s *CreateSubCACertificateRequest) GetExtendedKeyUsages() []*string {
	return s.ExtendedKeyUsages
}

func (s *CreateSubCACertificateRequest) GetLocality() *string {
	return s.Locality
}

func (s *CreateSubCACertificateRequest) GetOrganization() *string {
	return s.Organization
}

func (s *CreateSubCACertificateRequest) GetOrganizationUnit() *string {
	return s.OrganizationUnit
}

func (s *CreateSubCACertificateRequest) GetParentIdentifier() *string {
	return s.ParentIdentifier
}

func (s *CreateSubCACertificateRequest) GetPathLenConstraint() *int32 {
	return s.PathLenConstraint
}

func (s *CreateSubCACertificateRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateSubCACertificateRequest) GetState() *string {
	return s.State
}

func (s *CreateSubCACertificateRequest) GetTags() []*CreateSubCACertificateRequestTags {
	return s.Tags
}

func (s *CreateSubCACertificateRequest) GetYears() *int32 {
	return s.Years
}

func (s *CreateSubCACertificateRequest) SetAlgorithm(v string) *CreateSubCACertificateRequest {
	s.Algorithm = &v
	return s
}

func (s *CreateSubCACertificateRequest) SetCertMaxTime(v int32) *CreateSubCACertificateRequest {
	s.CertMaxTime = &v
	return s
}

func (s *CreateSubCACertificateRequest) SetClientToken(v string) *CreateSubCACertificateRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateSubCACertificateRequest) SetCommonName(v string) *CreateSubCACertificateRequest {
	s.CommonName = &v
	return s
}

func (s *CreateSubCACertificateRequest) SetCountryCode(v string) *CreateSubCACertificateRequest {
	s.CountryCode = &v
	return s
}

func (s *CreateSubCACertificateRequest) SetCrlDay(v int32) *CreateSubCACertificateRequest {
	s.CrlDay = &v
	return s
}

func (s *CreateSubCACertificateRequest) SetEnableCrl(v bool) *CreateSubCACertificateRequest {
	s.EnableCrl = &v
	return s
}

func (s *CreateSubCACertificateRequest) SetExtendedKeyUsages(v []*string) *CreateSubCACertificateRequest {
	s.ExtendedKeyUsages = v
	return s
}

func (s *CreateSubCACertificateRequest) SetLocality(v string) *CreateSubCACertificateRequest {
	s.Locality = &v
	return s
}

func (s *CreateSubCACertificateRequest) SetOrganization(v string) *CreateSubCACertificateRequest {
	s.Organization = &v
	return s
}

func (s *CreateSubCACertificateRequest) SetOrganizationUnit(v string) *CreateSubCACertificateRequest {
	s.OrganizationUnit = &v
	return s
}

func (s *CreateSubCACertificateRequest) SetParentIdentifier(v string) *CreateSubCACertificateRequest {
	s.ParentIdentifier = &v
	return s
}

func (s *CreateSubCACertificateRequest) SetPathLenConstraint(v int32) *CreateSubCACertificateRequest {
	s.PathLenConstraint = &v
	return s
}

func (s *CreateSubCACertificateRequest) SetResourceGroupId(v string) *CreateSubCACertificateRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateSubCACertificateRequest) SetState(v string) *CreateSubCACertificateRequest {
	s.State = &v
	return s
}

func (s *CreateSubCACertificateRequest) SetTags(v []*CreateSubCACertificateRequestTags) *CreateSubCACertificateRequest {
	s.Tags = v
	return s
}

func (s *CreateSubCACertificateRequest) SetYears(v int32) *CreateSubCACertificateRequest {
	s.Years = &v
	return s
}

func (s *CreateSubCACertificateRequest) Validate() error {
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

type CreateSubCACertificateRequestTags struct {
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
	// test
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateSubCACertificateRequestTags) String() string {
	return dara.Prettify(s)
}

func (s CreateSubCACertificateRequestTags) GoString() string {
	return s.String()
}

func (s *CreateSubCACertificateRequestTags) GetKey() *string {
	return s.Key
}

func (s *CreateSubCACertificateRequestTags) GetValue() *string {
	return s.Value
}

func (s *CreateSubCACertificateRequestTags) SetKey(v string) *CreateSubCACertificateRequestTags {
	s.Key = &v
	return s
}

func (s *CreateSubCACertificateRequestTags) SetValue(v string) *CreateSubCACertificateRequestTags {
	s.Value = &v
	return s
}

func (s *CreateSubCACertificateRequestTags) Validate() error {
	return dara.Validate(s)
}
