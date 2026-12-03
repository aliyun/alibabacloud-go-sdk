// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSecurityGroupMappingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSecurityGroupMappingId(v string) *DeleteSecurityGroupMappingRequest
	GetSecurityGroupMappingId() *string
	SetSitePairId(v string) *DeleteSecurityGroupMappingRequest
	GetSitePairId() *string
	SetSiteScopeType(v string) *DeleteSecurityGroupMappingRequest
	GetSiteScopeType() *string
}

type DeleteSecurityGroupMappingRequest struct {
	// The ID of the security group mapping.
	//
	// example:
	//
	// nm-000s6m4oayoga6446ago
	SecurityGroupMappingId *string `json:"SecurityGroupMappingId,omitempty" xml:"SecurityGroupMappingId,omitempty"`
	// The ID of the site pair.
	//
	// This parameter is required.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// The resource mapping type. Valid values:
	//
	// - DR: production to disaster recovery
	//
	// - DRILL: production to drill
	//
	// - PRODUCT: non-cloud to Alibaba Cloud
	//
	// Default value: DR.
	//
	// example:
	//
	// DR
	SiteScopeType *string `json:"SiteScopeType,omitempty" xml:"SiteScopeType,omitempty"`
}

func (s DeleteSecurityGroupMappingRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteSecurityGroupMappingRequest) GoString() string {
	return s.String()
}

func (s *DeleteSecurityGroupMappingRequest) GetSecurityGroupMappingId() *string {
	return s.SecurityGroupMappingId
}

func (s *DeleteSecurityGroupMappingRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DeleteSecurityGroupMappingRequest) GetSiteScopeType() *string {
	return s.SiteScopeType
}

func (s *DeleteSecurityGroupMappingRequest) SetSecurityGroupMappingId(v string) *DeleteSecurityGroupMappingRequest {
	s.SecurityGroupMappingId = &v
	return s
}

func (s *DeleteSecurityGroupMappingRequest) SetSitePairId(v string) *DeleteSecurityGroupMappingRequest {
	s.SitePairId = &v
	return s
}

func (s *DeleteSecurityGroupMappingRequest) SetSiteScopeType(v string) *DeleteSecurityGroupMappingRequest {
	s.SiteScopeType = &v
	return s
}

func (s *DeleteSecurityGroupMappingRequest) Validate() error {
	return dara.Validate(s)
}
