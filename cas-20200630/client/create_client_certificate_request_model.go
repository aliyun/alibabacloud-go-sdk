// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateClientCertificateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAfterTime(v int64) *CreateClientCertificateRequest
	GetAfterTime() *int64
	SetAlgorithm(v string) *CreateClientCertificateRequest
	GetAlgorithm() *string
	SetAliasName(v string) *CreateClientCertificateRequest
	GetAliasName() *string
	SetAsynchronousFlag(v bool) *CreateClientCertificateRequest
	GetAsynchronousFlag() *bool
	SetBeforeTime(v int64) *CreateClientCertificateRequest
	GetBeforeTime() *int64
	SetClientToken(v string) *CreateClientCertificateRequest
	GetClientToken() *string
	SetCommonName(v string) *CreateClientCertificateRequest
	GetCommonName() *string
	SetCountry(v string) *CreateClientCertificateRequest
	GetCountry() *string
	SetCustomIdentifier(v string) *CreateClientCertificateRequest
	GetCustomIdentifier() *string
	SetDays(v int32) *CreateClientCertificateRequest
	GetDays() *int32
	SetEnableCrl(v int64) *CreateClientCertificateRequest
	GetEnableCrl() *int64
	SetImmediately(v int32) *CreateClientCertificateRequest
	GetImmediately() *int32
	SetLocality(v string) *CreateClientCertificateRequest
	GetLocality() *string
	SetMonths(v int32) *CreateClientCertificateRequest
	GetMonths() *int32
	SetOrganization(v string) *CreateClientCertificateRequest
	GetOrganization() *string
	SetOrganizationUnit(v string) *CreateClientCertificateRequest
	GetOrganizationUnit() *string
	SetParentIdentifier(v string) *CreateClientCertificateRequest
	GetParentIdentifier() *string
	SetResourceGroupId(v string) *CreateClientCertificateRequest
	GetResourceGroupId() *string
	SetSanType(v int32) *CreateClientCertificateRequest
	GetSanType() *int32
	SetSanValue(v string) *CreateClientCertificateRequest
	GetSanValue() *string
	SetState(v string) *CreateClientCertificateRequest
	GetState() *string
	SetTags(v []*CreateClientCertificateRequestTags) *CreateClientCertificateRequest
	GetTags() []*CreateClientCertificateRequestTags
	SetYears(v int32) *CreateClientCertificateRequest
	GetYears() *int32
}

