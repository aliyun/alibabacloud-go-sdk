// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteNetworkMappingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetNetworkMappingId(v string) *DeleteNetworkMappingRequest
	GetNetworkMappingId() *string
	SetSitePairId(v string) *DeleteNetworkMappingRequest
	GetSitePairId() *string
	SetSiteScopeType(v string) *DeleteNetworkMappingRequest
	GetSiteScopeType() *string
}

type DeleteNetworkMappingRequest struct {
	// The network mapping ID.
	//
	// example:
	//
	// nm-000lzfxh3rh93zxxz39h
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
}

func (s DeleteNetworkMappingRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteNetworkMappingRequest) GoString() string {
	return s.String()
}

func (s *DeleteNetworkMappingRequest) GetNetworkMappingId() *string {
	return s.NetworkMappingId
}

func (s *DeleteNetworkMappingRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DeleteNetworkMappingRequest) GetSiteScopeType() *string {
	return s.SiteScopeType
}

func (s *DeleteNetworkMappingRequest) SetNetworkMappingId(v string) *DeleteNetworkMappingRequest {
	s.NetworkMappingId = &v
	return s
}

func (s *DeleteNetworkMappingRequest) SetSitePairId(v string) *DeleteNetworkMappingRequest {
	s.SitePairId = &v
	return s
}

func (s *DeleteNetworkMappingRequest) SetSiteScopeType(v string) *DeleteNetworkMappingRequest {
	s.SiteScopeType = &v
	return s
}

func (s *DeleteNetworkMappingRequest) Validate() error {
	return dara.Validate(s)
}
