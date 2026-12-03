// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSitePairRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPrimarySiteName(v string) *CreateSitePairRequest
	GetPrimarySiteName() *string
	SetPrimarySiteRegionId(v string) *CreateSitePairRequest
	GetPrimarySiteRegionId() *string
	SetPrimarySiteType(v string) *CreateSitePairRequest
	GetPrimarySiteType() *string
	SetPrimarySiteVpcId(v string) *CreateSitePairRequest
	GetPrimarySiteVpcId() *string
	SetPrimarySiteZoneId(v string) *CreateSitePairRequest
	GetPrimarySiteZoneId() *string
	SetSecondarySiteName(v string) *CreateSitePairRequest
	GetSecondarySiteName() *string
	SetSecondarySiteRegionId(v string) *CreateSitePairRequest
	GetSecondarySiteRegionId() *string
	SetSecondarySiteType(v string) *CreateSitePairRequest
	GetSecondarySiteType() *string
	SetSecondarySiteVpcId(v string) *CreateSitePairRequest
	GetSecondarySiteVpcId() *string
	SetSecondarySiteZoneId(v string) *CreateSitePairRequest
	GetSecondarySiteZoneId() *string
	SetSecurityToken(v string) *CreateSitePairRequest
	GetSecurityToken() *string
	SetSitePairType(v string) *CreateSitePairRequest
	GetSitePairType() *string
}

type CreateSitePairRequest struct {
	// The name of the primary site.
	//
	// example:
	//
	// Hangzhou Zone G
	PrimarySiteName *string `json:"PrimarySiteName,omitempty" xml:"PrimarySiteName,omitempty"`
	// The region ID of the primary site.
	//
	// example:
	//
	// cn-shanghai
	PrimarySiteRegionId *string `json:"PrimarySiteRegionId,omitempty" xml:"PrimarySiteRegionId,omitempty"`
	// The type of the primary site.
	//
	// example:
	//
	// cloud
	PrimarySiteType *string `json:"PrimarySiteType,omitempty" xml:"PrimarySiteType,omitempty"`
	// The VPC ID of the primary site.
	//
	// example:
	//
	// vpc-uf6j3rao8wkr7hb4uopv2
	PrimarySiteVpcId *string `json:"PrimarySiteVpcId,omitempty" xml:"PrimarySiteVpcId,omitempty"`
	// The zone ID of the primary site. This parameter is valid only when the site pair type is cross-zone disaster recovery.
	//
	// example:
	//
	// cn-hangzhou-g
	PrimarySiteZoneId *string `json:"PrimarySiteZoneId,omitempty" xml:"PrimarySiteZoneId,omitempty"`
	// The name of the secondary site.
	//
	// example:
	//
	// Hangzhou Zone F
	SecondarySiteName *string `json:"SecondarySiteName,omitempty" xml:"SecondarySiteName,omitempty"`
	// The region ID of the secondary site.
	//
	// example:
	//
	// cn-hangzhou
	SecondarySiteRegionId *string `json:"SecondarySiteRegionId,omitempty" xml:"SecondarySiteRegionId,omitempty"`
	// The type of the secondary site.
	//
	// example:
	//
	// cloud
	SecondarySiteType *string `json:"SecondarySiteType,omitempty" xml:"SecondarySiteType,omitempty"`
	// The VPC ID of the secondary site.
	//
	// example:
	//
	// vpc-bp1wu55gbyqd7gh3yu3ey
	SecondarySiteVpcId *string `json:"SecondarySiteVpcId,omitempty" xml:"SecondarySiteVpcId,omitempty"`
	// The zone ID of the secondary site. This parameter is valid only when the site pair type is cross-zone disaster recovery.
	//
	// example:
	//
	// cn-hangzhou-i
	SecondarySiteZoneId *string `json:"SecondarySiteZoneId,omitempty" xml:"SecondarySiteZoneId,omitempty"`
	SecurityToken       *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The site pair type.
	//
	// example:
	//
	// cloud2cloud
	SitePairType *string `json:"SitePairType,omitempty" xml:"SitePairType,omitempty"`
}

func (s CreateSitePairRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSitePairRequest) GoString() string {
	return s.String()
}

func (s *CreateSitePairRequest) GetPrimarySiteName() *string {
	return s.PrimarySiteName
}

func (s *CreateSitePairRequest) GetPrimarySiteRegionId() *string {
	return s.PrimarySiteRegionId
}

func (s *CreateSitePairRequest) GetPrimarySiteType() *string {
	return s.PrimarySiteType
}

func (s *CreateSitePairRequest) GetPrimarySiteVpcId() *string {
	return s.PrimarySiteVpcId
}

func (s *CreateSitePairRequest) GetPrimarySiteZoneId() *string {
	return s.PrimarySiteZoneId
}

func (s *CreateSitePairRequest) GetSecondarySiteName() *string {
	return s.SecondarySiteName
}

func (s *CreateSitePairRequest) GetSecondarySiteRegionId() *string {
	return s.SecondarySiteRegionId
}

func (s *CreateSitePairRequest) GetSecondarySiteType() *string {
	return s.SecondarySiteType
}

func (s *CreateSitePairRequest) GetSecondarySiteVpcId() *string {
	return s.SecondarySiteVpcId
}

func (s *CreateSitePairRequest) GetSecondarySiteZoneId() *string {
	return s.SecondarySiteZoneId
}

func (s *CreateSitePairRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *CreateSitePairRequest) GetSitePairType() *string {
	return s.SitePairType
}

func (s *CreateSitePairRequest) SetPrimarySiteName(v string) *CreateSitePairRequest {
	s.PrimarySiteName = &v
	return s
}

func (s *CreateSitePairRequest) SetPrimarySiteRegionId(v string) *CreateSitePairRequest {
	s.PrimarySiteRegionId = &v
	return s
}

func (s *CreateSitePairRequest) SetPrimarySiteType(v string) *CreateSitePairRequest {
	s.PrimarySiteType = &v
	return s
}

func (s *CreateSitePairRequest) SetPrimarySiteVpcId(v string) *CreateSitePairRequest {
	s.PrimarySiteVpcId = &v
	return s
}

func (s *CreateSitePairRequest) SetPrimarySiteZoneId(v string) *CreateSitePairRequest {
	s.PrimarySiteZoneId = &v
	return s
}

func (s *CreateSitePairRequest) SetSecondarySiteName(v string) *CreateSitePairRequest {
	s.SecondarySiteName = &v
	return s
}

func (s *CreateSitePairRequest) SetSecondarySiteRegionId(v string) *CreateSitePairRequest {
	s.SecondarySiteRegionId = &v
	return s
}

func (s *CreateSitePairRequest) SetSecondarySiteType(v string) *CreateSitePairRequest {
	s.SecondarySiteType = &v
	return s
}

func (s *CreateSitePairRequest) SetSecondarySiteVpcId(v string) *CreateSitePairRequest {
	s.SecondarySiteVpcId = &v
	return s
}

func (s *CreateSitePairRequest) SetSecondarySiteZoneId(v string) *CreateSitePairRequest {
	s.SecondarySiteZoneId = &v
	return s
}

func (s *CreateSitePairRequest) SetSecurityToken(v string) *CreateSitePairRequest {
	s.SecurityToken = &v
	return s
}

func (s *CreateSitePairRequest) SetSitePairType(v string) *CreateSitePairRequest {
	s.SitePairType = &v
	return s
}

func (s *CreateSitePairRequest) Validate() error {
	return dara.Validate(s)
}
