// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVpcRelatedTransitRouterAttachmentsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListVpcRelatedTransitRouterAttachmentsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListVpcRelatedTransitRouterAttachmentsRequest
	GetNextToken() *string
	SetOwnerAccount(v string) *ListVpcRelatedTransitRouterAttachmentsRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *ListVpcRelatedTransitRouterAttachmentsRequest
	GetOwnerId() *int64
	SetRegionId(v string) *ListVpcRelatedTransitRouterAttachmentsRequest
	GetRegionId() *string
	SetResourceId(v string) *ListVpcRelatedTransitRouterAttachmentsRequest
	GetResourceId() *string
	SetResourceOwnerAccount(v string) *ListVpcRelatedTransitRouterAttachmentsRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *ListVpcRelatedTransitRouterAttachmentsRequest
	GetResourceOwnerId() *int64
	SetStatus(v string) *ListVpcRelatedTransitRouterAttachmentsRequest
	GetStatus() *string
	SetTrInstanceId(v string) *ListVpcRelatedTransitRouterAttachmentsRequest
	GetTrInstanceId() *string
	SetTransitRouterAttachmentId(v string) *ListVpcRelatedTransitRouterAttachmentsRequest
	GetTransitRouterAttachmentId() *string
}

type ListVpcRelatedTransitRouterAttachmentsRequest struct {
	// The maximum number of entries to return per page in a paged query. Valid values: 1 to 100. Default value: 100.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The paging token for a paged query. For the first query, you can omit this parameter or pass an empty character string. To query the next page, pass the non-empty NextToken returned in the previous response as is. Do not construct or modify the token.
	//
	// example:
	//
	// 97c506063332b770****************
	NextToken    *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The ID of the region where the transit router is deployed. The example value cn-shanghai applies to the China (Shanghai) region.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the virtual private cloud (VPC) instance for which you want to query associated connections.
	//
	// This parameter is required.
	//
	// example:
	//
	// vpc-hn3d********ml8i43
	ResourceId           *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The status used to filter transit router connections.
	//
	// example:
	//
	// Attached
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the transit router instance used to filter connections.
	//
	// example:
	//
	// tr-hn3i********aau
	TrInstanceId *string `json:"TrInstanceId,omitempty" xml:"TrInstanceId,omitempty"`
	// The ID of the transit router connection to query.
	//
	// example:
	//
	// tr-attach-l6nm********q4dil
	TransitRouterAttachmentId *string `json:"TransitRouterAttachmentId,omitempty" xml:"TransitRouterAttachmentId,omitempty"`
}

func (s ListVpcRelatedTransitRouterAttachmentsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListVpcRelatedTransitRouterAttachmentsRequest) GoString() string {
	return s.String()
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) GetResourceId() *string {
	return s.ResourceId
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) GetTrInstanceId() *string {
	return s.TrInstanceId
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) GetTransitRouterAttachmentId() *string {
	return s.TransitRouterAttachmentId
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) SetMaxResults(v int32) *ListVpcRelatedTransitRouterAttachmentsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) SetNextToken(v string) *ListVpcRelatedTransitRouterAttachmentsRequest {
	s.NextToken = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) SetOwnerAccount(v string) *ListVpcRelatedTransitRouterAttachmentsRequest {
	s.OwnerAccount = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) SetOwnerId(v int64) *ListVpcRelatedTransitRouterAttachmentsRequest {
	s.OwnerId = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) SetRegionId(v string) *ListVpcRelatedTransitRouterAttachmentsRequest {
	s.RegionId = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) SetResourceId(v string) *ListVpcRelatedTransitRouterAttachmentsRequest {
	s.ResourceId = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) SetResourceOwnerAccount(v string) *ListVpcRelatedTransitRouterAttachmentsRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) SetResourceOwnerId(v int64) *ListVpcRelatedTransitRouterAttachmentsRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) SetStatus(v string) *ListVpcRelatedTransitRouterAttachmentsRequest {
	s.Status = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) SetTrInstanceId(v string) *ListVpcRelatedTransitRouterAttachmentsRequest {
	s.TrInstanceId = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) SetTransitRouterAttachmentId(v string) *ListVpcRelatedTransitRouterAttachmentsRequest {
	s.TransitRouterAttachmentId = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsRequest) Validate() error {
	return dara.Validate(s)
}
