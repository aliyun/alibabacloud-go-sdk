// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeZoneMappingsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSitePairId(v string) *DescribeZoneMappingsRequest
	GetSitePairId() *string
	SetSiteScopeType(v string) *DescribeZoneMappingsRequest
	GetSiteScopeType() *string
	SetZoneMappingId(v string) *DescribeZoneMappingsRequest
	GetZoneMappingId() *string
}

type DescribeZoneMappingsRequest struct {
	// The ID of the site pair.
	//
	// This parameter is required.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// The resource mapping type. Valid values: DR: production to disaster recovery. DRILL: production to drill. PRODUCT: non-cloud to Alibaba Cloud. Default value: DR.
	//
	// example:
	//
	// DR
	SiteScopeType *string `json:"SiteScopeType,omitempty" xml:"SiteScopeType,omitempty"`
	// The ID of the zone mapping.
	//
	// example:
	//
	// zm-00000000001
	ZoneMappingId *string `json:"ZoneMappingId,omitempty" xml:"ZoneMappingId,omitempty"`
}

func (s DescribeZoneMappingsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeZoneMappingsRequest) GoString() string {
	return s.String()
}

func (s *DescribeZoneMappingsRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeZoneMappingsRequest) GetSiteScopeType() *string {
	return s.SiteScopeType
}

func (s *DescribeZoneMappingsRequest) GetZoneMappingId() *string {
	return s.ZoneMappingId
}

func (s *DescribeZoneMappingsRequest) SetSitePairId(v string) *DescribeZoneMappingsRequest {
	s.SitePairId = &v
	return s
}

func (s *DescribeZoneMappingsRequest) SetSiteScopeType(v string) *DescribeZoneMappingsRequest {
	s.SiteScopeType = &v
	return s
}

func (s *DescribeZoneMappingsRequest) SetZoneMappingId(v string) *DescribeZoneMappingsRequest {
	s.ZoneMappingId = &v
	return s
}

func (s *DescribeZoneMappingsRequest) Validate() error {
	return dara.Validate(s)
}
