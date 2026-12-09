// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeNetworkMappingsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetNetworkMappingId(v string) *DescribeNetworkMappingsRequest
	GetNetworkMappingId() *string
	SetSitePairId(v string) *DescribeNetworkMappingsRequest
	GetSitePairId() *string
	SetSiteScopeType(v string) *DescribeNetworkMappingsRequest
	GetSiteScopeType() *string
	SetZoneMappingId(v string) *DescribeNetworkMappingsRequest
	GetZoneMappingId() *string
}

type DescribeNetworkMappingsRequest struct {
	// The vSwitch mapping ID.
	//
	// example:
	//
	// nm-000000000001
	NetworkMappingId *string `json:"NetworkMappingId,omitempty" xml:"NetworkMappingId,omitempty"`
	// The site pair ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// The resource mapping type. Valid values:
	//
	// - DR: Production to disaster recovery.
	//
	// - DRILL: Production to drill.
	//
	// - PRODUCT: Non-cloud to Alibaba Cloud.
	//
	// Default value: DR.
	//
	// example:
	//
	// DR
	SiteScopeType *string `json:"SiteScopeType,omitempty" xml:"SiteScopeType,omitempty"`
	// The zone mapping ID.
	//
	// example:
	//
	// zm-000zdtbvh5vnhdbbdhnv
	ZoneMappingId *string `json:"ZoneMappingId,omitempty" xml:"ZoneMappingId,omitempty"`
}

func (s DescribeNetworkMappingsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeNetworkMappingsRequest) GoString() string {
	return s.String()
}

func (s *DescribeNetworkMappingsRequest) GetNetworkMappingId() *string {
	return s.NetworkMappingId
}

func (s *DescribeNetworkMappingsRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeNetworkMappingsRequest) GetSiteScopeType() *string {
	return s.SiteScopeType
}

func (s *DescribeNetworkMappingsRequest) GetZoneMappingId() *string {
	return s.ZoneMappingId
}

func (s *DescribeNetworkMappingsRequest) SetNetworkMappingId(v string) *DescribeNetworkMappingsRequest {
	s.NetworkMappingId = &v
	return s
}

func (s *DescribeNetworkMappingsRequest) SetSitePairId(v string) *DescribeNetworkMappingsRequest {
	s.SitePairId = &v
	return s
}

func (s *DescribeNetworkMappingsRequest) SetSiteScopeType(v string) *DescribeNetworkMappingsRequest {
	s.SiteScopeType = &v
	return s
}

func (s *DescribeNetworkMappingsRequest) SetZoneMappingId(v string) *DescribeNetworkMappingsRequest {
	s.ZoneMappingId = &v
	return s
}

func (s *DescribeNetworkMappingsRequest) Validate() error {
	return dara.Validate(s)
}
