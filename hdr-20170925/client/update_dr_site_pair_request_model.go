// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDrSitePairRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPrimarySiteName(v string) *UpdateDrSitePairRequest
	GetPrimarySiteName() *string
	SetSecondarySiteName(v string) *UpdateDrSitePairRequest
	GetSecondarySiteName() *string
	SetSitePairId(v string) *UpdateDrSitePairRequest
	GetSitePairId() *string
}

type UpdateDrSitePairRequest struct {
	// The primary site name.
	//
	// This parameter is required.
	//
	// example:
	//
	// Product
	PrimarySiteName *string `json:"PrimarySiteName,omitempty" xml:"PrimarySiteName,omitempty"`
	// The secondary site name.
	//
	// This parameter is required.
	//
	// example:
	//
	// DR
	SecondarySiteName *string `json:"SecondarySiteName,omitempty" xml:"SecondarySiteName,omitempty"`
	// The site pair ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
}

func (s UpdateDrSitePairRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateDrSitePairRequest) GoString() string {
	return s.String()
}

func (s *UpdateDrSitePairRequest) GetPrimarySiteName() *string {
	return s.PrimarySiteName
}

func (s *UpdateDrSitePairRequest) GetSecondarySiteName() *string {
	return s.SecondarySiteName
}

func (s *UpdateDrSitePairRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *UpdateDrSitePairRequest) SetPrimarySiteName(v string) *UpdateDrSitePairRequest {
	s.PrimarySiteName = &v
	return s
}

func (s *UpdateDrSitePairRequest) SetSecondarySiteName(v string) *UpdateDrSitePairRequest {
	s.SecondarySiteName = &v
	return s
}

func (s *UpdateDrSitePairRequest) SetSitePairId(v string) *UpdateDrSitePairRequest {
	s.SitePairId = &v
	return s
}

func (s *UpdateDrSitePairRequest) Validate() error {
	return dara.Validate(s)
}
