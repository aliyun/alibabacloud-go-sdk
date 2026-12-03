// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNetworkMappingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPrimaryInfrastructureId(v string) *CreateNetworkMappingRequest
	GetPrimaryInfrastructureId() *string
	SetPrimaryNetworkId(v string) *CreateNetworkMappingRequest
	GetPrimaryNetworkId() *string
	SetSecondaryInfrastructureId(v string) *CreateNetworkMappingRequest
	GetSecondaryInfrastructureId() *string
	SetSecondaryNetworkId(v string) *CreateNetworkMappingRequest
	GetSecondaryNetworkId() *string
	SetSitePairId(v string) *CreateNetworkMappingRequest
	GetSitePairId() *string
	SetSiteScopeType(v string) *CreateNetworkMappingRequest
	GetSiteScopeType() *string
	SetZoneMappingId(v string) *CreateNetworkMappingRequest
	GetZoneMappingId() *string
}

type CreateNetworkMappingRequest struct {
	// The ID of the production site infrastructure. Used for non-cloud disaster recovery.
	//
	// example:
	//
	// is-000ycsaug4umgcaacgmu
	PrimaryInfrastructureId *string `json:"PrimaryInfrastructureId,omitempty" xml:"PrimaryInfrastructureId,omitempty"`
	// The ID of the production site vSwitch.
	//
	// example:
	//
	// vsw-bp1fzplnv9tjfhp3nd9
	PrimaryNetworkId *string `json:"PrimaryNetworkId,omitempty" xml:"PrimaryNetworkId,omitempty"`
	// The ID of the disaster recovery site infrastructure. Used for non-cloud disaster recovery.
	//
	// example:
	//
	// is-0005jzh1nb1tnjhhjnt1
	SecondaryInfrastructureId *string `json:"SecondaryInfrastructureId,omitempty" xml:"SecondaryInfrastructureId,omitempty"`
	// The ID of the disaster recovery site vSwitch.
	//
	// example:
	//
	// vsw-j6cqa0wy6k4uqs0eyok
	SecondaryNetworkId *string `json:"SecondaryNetworkId,omitempty" xml:"SecondaryNetworkId,omitempty"`
	// The ID of the site pair.
	//
	// This parameter is required.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// The resource mapping type. Valid values: DR: from production to disaster recovery; DRILL: from production to drill; PRODUCT: from non-cloud to Alibaba Cloud. Default value: DR.
	//
	// example:
	//
	// DR
	SiteScopeType *string `json:"SiteScopeType,omitempty" xml:"SiteScopeType,omitempty"`
	// The ID of the zone mapping to which the network mapping belongs. A vSwitch mapping must belong to an existing zone mapping.
	//
	// example:
	//
	// zm-000zdtbvh5vnhdbbdhnv
	ZoneMappingId *string `json:"ZoneMappingId,omitempty" xml:"ZoneMappingId,omitempty"`
}

func (s CreateNetworkMappingRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateNetworkMappingRequest) GoString() string {
	return s.String()
}

func (s *CreateNetworkMappingRequest) GetPrimaryInfrastructureId() *string {
	return s.PrimaryInfrastructureId
}

func (s *CreateNetworkMappingRequest) GetPrimaryNetworkId() *string {
	return s.PrimaryNetworkId
}

func (s *CreateNetworkMappingRequest) GetSecondaryInfrastructureId() *string {
	return s.SecondaryInfrastructureId
}

func (s *CreateNetworkMappingRequest) GetSecondaryNetworkId() *string {
	return s.SecondaryNetworkId
}

func (s *CreateNetworkMappingRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *CreateNetworkMappingRequest) GetSiteScopeType() *string {
	return s.SiteScopeType
}

func (s *CreateNetworkMappingRequest) GetZoneMappingId() *string {
	return s.ZoneMappingId
}

func (s *CreateNetworkMappingRequest) SetPrimaryInfrastructureId(v string) *CreateNetworkMappingRequest {
	s.PrimaryInfrastructureId = &v
	return s
}

func (s *CreateNetworkMappingRequest) SetPrimaryNetworkId(v string) *CreateNetworkMappingRequest {
	s.PrimaryNetworkId = &v
	return s
}

func (s *CreateNetworkMappingRequest) SetSecondaryInfrastructureId(v string) *CreateNetworkMappingRequest {
	s.SecondaryInfrastructureId = &v
	return s
}

func (s *CreateNetworkMappingRequest) SetSecondaryNetworkId(v string) *CreateNetworkMappingRequest {
	s.SecondaryNetworkId = &v
	return s
}

func (s *CreateNetworkMappingRequest) SetSitePairId(v string) *CreateNetworkMappingRequest {
	s.SitePairId = &v
	return s
}

func (s *CreateNetworkMappingRequest) SetSiteScopeType(v string) *CreateNetworkMappingRequest {
	s.SiteScopeType = &v
	return s
}

func (s *CreateNetworkMappingRequest) SetZoneMappingId(v string) *CreateNetworkMappingRequest {
	s.ZoneMappingId = &v
	return s
}

func (s *CreateNetworkMappingRequest) Validate() error {
	return dara.Validate(s)
}
