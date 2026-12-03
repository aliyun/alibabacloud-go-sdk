// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteZoneMappingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSitePairId(v string) *DeleteZoneMappingRequest
	GetSitePairId() *string
	SetZoneMappingId(v string) *DeleteZoneMappingRequest
	GetZoneMappingId() *string
}

type DeleteZoneMappingRequest struct {
	// The site pair ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// The zone mapping ID.
	//
	// example:
	//
	// zm-000zdtbvh5vnhdbbdhnv
	ZoneMappingId *string `json:"ZoneMappingId,omitempty" xml:"ZoneMappingId,omitempty"`
}

func (s DeleteZoneMappingRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteZoneMappingRequest) GoString() string {
	return s.String()
}

func (s *DeleteZoneMappingRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DeleteZoneMappingRequest) GetZoneMappingId() *string {
	return s.ZoneMappingId
}

func (s *DeleteZoneMappingRequest) SetSitePairId(v string) *DeleteZoneMappingRequest {
	s.SitePairId = &v
	return s
}

func (s *DeleteZoneMappingRequest) SetZoneMappingId(v string) *DeleteZoneMappingRequest {
	s.ZoneMappingId = &v
	return s
}

func (s *DeleteZoneMappingRequest) Validate() error {
	return dara.Validate(s)
}
