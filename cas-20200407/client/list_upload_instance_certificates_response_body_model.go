// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUploadInstanceCertificatesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCertificateList(v []*ListUploadInstanceCertificatesResponseBodyCertificateList) *ListUploadInstanceCertificatesResponseBody
	GetCertificateList() []*ListUploadInstanceCertificatesResponseBodyCertificateList
	SetMaxResults(v int32) *ListUploadInstanceCertificatesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListUploadInstanceCertificatesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListUploadInstanceCertificatesResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *ListUploadInstanceCertificatesResponseBody
	GetTotalCount() *int64
}

type ListUploadInstanceCertificatesResponseBody struct {
	// The certificate information.
	CertificateList []*ListUploadInstanceCertificatesResponseBodyCertificateList `json:"CertificateList,omitempty" xml:"CertificateList,omitempty" type:"Repeated"`
	// The maximum number of entries to return per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token for the next query. If NextToken is empty, no more results are available.
	//
	// example:
	//
	// 1d2db86sca4384811e0b5e8707e68181f
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// EECA10D5-BD0F-4EF1-B3EA-B4578E5C6F8E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of certificate instances.
	//
	// example:
	//
	// 10
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListUploadInstanceCertificatesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListUploadInstanceCertificatesResponseBody) GoString() string {
	return s.String()
}

func (s *ListUploadInstanceCertificatesResponseBody) GetCertificateList() []*ListUploadInstanceCertificatesResponseBodyCertificateList {
	return s.CertificateList
}

func (s *ListUploadInstanceCertificatesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListUploadInstanceCertificatesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListUploadInstanceCertificatesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListUploadInstanceCertificatesResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListUploadInstanceCertificatesResponseBody) SetCertificateList(v []*ListUploadInstanceCertificatesResponseBodyCertificateList) *ListUploadInstanceCertificatesResponseBody {
	s.CertificateList = v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBody) SetMaxResults(v int32) *ListUploadInstanceCertificatesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBody) SetNextToken(v string) *ListUploadInstanceCertificatesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBody) SetRequestId(v string) *ListUploadInstanceCertificatesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBody) SetTotalCount(v int64) *ListUploadInstanceCertificatesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBody) Validate() error {
	if s.CertificateList != nil {
		for _, item := range s.CertificateList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListUploadInstanceCertificatesResponseBodyCertificateList struct {
	// The encryption algorithm type of the certificate. Valid values:
	//
	// - **RSA**: RSA algorithm.
	//
	// - **ECC**: ECC algorithm.
	//
	// - **SM2**: SM2 algorithm.
	//
	// example:
	//
	// RSA
	Algorithm *string `json:"Algorithm,omitempty" xml:"Algorithm,omitempty"`
	// The global certificate ID. The format is Certificate ID + "-" + Site region ID. This ID is commonly used across various Alibaba Cloud services.
	//
	// - For the China site, the format is Certificate ID + "-cn-hangzhou".
	//
	// - For the International site, the format is Certificate ID + "-ap-southeast-1".
	//
	// For example, if the certificate ID is 123, the CertIdentifier for the China site is "123-cn-hangzhou", and the CertIdentifier for the International site is "123-ap-southeast-1".
	//
	// example:
	//
	// 21589515-cn-hangzhou
	CertIdentifier *string `json:"CertIdentifier,omitempty" xml:"CertIdentifier,omitempty"`
	// The ID of the certificate.
	//
	// example:
	//
	// 17281539
	CertificateId *string `json:"CertificateId,omitempty" xml:"CertificateId,omitempty"`
	// The name of the certificate.
	//
	// example:
	//
	// test
	CertificateName *string `json:"CertificateName,omitempty" xml:"CertificateName,omitempty"`
	// The SHA value of the certificate.
	//
	// example:
	//
	// 1d2db86sca4384811e0b5e8707e68181f
	CertificateSha *string `json:"CertificateSha,omitempty" xml:"CertificateSha,omitempty"`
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
	// The common name of the certificate.
	//
	// example:
	//
	// aliyun.com
	CommonName *string `json:"CommonName,omitempty" xml:"CommonName,omitempty"`
	// The domain names bound to the certificate. Multiple domain names are separated by commas.
	//
	// example:
	//
	// test.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// Indicates whether the certificate has a private key. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	ExistPrivateKey *bool `json:"ExistPrivateKey,omitempty" xml:"ExistPrivateKey,omitempty"`
	// The public key fingerprint.
	//
	// example:
	//
	// 123
	FingerPrint *string `json:"FingerPrint,omitempty" xml:"FingerPrint,omitempty"`
	// The certificate instance ID.
	//
	// example:
	//
	// cas-cn-v***
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The certificate issuer.
	//
	// example:
	//
	// DigiCert
	Issuer *string `json:"Issuer,omitempty" xml:"Issuer,omitempty"`
	// The key length of the algorithm.
	//
	// - The length of the RSA algorithm is typically 2048, 3072, or 4096 bits.
	//
	// - The length of the ECC and SM2 algorithms is typically 256 bits.
	//
	// example:
	//
	// 2048
	KeySize *int32 `json:"KeySize,omitempty" xml:"KeySize,omitempty"`
	// The end time of the certificate validity period.
	//
	// example:
	//
	// 1749580567000
	NotAfter *int64 `json:"NotAfter,omitempty" xml:"NotAfter,omitempty"`
	// The start time of the certificate validity period.
	//
	// example:
	//
	// 1760745600000
	NotBefore *int64 `json:"NotBefore,omitempty" xml:"NotBefore,omitempty"`
	// The certificate sequence number. This parameter is returned when the input parameter OrderType is set to CERT or UPLOAD.
	//
	// example:
	//
	// 5e0f82eb73aae74e4017d637994640ee
	SerialNo *string `json:"SerialNo,omitempty" xml:"SerialNo,omitempty"`
	// The branch name, tag name, or commit version.
	//
	// example:
	//
	// g_master
	Sha *string `json:"Sha,omitempty" xml:"Sha,omitempty"`
	// The signature algorithm of the certificate.
	//
	// example:
	//
	// SHA256WITHRSA
	SignAlgorithm *string `json:"SignAlgorithm,omitempty" xml:"SignAlgorithm,omitempty"`
	// The subject alternative names of the certificate.
	SubjectAlternativeNames []*string `json:"SubjectAlternativeNames,omitempty" xml:"SubjectAlternativeNames,omitempty" type:"Repeated"`
	// The cloud services.
	UsingProductList []*string `json:"UsingProductList,omitempty" xml:"UsingProductList,omitempty" type:"Repeated"`
}

func (s ListUploadInstanceCertificatesResponseBodyCertificateList) String() string {
	return dara.Prettify(s)
}

func (s ListUploadInstanceCertificatesResponseBodyCertificateList) GoString() string {
	return s.String()
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetAlgorithm() *string {
	return s.Algorithm
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetCertIdentifier() *string {
	return s.CertIdentifier
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetCertificateId() *string {
	return s.CertificateId
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetCertificateName() *string {
	return s.CertificateName
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetCertificateSha() *string {
	return s.CertificateSha
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetCertificateStatus() *string {
	return s.CertificateStatus
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetCommonName() *string {
	return s.CommonName
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetDomain() *string {
	return s.Domain
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetExistPrivateKey() *bool {
	return s.ExistPrivateKey
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetFingerPrint() *string {
	return s.FingerPrint
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetIssuer() *string {
	return s.Issuer
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetKeySize() *int32 {
	return s.KeySize
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetNotAfter() *int64 {
	return s.NotAfter
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetNotBefore() *int64 {
	return s.NotBefore
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetSerialNo() *string {
	return s.SerialNo
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetSha() *string {
	return s.Sha
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetSignAlgorithm() *string {
	return s.SignAlgorithm
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetSubjectAlternativeNames() []*string {
	return s.SubjectAlternativeNames
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) GetUsingProductList() []*string {
	return s.UsingProductList
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetAlgorithm(v string) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.Algorithm = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetCertIdentifier(v string) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.CertIdentifier = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetCertificateId(v string) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.CertificateId = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetCertificateName(v string) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.CertificateName = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetCertificateSha(v string) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.CertificateSha = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetCertificateStatus(v string) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.CertificateStatus = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetCommonName(v string) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.CommonName = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetDomain(v string) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.Domain = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetExistPrivateKey(v bool) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.ExistPrivateKey = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetFingerPrint(v string) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.FingerPrint = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetInstanceId(v string) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.InstanceId = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetIssuer(v string) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.Issuer = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetKeySize(v int32) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.KeySize = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetNotAfter(v int64) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.NotAfter = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetNotBefore(v int64) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.NotBefore = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetSerialNo(v string) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.SerialNo = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetSha(v string) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.Sha = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetSignAlgorithm(v string) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.SignAlgorithm = &v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetSubjectAlternativeNames(v []*string) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.SubjectAlternativeNames = v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) SetUsingProductList(v []*string) *ListUploadInstanceCertificatesResponseBodyCertificateList {
	s.UsingProductList = v
	return s
}

func (s *ListUploadInstanceCertificatesResponseBodyCertificateList) Validate() error {
	return dara.Validate(s)
}
