// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProtectionGroupsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDirections(v string) *DescribeProtectionGroupsRequest
	GetDirections() *string
	SetGroupId(v string) *DescribeProtectionGroupsRequest
	GetGroupId() *string
	SetName(v string) *DescribeProtectionGroupsRequest
	GetName() *string
	SetPageNumber(v int32) *DescribeProtectionGroupsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeProtectionGroupsRequest
	GetPageSize() *int32
	SetRemoteCloudId(v string) *DescribeProtectionGroupsRequest
	GetRemoteCloudId() *string
	SetReplicationTypes(v string) *DescribeProtectionGroupsRequest
	GetReplicationTypes() *string
	SetSitePairId(v string) *DescribeProtectionGroupsRequest
	GetSitePairId() *string
	SetSitePairTypes(v string) *DescribeProtectionGroupsRequest
	GetSitePairTypes() *string
	SetStatuses(v string) *DescribeProtectionGroupsRequest
	GetStatuses() *string
}

type DescribeProtectionGroupsRequest struct {
	// Filters protection groups by replication direction. You can specify multiple values separated by commas or use a JSON array string. Valid values:
	//
	// - FORWARD: Forward replication from production to disaster recovery.
	//
	// - REVERSED: Reverse replication from disaster recovery to production.
	//
	// example:
	//
	// FORWARD,REVERSED
	Directions *string `json:"Directions,omitempty" xml:"Directions,omitempty"`
	// The ID of the protection group.
	//
	// example:
	//
	// pg-0006k0i2oc2uokiikou2
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The name of the protection group. The name must be 2 to 128 characters in length.
	//
	// example:
	//
	// PG-hkg-example
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The page number of the current page in a paging query. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The Settings of the number of entries per page in a paging query. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the peer cloud site.
	//
	// example:
	//
	// uniq
	RemoteCloudId *string `json:"RemoteCloudId,omitempty" xml:"RemoteCloudId,omitempty"`
	// Filters protection groups by replication technology type. You can specify multiple values separated by commas or use a JSON array string. Valid values:
	//
	// - hdr_ebs: Cloud disk asynchronous replication.
	//
	// - hdr_cdp: Continuous replication.
	//
	// example:
	//
	// hdr_ebs,hdr_cdp
	ReplicationTypes *string `json:"ReplicationTypes,omitempty" xml:"ReplicationTypes,omitempty"`
	// The site pair ID.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// Filters protection groups by disaster recovery type. You can specify multiple values separated by commas or use a JSON array string. Valid values:
	//
	// - zone2zone: Cross-zone disaster recovery.
	//
	// - cloud2cloud: Cross-region disaster recovery.
	//
	// - cross2cloud: Cross-cloud disaster recovery.
	//
	// - onpremise2cloud: On-premises to Alibaba Cloud.
	//
	// example:
	//
	// zone2zone,cloud2cloud
	SitePairTypes *string `json:"SitePairTypes,omitempty" xml:"SitePairTypes,omitempty"`
	// Filters protection groups by status. You can specify multiple values separated by commas or use a JSON array string. For more information about valid values, see the description of the Status field for protection groups.
	//
	// example:
	//
	// replicating,failovered
	Statuses *string `json:"Statuses,omitempty" xml:"Statuses,omitempty"`
}

func (s DescribeProtectionGroupsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionGroupsRequest) GoString() string {
	return s.String()
}

func (s *DescribeProtectionGroupsRequest) GetDirections() *string {
	return s.Directions
}

func (s *DescribeProtectionGroupsRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *DescribeProtectionGroupsRequest) GetName() *string {
	return s.Name
}

func (s *DescribeProtectionGroupsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeProtectionGroupsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeProtectionGroupsRequest) GetRemoteCloudId() *string {
	return s.RemoteCloudId
}

func (s *DescribeProtectionGroupsRequest) GetReplicationTypes() *string {
	return s.ReplicationTypes
}

func (s *DescribeProtectionGroupsRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeProtectionGroupsRequest) GetSitePairTypes() *string {
	return s.SitePairTypes
}

func (s *DescribeProtectionGroupsRequest) GetStatuses() *string {
	return s.Statuses
}

func (s *DescribeProtectionGroupsRequest) SetDirections(v string) *DescribeProtectionGroupsRequest {
	s.Directions = &v
	return s
}

func (s *DescribeProtectionGroupsRequest) SetGroupId(v string) *DescribeProtectionGroupsRequest {
	s.GroupId = &v
	return s
}

func (s *DescribeProtectionGroupsRequest) SetName(v string) *DescribeProtectionGroupsRequest {
	s.Name = &v
	return s
}

func (s *DescribeProtectionGroupsRequest) SetPageNumber(v int32) *DescribeProtectionGroupsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeProtectionGroupsRequest) SetPageSize(v int32) *DescribeProtectionGroupsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeProtectionGroupsRequest) SetRemoteCloudId(v string) *DescribeProtectionGroupsRequest {
	s.RemoteCloudId = &v
	return s
}

func (s *DescribeProtectionGroupsRequest) SetReplicationTypes(v string) *DescribeProtectionGroupsRequest {
	s.ReplicationTypes = &v
	return s
}

func (s *DescribeProtectionGroupsRequest) SetSitePairId(v string) *DescribeProtectionGroupsRequest {
	s.SitePairId = &v
	return s
}

func (s *DescribeProtectionGroupsRequest) SetSitePairTypes(v string) *DescribeProtectionGroupsRequest {
	s.SitePairTypes = &v
	return s
}

func (s *DescribeProtectionGroupsRequest) SetStatuses(v string) *DescribeProtectionGroupsRequest {
	s.Statuses = &v
	return s
}

func (s *DescribeProtectionGroupsRequest) Validate() error {
	return dara.Validate(s)
}
