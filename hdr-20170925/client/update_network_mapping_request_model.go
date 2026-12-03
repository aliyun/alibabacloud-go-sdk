// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNetworkMappingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDrInfrastructureId(v string) *UpdateNetworkMappingRequest
	GetDrInfrastructureId() *string
	SetNetworkMappingId(v string) *UpdateNetworkMappingRequest
	GetNetworkMappingId() *string
	SetPrimaryNetworkId(v string) *UpdateNetworkMappingRequest
	GetPrimaryNetworkId() *string
	SetProductInfrastructureId(v string) *UpdateNetworkMappingRequest
	GetProductInfrastructureId() *string
	SetSecondaryNetworkId(v string) *UpdateNetworkMappingRequest
	GetSecondaryNetworkId() *string
	SetSitePairId(v string) *UpdateNetworkMappingRequest
	GetSitePairId() *string
	SetSiteScopeType(v string) *UpdateNetworkMappingRequest
	GetSiteScopeType() *string
}

type UpdateNetworkMappingRequest struct {
	// The ID of the disaster recovery site infrastructure. Used for non-cloud disaster recovery.
	//
	// example:
	//
	// is-0005jzh1nb1tnjhhjnt1
	DrInfrastructureId *string `json:"DrInfrastructureId,omitempty" xml:"DrInfrastructureId,omitempty"`
	// The network mapping ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// nm-000lzfxh3rh93zxxz39h
	NetworkMappingId *string `json:"NetworkMappingId,omitempty" xml:"NetworkMappingId,omitempty"`
	// The vSwitch ID of the production site.
	//
	// This parameter is required.
	//
	// example:
	//
	// vsw-bp1fzplnv9tjfhp3nd9
	PrimaryNetworkId *string `json:"PrimaryNetworkId,omitempty" xml:"PrimaryNetworkId,omitempty"`
	// The ID of the production site infrastructure. Used for non-cloud disaster recovery.
	//
	// example:
	//
	// is-000ycsaug4umgcaacgmu
	ProductInfrastructureId *string `json:"ProductInfrastructureId,omitempty" xml:"ProductInfrastructureId,omitempty"`
	// The vSwitch ID of the disaster recovery site.
	//
	// This parameter is required.
	//
	// example:
	//
	// vsw-j6cqa0wy6k4uqs0eyok
	SecondaryNetworkId *string `json:"SecondaryNetworkId,omitempty" xml:"SecondaryNetworkId,omitempty"`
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

func (s UpdateNetworkMappingRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateNetworkMappingRequest) GoString() string {
	return s.String()
}

func (s *UpdateNetworkMappingRequest) GetDrInfrastructureId() *string {
	return s.DrInfrastructureId
}

func (s *UpdateNetworkMappingRequest) GetNetworkMappingId() *string {
	return s.NetworkMappingId
}

func (s *UpdateNetworkMappingRequest) GetPrimaryNetworkId() *string {
	return s.PrimaryNetworkId
}

func (s *UpdateNetworkMappingRequest) GetProductInfrastructureId() *string {
	return s.ProductInfrastructureId
}

func (s *UpdateNetworkMappingRequest) GetSecondaryNetworkId() *string {
	return s.SecondaryNetworkId
}

func (s *UpdateNetworkMappingRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *UpdateNetworkMappingRequest) GetSiteScopeType() *string {
	return s.SiteScopeType
}

func (s *UpdateNetworkMappingRequest) SetDrInfrastructureId(v string) *UpdateNetworkMappingRequest {
	s.DrInfrastructureId = &v
	return s
}

func (s *UpdateNetworkMappingRequest) SetNetworkMappingId(v string) *UpdateNetworkMappingRequest {
	s.NetworkMappingId = &v
	return s
}

func (s *UpdateNetworkMappingRequest) SetPrimaryNetworkId(v string) *UpdateNetworkMappingRequest {
	s.PrimaryNetworkId = &v
	return s
}

func (s *UpdateNetworkMappingRequest) SetProductInfrastructureId(v string) *UpdateNetworkMappingRequest {
	s.ProductInfrastructureId = &v
	return s
}

func (s *UpdateNetworkMappingRequest) SetSecondaryNetworkId(v string) *UpdateNetworkMappingRequest {
	s.SecondaryNetworkId = &v
	return s
}

func (s *UpdateNetworkMappingRequest) SetSitePairId(v string) *UpdateNetworkMappingRequest {
	s.SitePairId = &v
	return s
}

func (s *UpdateNetworkMappingRequest) SetSiteScopeType(v string) *UpdateNetworkMappingRequest {
	s.SiteScopeType = &v
	return s
}

func (s *UpdateNetworkMappingRequest) Validate() error {
	return dara.Validate(s)
}
