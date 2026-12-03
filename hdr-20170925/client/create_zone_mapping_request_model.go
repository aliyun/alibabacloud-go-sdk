// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateZoneMappingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPrimaryZoneId(v string) *CreateZoneMappingRequest
	GetPrimaryZoneId() *string
	SetSecondaryZoneId(v string) *CreateZoneMappingRequest
	GetSecondaryZoneId() *string
	SetSitePairId(v string) *CreateZoneMappingRequest
	GetSitePairId() *string
}

type CreateZoneMappingRequest struct {
	// The zone ID of the production site. In non-cloud-to-Alibaba Cloud (onpremise2cloud) scenarios, the production site may not have a zone ID.
	//
	// example:
	//
	// cn-hongkong-d
	PrimaryZoneId *string `json:"PrimaryZoneId,omitempty" xml:"PrimaryZoneId,omitempty"`
	// The zone ID of the disaster recovery site.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hongkong-c
	SecondaryZoneId *string `json:"SecondaryZoneId,omitempty" xml:"SecondaryZoneId,omitempty"`
	// The ID of the site pair.
	//
	// This parameter is required.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
}

func (s CreateZoneMappingRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateZoneMappingRequest) GoString() string {
	return s.String()
}

func (s *CreateZoneMappingRequest) GetPrimaryZoneId() *string {
	return s.PrimaryZoneId
}

func (s *CreateZoneMappingRequest) GetSecondaryZoneId() *string {
	return s.SecondaryZoneId
}

func (s *CreateZoneMappingRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *CreateZoneMappingRequest) SetPrimaryZoneId(v string) *CreateZoneMappingRequest {
	s.PrimaryZoneId = &v
	return s
}

func (s *CreateZoneMappingRequest) SetSecondaryZoneId(v string) *CreateZoneMappingRequest {
	s.SecondaryZoneId = &v
	return s
}

func (s *CreateZoneMappingRequest) SetSitePairId(v string) *CreateZoneMappingRequest {
	s.SitePairId = &v
	return s
}

func (s *CreateZoneMappingRequest) Validate() error {
	return dara.Validate(s)
}