type CreateClientCertificateRequest struct {
	// The expiration time of the client certificate. The value is a UNIX timestamp. Unit: seconds.
	//
	// >The **BeforeTime*	- and **AfterTime*	- parameters must be both empty or both specified.
	//
	// example:
	//
	// 1665819958
	AfterTime *int64 `json:"AfterTime,omitempty" xml:"AfterTime,omitempty"`
	// The key algorithm of the client certificate. The key algorithm is in the `<Encryption algorithm>_<Key length>` format. Valid values:
	//
	// - **RSA_1024**: Corresponds to the Sha256WithRSA signature algorithm.
	//
	// - **RSA_2048**: Corresponds to the Sha256WithRSA signature algorithm.
	//
	// - **RSA_4096**: Corresponds to the Sha256WithRSA signature algorithm.
	//
	// - **ECC_256**: Corresponds to the Sha256WithECDSA signature algorithm.
	//
	// - **ECC_384**: Corresponds to the Sha256WithECDSA signature algorithm.
	//
	// - **ECC_512**: Corresponds to the Sha256WithECDSA signature algorithm.
	//
	// - **SM2_256**: Corresponds to the SM3WithSM2 signature algorithm.
	//
	// The encryption algorithm of the client certificate must be the same as that of the subordinate CA certificate, but the key length can be different. For example, if the key algorithm of the subordinate CA certificate is RSA_2048, the key algorithm of the client certificate must be RSA_1024, RSA_2048, or RSA_4096.
	//
	// >You can call [DescribeCACertificate](https://help.aliyun.com/document_detail/465954.html) to query the key algorithm of the subordinate CA certificate.
	//
	// example:
	//
	// RSA_2048
	Algorithm *string `json:"Algorithm,omitempty" xml:"Algorithm,omitempty"`
	// The name of the issued certificate.
	//
	// example:
	//
	// cert-name
	AliasName *string `json:"AliasName,omitempty" xml:"AliasName,omitempty"`
	// The asynchronous processing flag. If you set this parameter to true, the backend service applies for the certificate asynchronously. After the request is submitted, you can call the ListClientCertificate operation to obtain the latest certificate.
	//
	// example:
	//
	// false
	AsynchronousFlag *bool `json:"AsynchronousFlag,omitempty" xml:"AsynchronousFlag,omitempty"`
	// The issuance time of the client certificate. The value is a UNIX timestamp. The default value is the time when you call this operation. Unit: seconds.
	//
	// >The **BeforeTime*	- and **AfterTime*	- parameters must be both empty or both specified.
	//
	// example:
	//
	// 1634283958
	BeforeTime *int64 `json:"BeforeTime,omitempty" xml:"BeforeTime,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, but you must ensure that it is unique among different requests. The token can contain only ASCII characters and cannot exceed 64 characters in length.
	//
	// example:
	//
	// create-client-cert-20261110-3a8f6c1d
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The name of the certificate subject. The subject of a client authentication certificate is typically a natural person, company, organization, or application. Enter the common name of the subject. Examples: Zhang San, Alibaba, Alibaba Cloud Cryptography Platform, and Tmall Genie.
	//
	// example:
	//
	// aliyun
	CommonName *string `json:"CommonName,omitempty" xml:"CommonName,omitempty"`
	// The country or region. Default value: CN.
	//
	// example:
	//
	// CN
	Country *string `json:"Country,omitempty" xml:"Country,omitempty"`
	// The custom identifier, which serves as a unique key.
	//
	// example:
	//
	// ****6bb538d538c70c01f81jh2****
	CustomIdentifier *string `json:"CustomIdentifier,omitempty" xml:"CustomIdentifier,omitempty"`
	// The validity period of the client certificate. Unit: days.
	//
	// The **Days**, **BeforeTime**, and **AfterTime*	- parameters cannot be left empty at the same time. The **BeforeTime*	- and **AfterTime*	- parameters must be both empty or both specified. The configuration instructions are as follows:
	//
	// - If you specify the **Days*	- parameter, you can choose to specify both the **BeforeTime*	- and **AfterTime*	- parameters or leave them empty.
	//
	// - If you do not specify the **Days*	- parameter, you must specify both the **BeforeTime*	- and **AfterTime*	- parameters.
	//
	// >- If you specify the **Days**, **BeforeTime**, and **AfterTime*	- parameters at the same time, the validity period of the client certificate is subject to the value of the **Days*	- parameter.
	//
	// - The validity period of the client certificate cannot exceed the validity period of the subordinate CA certificate. You can call [DescribeCACertificate](https://help.aliyun.com/document_detail/465954.html) to view the validity period of the subordinate CA certificate.
	//
	// example:
	//
	// 365
	Days *int32 `json:"Days,omitempty" xml:"Days,omitempty"`
	// Specifies whether to include the Certificate Revocation List (CRL) URL. Valid values:
	//
	// - **0**: No.
	//
	// - **1**: Yes.
	//
	// example:
	//
	// 1
	EnableCrl *int64 `json:"EnableCrl,omitempty" xml:"EnableCrl,omitempty"`
	// Specifies whether to immediately return the digital certificate. Valid values:
	//
	// - **0**: Does not return the certificate. This is the default value.
	//
	// - **1**: Returns the certificate.
	//
	// - **2**: Returns the certificate and its certificate chain.
	//
	// example:
	//
	// 1
	Immediately *int32 `json:"Immediately,omitempty" xml:"Immediately,omitempty"`
	// The name of the city where the organization is located. Chinese and English characters are supported. The default value is the name of the city where the organization of the subordinate CA certificate that issues the certificate is located.
	//
	// example:
	//
	// Hangzhou
	Locality *string `json:"Locality,omitempty" xml:"Locality,omitempty"`
	// The purchase duration of the certificate. Unit: months.
	//
	// example:
	//
	// 1
	Months *int32 `json:"Months,omitempty" xml:"Months,omitempty"`
	// The name of the organization. Default value: Alibaba Inc.
	//
	// example:
	//
	// Alibaba Cloud
	Organization *string `json:"Organization,omitempty" xml:"Organization,omitempty"`
	// The name of the organizational unit. Default value: Aliyun CDN.
	//
	// example:
	//
	// IT
	OrganizationUnit *string `json:"OrganizationUnit,omitempty" xml:"OrganizationUnit,omitempty"`
	// The unique identifier of the subordinate CA certificate that issues the certificate. The private CA instance (PrivateCaInstanceId) bound to the subordinate CA must be valid and not expired.
	//
	// >You can call [DescribeCACertificateList] to query the unique identifier of the subordinate CA certificate.
	//
	// example:
	//
	// 273ae6bb538d538c70c01f81jh2****
	ParentIdentifier *string `json:"ParentIdentifier,omitempty" xml:"ParentIdentifier,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-aek****wia
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The type of the Subject Alternative Name (SAN) extension supported by the client certificate. Valid values:
	//
	// - **1**: Email address.
	//
	// - **6**: Uniform Resource Identifier (URI).
	//
	// example:
	//
	// 1
	SanType *int32 `json:"SanType,omitempty" xml:"SanType,omitempty"`
	// The specific extension information of the client certificate. You can specify multiple extensions. Separate multiple extensions with commas (,).
	//
	// example:
	//
	// somebody@example.com
	SanValue *string `json:"SanValue,omitempty" xml:"SanValue,omitempty"`
	// <props="china">The name of the province, municipality, or autonomous region where the organization is located. Chinese and English characters are supported. The default value is the name of the province, municipality, or autonomous region where the organization of the subordinate CA certificate that issues the certificate is located.
	//
	// <props="intl">The name of the province or state where the organization is located. Chinese and English characters are supported. The default value is the name of the province or state where the organization of the subordinate CA certificate that issues the certificate is located.
	//
	// example:
	//
	// Zhejiang
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// The list of tags.
	Tags []*CreateClientCertificateRequestTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The purchase duration of the certificate. Unit: years.
	//
	// example:
	//
	// 5
	Years *int32 `json:"Years,omitempty" xml:"Years,omitempty"`
}

