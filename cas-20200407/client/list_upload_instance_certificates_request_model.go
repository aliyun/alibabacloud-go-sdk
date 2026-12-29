// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUploadInstanceCertificatesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCertificateStatus(v string) *ListUploadInstanceCertificatesRequest
	GetCertificateStatus() *string
	SetInstanceId(v string) *ListUploadInstanceCertificatesRequest
	GetInstanceId() *string
	SetMaxResults(v int32) *ListUploadInstanceCertificatesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListUploadInstanceCertificatesRequest
	GetNextToken() *string
	SetResourceGroupId(v string) *ListUploadInstanceCertificatesRequest
	GetResourceGroupId() *string
}

type ListUploadInstanceCertificatesRequest struct {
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
	// The identifier of the upload instance after uploaded certificate hosting is enabled.
	//
	// example:
	//
	// cas_dv-cn-123
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The maximum number of entries to return for the current request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token used to start the next query. If NextToken is empty, no more results are available.
	//
	// example:
	//
	// 1d2db86sca4384811e0b5e8707e68181f
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The ID of the resource group. You can obtain the ID by calling the [ListResources](https://help.aliyun.com/document_detail/2716559.html) operation.
	//
	// example:
	//
	// rg-ae******4wia
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
}

func (s ListUploadInstanceCertificatesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListUploadInstanceCertificatesRequest) GoString() string {
	return s.String()
}

func (s *ListUploadInstanceCertificatesRequest) GetCertificateStatus() *string {
	return s.CertificateStatus
}

func (s *ListUploadInstanceCertificatesRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListUploadInstanceCertificatesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListUploadInstanceCertificatesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListUploadInstanceCertificatesRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListUploadInstanceCertificatesRequest) SetCertificateStatus(v string) *ListUploadInstanceCertificatesRequest {
	s.CertificateStatus = &v
	return s
}

func (s *ListUploadInstanceCertificatesRequest) SetInstanceId(v string) *ListUploadInstanceCertificatesRequest {
	s.InstanceId = &v
	return s
}

func (s *ListUploadInstanceCertificatesRequest) SetMaxResults(v int32) *ListUploadInstanceCertificatesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListUploadInstanceCertificatesRequest) SetNextToken(v string) *ListUploadInstanceCertificatesRequest {
	s.NextToken = &v
	return s
}

func (s *ListUploadInstanceCertificatesRequest) SetResourceGroupId(v string) *ListUploadInstanceCertificatesRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListUploadInstanceCertificatesRequest) Validate() error {
	return dara.Validate(s)
}
