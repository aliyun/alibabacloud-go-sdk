// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUploadInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCertificateStatus(v string) *ListUploadInstancesRequest
	GetCertificateStatus() *string
	SetKeyword(v string) *ListUploadInstancesRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListUploadInstancesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListUploadInstancesRequest
	GetNextToken() *string
	SetResourceGroupId(v string) *ListUploadInstancesRequest
	GetResourceGroupId() *string
	SetTrusteeFlag(v int32) *ListUploadInstancesRequest
	GetTrusteeFlag() *int32
}

type ListUploadInstancesRequest struct {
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
	// The keyword for fuzzy match. The keyword matches domain names, instance names, or corresponding resource IDs.
	//
	// example:
	//
	// cert-instanceId
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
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
	// The ID of the resource group.
	//
	// example:
	//
	// rg-aek****wia
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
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
}

func (s ListUploadInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListUploadInstancesRequest) GoString() string {
	return s.String()
}

func (s *ListUploadInstancesRequest) GetCertificateStatus() *string {
	return s.CertificateStatus
}

func (s *ListUploadInstancesRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListUploadInstancesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListUploadInstancesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListUploadInstancesRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListUploadInstancesRequest) GetTrusteeFlag() *int32 {
	return s.TrusteeFlag
}

func (s *ListUploadInstancesRequest) SetCertificateStatus(v string) *ListUploadInstancesRequest {
	s.CertificateStatus = &v
	return s
}

func (s *ListUploadInstancesRequest) SetKeyword(v string) *ListUploadInstancesRequest {
	s.Keyword = &v
	return s
}

func (s *ListUploadInstancesRequest) SetMaxResults(v int32) *ListUploadInstancesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListUploadInstancesRequest) SetNextToken(v string) *ListUploadInstancesRequest {
	s.NextToken = &v
	return s
}

func (s *ListUploadInstancesRequest) SetResourceGroupId(v string) *ListUploadInstancesRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListUploadInstancesRequest) SetTrusteeFlag(v int32) *ListUploadInstancesRequest {
	s.TrusteeFlag = &v
	return s
}

func (s *ListUploadInstancesRequest) Validate() error {
	return dara.Validate(s)
}