func (s CreateClientCertificateRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateClientCertificateRequest) GoString() string {
	return s.String()
}

func (s *CreateClientCertificateRequest) GetAfterTime() *int64 {
	return s.AfterTime
}

func (s *CreateClientCertificateRequest) GetAlgorithm() *string {
	return s.Algorithm
}

func (s *CreateClientCertificateRequest) GetAliasName() *string {
	return s.AliasName
}

func (s *CreateClientCertificateRequest) GetAsynchronousFlag() *bool {
	return s.AsynchronousFlag
}

func (s *CreateClientCertificateRequest) GetBeforeTime() *int64 {
	return s.BeforeTime
}

func (s *CreateClientCertificateRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateClientCertificateRequest) GetCommonName() *string {
	return s.CommonName
}

func (s *CreateClientCertificateRequest) GetCountry() *string {
	return s.Country
}

func (s *CreateClientCertificateRequest) GetCustomIdentifier() *string {
	return s.CustomIdentifier
}

func (s *CreateClientCertificateRequest) GetDays() *int32 {
	return s.Days
}

func (s *CreateClientCertificateRequest) GetEnableCrl() *int64 {
	return s.EnableCrl
}

func (s *CreateClientCertificateRequest) GetImmediately() *int32 {
	return s.Immediately
}

func (s *CreateClientCertificateRequest) GetLocality() *string {
	return s.Locality
}

func (s *CreateClientCertificateRequest) GetMonths() *int32 {
	return s.Months
}

func (s *CreateClientCertificateRequest) GetOrganization() *string {
	return s.Organization
}

func (s *CreateClientCertificateRequest) GetOrganizationUnit() *string {
	return s.OrganizationUnit
}

func (s *CreateClientCertificateRequest) GetParentIdentifier() *string {
	return s.ParentIdentifier
}

func (s *CreateClientCertificateRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateClientCertificateRequest) GetSanType() *int32 {
	return s.SanType
}

func (s *CreateClientCertificateRequest) GetSanValue() *string {
	return s.SanValue
}

func (s *CreateClientCertificateRequest) GetState() *string {
	return s.State
}

func (s *CreateClientCertificateRequest) GetTags() []*CreateClientCertificateRequestTags {
	return s.Tags
}

func (s *CreateClientCertificateRequest) GetYears() *int32 {
	return s.Years
}

