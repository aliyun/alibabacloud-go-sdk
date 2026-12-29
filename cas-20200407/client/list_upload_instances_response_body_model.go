// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUploadInstancesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceList(v []*ListUploadInstancesResponseBodyInstanceList) *ListUploadInstancesResponseBody
	GetInstanceList() []*ListUploadInstancesResponseBodyInstanceList
	SetMaxResults(v int32) *ListUploadInstancesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListUploadInstancesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListUploadInstancesResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *ListUploadInstancesResponseBody
	GetTotalCount() *int64
}

type ListUploadInstancesResponseBody struct {
	// The instances.
	InstanceList []*ListUploadInstancesResponseBodyInstanceList `json:"InstanceList,omitempty" xml:"InstanceList,omitempty" type:"Repeated"`
	// The maximum number of entries to return per page. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token used to start the next query. An empty value indicates that no more results are available.
	//
	// example:
	//
	// 1d2db86sca4384811e0b5e8707e68181f
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 5D97F21E-2B95-4EA9-8A9B-2759E04A5B4C
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries returned.
	//
	// example:
	//
	// 23
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListUploadInstancesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListUploadInstancesResponseBody) GoString() string {
	return s.String()
}

func (s *ListUploadInstancesResponseBody) GetInstanceList() []*ListUploadInstancesResponseBodyInstanceList {
	return s.InstanceList
}

func (s *ListUploadInstancesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListUploadInstancesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListUploadInstancesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListUploadInstancesResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListUploadInstancesResponseBody) SetInstanceList(v []*ListUploadInstancesResponseBodyInstanceList) *ListUploadInstancesResponseBody {
	s.InstanceList = v
	return s
}

