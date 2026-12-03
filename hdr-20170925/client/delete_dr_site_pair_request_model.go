// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDrSitePairRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSitePairId(v string) *DeleteDrSitePairRequest
	GetSitePairId() *string
}

type DeleteDrSitePairRequest struct {
	// The ID of the site pair.
	//
	// This parameter is required.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
}

func (s DeleteDrSitePairRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteDrSitePairRequest) GoString() string {
	return s.String()
}

func (s *DeleteDrSitePairRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DeleteDrSitePairRequest) SetSitePairId(v string) *DeleteDrSitePairRequest {
	s.SitePairId = &v
	return s
}

func (s *DeleteDrSitePairRequest) Validate() error {
	return dara.Validate(s)
}