func (s *CreateClientCertificateRequest) SetAfterTime(v int64) *CreateClientCertificateRequest {
	s.AfterTime = &v
	return s
}

func (s *CreateClientCertificateRequest) SetAlgorithm(v string) *CreateClientCertificateRequest {
	s.Algorithm = &v
	return s
}

func (s *CreateClientCertificateRequest) SetAliasName(v string) *CreateClientCertificateRequest {
	s.AliasName = &v
	return s
}

func (s *CreateClientCertificateRequest) SetAsynchronousFlag(v bool) *CreateClientCertificateRequest {
	s.AsynchronousFlag = &v
	return s
}

func (s *CreateClientCertificateRequest) SetBeforeTime(v int64) *CreateClientCertificateRequest {
	s.BeforeTime = &v
	return s
}

func (s *CreateClientCertificateRequest) SetClientToken(v string) *CreateClientCertificateRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateClientCertificateRequest) SetCommonName(v string) *CreateClientCertificateRequest {
	s.CommonName = &v
	return s
}

func (s *CreateClientCertificateRequest) SetCountry(v string) *CreateClientCertificateRequest {
	s.Country = &v
	return s
}

func (s *CreateClientCertificateRequest) SetCustomIdentifier(v string) *CreateClientCertificateRequest {
	s.CustomIdentifier = &v
	return s
}

func (s *CreateClientCertificateRequest) SetDays(v int32) *CreateClientCertificateRequest {
	s.Days = &v
	return s
}

func (s *CreateClientCertificateRequest) SetEnableCrl(v int64) *CreateClientCertificateRequest {
	s.EnableCrl = &v
	return s
}

func (s *CreateClientCertificateRequest) SetImmediately(v int32) *CreateClientCertificateRequest {
	s.Immediately = &v
	return s
}

func (s *CreateClientCertificateRequest) SetLocality(v string) *CreateClientCertificateRequest {
	s.Locality = &v
	return s
}

func (s *CreateClientCertificateRequest) SetMonths(v int32) *CreateClientCertificateRequest {
	s.Months = &v
	return s
}

func (s *CreateClientCertificateRequest) SetOrganization(v string) *CreateClientCertificateRequest {
	s.Organization = &v
	return s
}

func (s *CreateClientCertificateRequest) SetOrganizationUnit(v string) *CreateClientCertificateRequest {
	s.OrganizationUnit = &v
	return s
}

func (s *CreateClientCertificateRequest) SetParentIdentifier(v string) *CreateClientCertificateRequest {
	s.ParentIdentifier = &v
	return s
}

func (s *CreateClientCertificateRequest) SetResourceGroupId(v string) *CreateClientCertificateRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateClientCertificateRequest) SetSanType(v int32) *CreateClientCertificateRequest {
	s.SanType = &v
	return s
}

func (s *CreateClientCertificateRequest) SetSanValue(v string) *CreateClientCertificateRequest {
	s.SanValue = &v
	return s
}

func (s *CreateClientCertificateRequest) SetState(v string) *CreateClientCertificateRequest {
	s.State = &v
	return s
}

func (s *CreateClientCertificateRequest) SetTags(v []*CreateClientCertificateRequestTags) *CreateClientCertificateRequest {
	s.Tags = v
	return s
}

func (s *CreateClientCertificateRequest) SetYears(v int32) *CreateClientCertificateRequest {
	s.Years = &v
	return s
}

func (s *CreateClientCertificateRequest) Validate() error {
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

type CreateClientCertificateRequestTags struct {
	// The tag key.
	//
	// example:
	//
	// account
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// 1
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateClientCertificateRequestTags) String() string {
	return dara.Prettify(s)
}

func (s CreateClientCertificateRequestTags) GoString() string {
	return s.String()
}

func (s *CreateClientCertificateRequestTags) GetKey() *string {
	return s.Key
}

func (s *CreateClientCertificateRequestTags) GetValue() *string {
	return s.Value
}

func (s *CreateClientCertificateRequestTags) SetKey(v string) *CreateClientCertificateRequestTags {
	s.Key = &v
	return s
}

func (s *CreateClientCertificateRequestTags) SetValue(v string) *CreateClientCertificateRequestTags {
	s.Value = &v
	return s
}

func (s *CreateClientCertificateRequestTags) Validate() error {
	return dara.Validate(s)
}
