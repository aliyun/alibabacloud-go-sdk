// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVpcRelatedTransitRouterAttachmentsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListVpcRelatedTransitRouterAttachmentsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListVpcRelatedTransitRouterAttachmentsResponseBody
	GetNextToken() *string
	SetRelatedTransitRouterAttachments(v []*ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) *ListVpcRelatedTransitRouterAttachmentsResponseBody
	GetRelatedTransitRouterAttachments() []*ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments
	SetRequestId(v string) *ListVpcRelatedTransitRouterAttachmentsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListVpcRelatedTransitRouterAttachmentsResponseBody
	GetTotalCount() *int32
}

type ListVpcRelatedTransitRouterAttachmentsResponseBody struct {
	// The maximum number of entries per page used in this query. This value is consistent with the pagination limit in the request and does not represent the actual number of entries returned on the current page. The number of entries on the current page is the length of the RelatedTransitRouterAttachments array.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token for querying the next page. A non-empty string indicates that there is a next page, and this value should be passed as is in the next request. An empty string indicates that the query is complete.
	//
	// example:
	//
	// 97c506063332b770****************
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The list of transit router connections associated with the specified VPC.
	RelatedTransitRouterAttachments []*ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments `json:"RelatedTransitRouterAttachments,omitempty" xml:"RelatedTransitRouterAttachments,omitempty" type:"Repeated"`
	// The ID of the request.
	//
	// example:
	//
	// 01A2AADB-****-****-****-********F820
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of connections that meet the query conditions. This value does not change with the current page size.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListVpcRelatedTransitRouterAttachmentsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListVpcRelatedTransitRouterAttachmentsResponseBody) GoString() string {
	return s.String()
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBody) GetRelatedTransitRouterAttachments() []*ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments {
	return s.RelatedTransitRouterAttachments
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBody) SetMaxResults(v int32) *ListVpcRelatedTransitRouterAttachmentsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBody) SetNextToken(v string) *ListVpcRelatedTransitRouterAttachmentsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBody) SetRelatedTransitRouterAttachments(v []*ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) *ListVpcRelatedTransitRouterAttachmentsResponseBody {
	s.RelatedTransitRouterAttachments = v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBody) SetRequestId(v string) *ListVpcRelatedTransitRouterAttachmentsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBody) SetTotalCount(v int32) *ListVpcRelatedTransitRouterAttachmentsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBody) Validate() error {
	if s.RelatedTransitRouterAttachments != nil {
		for _, item := range s.RelatedTransitRouterAttachments {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments struct {
	// The ID of the CEN instance to which the connection belongs.
	//
	// example:
	//
	// cen-nzj7********gw1j3
	CenId *string `json:"CenId,omitempty" xml:"CenId,omitempty"`
	// The ID of the Alibaba Cloud account to which the Cloud Enterprise Network (CEN) instance of the connection belongs. This account may be different from the account to which the VPC belongs or the account of the caller.
	//
	// example:
	//
	// 111527******5589
	CenOwnerId *int64 `json:"CenOwnerId,omitempty" xml:"CenOwnerId,omitempty"`
	// The time when the transit router connection was created. The time is displayed in ISO 8601 standard format and in UTC. Format: YYYY-MM-DDThh:mmZ.
	//
	// example:
	//
	// 2026-09-18T05:35Z
	CreationTime *string `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	// The type of the resource associated with the connection. For example, VPC indicates a virtual private cloud.
	//
	// example:
	//
	// VPC
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The status of the transit router connection.
	//
	// example:
	//
	// Attached
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The description of the transit router connection.
	//
	// example:
	//
	// Transit router connection used to connect the business VPC
	TransitRouterAttachmentDescription *string `json:"TransitRouterAttachmentDescription,omitempty" xml:"TransitRouterAttachmentDescription,omitempty"`
	// The ID of the transit router connection.
	//
	// example:
	//
	// tr-attach-l6nm********q4dil
	TransitRouterAttachmentId *string `json:"TransitRouterAttachmentId,omitempty" xml:"TransitRouterAttachmentId,omitempty"`
	// The name of the transit router connection.
	//
	// example:
	//
	// business-vpc-attachment
	TransitRouterAttachmentName *string `json:"TransitRouterAttachmentName,omitempty" xml:"TransitRouterAttachmentName,omitempty"`
	// The ID of the transit router instance to which the connection belongs.
	//
	// example:
	//
	// tr-hn3i********aau
	TransitRouterId *string `json:"TransitRouterId,omitempty" xml:"TransitRouterId,omitempty"`
}

func (s ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) String() string {
	return dara.Prettify(s)
}

func (s ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) GoString() string {
	return s.String()
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) GetCenId() *string {
	return s.CenId
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) GetCenOwnerId() *int64 {
	return s.CenOwnerId
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) GetCreationTime() *string {
	return s.CreationTime
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) GetResourceType() *string {
	return s.ResourceType
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) GetStatus() *string {
	return s.Status
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) GetTransitRouterAttachmentDescription() *string {
	return s.TransitRouterAttachmentDescription
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) GetTransitRouterAttachmentId() *string {
	return s.TransitRouterAttachmentId
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) GetTransitRouterAttachmentName() *string {
	return s.TransitRouterAttachmentName
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) GetTransitRouterId() *string {
	return s.TransitRouterId
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) SetCenId(v string) *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments {
	s.CenId = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) SetCenOwnerId(v int64) *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments {
	s.CenOwnerId = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) SetCreationTime(v string) *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments {
	s.CreationTime = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) SetResourceType(v string) *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments {
	s.ResourceType = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) SetStatus(v string) *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments {
	s.Status = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) SetTransitRouterAttachmentDescription(v string) *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments {
	s.TransitRouterAttachmentDescription = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) SetTransitRouterAttachmentId(v string) *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments {
	s.TransitRouterAttachmentId = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) SetTransitRouterAttachmentName(v string) *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments {
	s.TransitRouterAttachmentName = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) SetTransitRouterId(v string) *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments {
	s.TransitRouterId = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponseBodyRelatedTransitRouterAttachments) Validate() error {
	return dara.Validate(s)
}
