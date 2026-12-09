// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSitePairSecurityGroupMappingsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSecurityGroupMappingId(v string) *DescribeSitePairSecurityGroupMappingsRequest
	GetSecurityGroupMappingId() *string
	SetSitePairId(v string) *DescribeSitePairSecurityGroupMappingsRequest
	GetSitePairId() *string
	SetSiteScopeType(v string) *DescribeSitePairSecurityGroupMappingsRequest
	GetSiteScopeType() *string
}

type DescribeSitePairSecurityGroupMappingsRequest struct {
	// The ID of the security group mapping.
	//
	// example:
	//
	// nm-000000000001
	SecurityGroupMappingId *string `json:"SecurityGroupMappingId,omitempty" xml:"SecurityGroupMappingId,omitempty"`
	// The ID of the site pair.
	//
	// This parameter is required.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// The resource mapping type. Valid values: DR: production to disaster recovery, DRILL: production to drill, and PRODUCT: non-cloud to Alibaba Cloud. Default value: DR.
	//
	// example:
	//
	// DR
	SiteScopeType *string `json:"SiteScopeType,omitempty" xml:"SiteScopeType,omitempty"`
}

func (s DescribeSitePairSecurityGroupMappingsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairSecurityGroupMappingsRequest) GoString() string {
	return s.String()
}

func (s *DescribeSitePairSecurityGroupMappingsRequest) GetSecurityGroupMappingId() *string {
	return s.SecurityGroupMappingId
}

func (s *DescribeSitePairSecurityGroupMappingsRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeSitePairSecurityGroupMappingsRequest) GetSiteScopeType() *string {
	return s.SiteScopeType
}

func (s *DescribeSitePairSecurityGroupMappingsRequest) SetSecurityGroupMappingId(v string) *DescribeSitePairSecurityGroupMappingsRequest {
	s.SecurityGroupMappingId = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsRequest) SetSitePairId(v string) *DescribeSitePairSecurityGroupMappingsRequest {
	s.SitePairId = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsRequest) SetSiteScopeType(v string) *DescribeSitePairSecurityGroupMappingsRequest {
	s.SiteScopeType = &v
	return s
}

func (s *DescribeSitePairSecurityGroupMappingsRequest) Validate() error {
	return dara.Validate(s)
}