func (s *ListUploadInstancesResponseBody) SetMaxResults(v int32) *ListUploadInstancesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListUploadInstancesResponseBody) SetNextToken(v string) *ListUploadInstancesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListUploadInstancesResponseBody) SetRequestId(v string) *ListUploadInstancesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListUploadInstancesResponseBody) SetTotalCount(v int64) *ListUploadInstancesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListUploadInstancesResponseBody) Validate() error {
	if s.InstanceList != nil {
		for _, item := range s.InstanceList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListUploadInstancesResponseBodyInstanceList struct {
	// The key algorithm used for the CSR. Valid values: RSA, ECC, and SM2.
	//
	// example:
	//
	// RSA_2048
	Algorithm *string `json:"Algorithm,omitempty" xml:"Algorithm,omitempty"`
	// All domain names.
	//
	// example:
	//
	// *.zlketang.com,zlketang.com
	AllDomain *string `json:"AllDomain,omitempty" xml:"AllDomain,omitempty"`
	// The CA brand. Valid values: WoSign, CFCA, DigiCert, GeoTrust, GlobalSign, vTrus, and Alibaba.
	//
	// example:
	//
	// DigiCert
	Brand *string `json:"Brand,omitempty" xml:"Brand,omitempty"`
	// The ID of the certificate.
	//
	// example:
	//
	// 18541349
	CertificateId *int64 `json:"CertificateId,omitempty" xml:"CertificateId,omitempty"`
	// The name of the certificate.
	//
	// example:
	//
	// cert-13216408
	CertificateName *string `json:"CertificateName,omitempty" xml:"CertificateName,omitempty"`
	// The status of the certificate. Valid values:
	//
	// - **issued**: Issued.
	//
	// - **revoked**: Revoked.
	//
	// - **willExpire**: Expiring soon.
	//
	// - **expired**: Expired.
	//
	// example:
	//
	// issued
	CertificateStatus *string `json:"CertificateStatus,omitempty" xml:"CertificateStatus,omitempty"`
	// The domain name bound to the certificate.
	//
	// example:
	//
	// test.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// The ID of the instance.
	//
	// example:
	//
	// cas_dv-cn-123
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The issuer.
	//
	// example:
	//
	// Sectigo Limited
	Issuer *string `json:"Issuer,omitempty" xml:"Issuer,omitempty"`
	// The key length.
	//
	// - For the RSA algorithm, the key length is typically 2048, 3072, or 4096.
	//
	// - For the ECC and SM2 algorithms, the key length is typically 256.
	//
	// example:
	//
	// 2048
	KeySize *int32 `json:"KeySize,omitempty" xml:"KeySize,omitempty"`
	// The name of the contact.
	//
	// example:
	//
	// Wang Ao
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The end time of the certificate validity period.
	//
	// example:
	//
	// 1800143999000
	NotAfter *int64 `json:"NotAfter,omitempty" xml:"NotAfter,omitempty"`
	// The start time of the certificate validity period.
	//
	// example:
	//
	// 1774848538000
	NotBefore *int64 `json:"NotBefore,omitempty" xml:"NotBefore,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// 123
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The Subject Alternative Names (SANs) of the certificate.
	//
	// example:
	//
	// 2019052465390263.ao.yrt-tech.com,www.2019052465390263.ao.yrt-tech.com
	Sans *string `json:"Sans,omitempty" xml:"Sans,omitempty"`
	// The instance status. Valid values:
	//
	// - **inactive**: Pending use.
	//
	// - **pending**: Under review. The latest certificate is committed for review.
	//
	// - **willExpire**: Expiring soon.
	//
	// - **expired**: Expired.
	//
	// - **refund**: Refunded.
	//
	// - **normal**: Normal.
	//
	// - **closed**: Shutdown and unavailable.
	//
	// example:
	//
	// inactive
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// Specifies whether hosting is enabled. Valid values:
	//
	// - 1: Yes.
	//
	// - 0: No.
	//
	// example:
	//
	// 1
	TrusteeFlag *int32 `json:"TrusteeFlag,omitempty" xml:"TrusteeFlag,omitempty"`
	// The number of cloud services where the certificate is deployed.
	//
	// example:
	//
	// 20
	UpdatedCount *int32 `json:"UpdatedCount,omitempty" xml:"UpdatedCount,omitempty"`
	// The primary key of the uploaded instance.
	//
	// example:
	//
	// 17893
	UploadInstanceId *int64 `json:"UploadInstanceId,omitempty" xml:"UploadInstanceId,omitempty"`
}

func (s ListUploadInstancesResponseBodyInstanceList) String() string {
	return dara.Prettify(s)
}

func (s ListUploadInstancesResponseBodyInstanceList) GoString() string {
	return s.String()
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetAlgorithm() *string {
	return s.Algorithm
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetAllDomain() *string {
	return s.AllDomain
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetBrand() *string {
	return s.Brand
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetCertificateId() *int64 {
	return s.CertificateId
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetCertificateName() *string {
	return s.CertificateName
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetCertificateStatus() *string {
	return s.CertificateStatus
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetDomain() *string {
	return s.Domain
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetIssuer() *string {
	return s.Issuer
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetKeySize() *int32 {
	return s.KeySize
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetName() *string {
	return s.Name
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetNotAfter() *int64 {
	return s.NotAfter
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetNotBefore() *int64 {
	return s.NotBefore
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetSans() *string {
	return s.Sans
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetStatus() *string {
	return s.Status
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetTrusteeFlag() *int32 {
	return s.TrusteeFlag
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetUpdatedCount() *int32 {
	return s.UpdatedCount
}

func (s *ListUploadInstancesResponseBodyInstanceList) GetUploadInstanceId() *int64 {
	return s.UploadInstanceId
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetAlgorithm(v string) *ListUploadInstancesResponseBodyInstanceList {
	s.Algorithm = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetAllDomain(v string) *ListUploadInstancesResponseBodyInstanceList {
	s.AllDomain = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetBrand(v string) *ListUploadInstancesResponseBodyInstanceList {
	s.Brand = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetCertificateId(v int64) *ListUploadInstancesResponseBodyInstanceList {
	s.CertificateId = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetCertificateName(v string) *ListUploadInstancesResponseBodyInstanceList {
	s.CertificateName = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetCertificateStatus(v string) *ListUploadInstancesResponseBodyInstanceList {
	s.CertificateStatus = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetDomain(v string) *ListUploadInstancesResponseBodyInstanceList {
	s.Domain = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetInstanceId(v string) *ListUploadInstancesResponseBodyInstanceList {
	s.InstanceId = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetIssuer(v string) *ListUploadInstancesResponseBodyInstanceList {
	s.Issuer = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetKeySize(v int32) *ListUploadInstancesResponseBodyInstanceList {
	s.KeySize = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetName(v string) *ListUploadInstancesResponseBodyInstanceList {
	s.Name = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetNotAfter(v int64) *ListUploadInstancesResponseBodyInstanceList {
	s.NotAfter = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetNotBefore(v int64) *ListUploadInstancesResponseBodyInstanceList {
	s.NotBefore = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetResourceGroupId(v string) *ListUploadInstancesResponseBodyInstanceList {
	s.ResourceGroupId = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetSans(v string) *ListUploadInstancesResponseBodyInstanceList {
	s.Sans = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetStatus(v string) *ListUploadInstancesResponseBodyInstanceList {
	s.Status = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetTrusteeFlag(v int32) *ListUploadInstancesResponseBodyInstanceList {
	s.TrusteeFlag = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetUpdatedCount(v int32) *ListUploadInstancesResponseBodyInstanceList {
	s.UpdatedCount = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) SetUploadInstanceId(v int64) *ListUploadInstancesResponseBodyInstanceList {
	s.UploadInstanceId = &v
	return s
}

func (s *ListUploadInstancesResponseBodyInstanceList) Validate() error {
	return dara.Validate(s)
}
