// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySdnNameRequest interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *ModifySdnNameRequest
	GetName() *string
	SetOfficeSiteId(v string) *ModifySdnNameRequest
	GetOfficeSiteId() *string
	SetOfficeSiteRegion(v string) *ModifySdnNameRequest
	GetOfficeSiteRegion() *string
	SetSdnId(v string) *ModifySdnNameRequest
	GetSdnId() *string
}

type ModifySdnNameRequest struct {
	// The name of the virtual leased line.
	//
	// example:
	//
	// Demo office leased line
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the workspace.
	//
	// example:
	//
	// cn-hangzhou+dir-363353****
	OfficeSiteId *string `json:"OfficeSiteId,omitempty" xml:"OfficeSiteId,omitempty"`
	// The region of the workspace.
	//
	// example:
	//
	// cn-hangzhou
	OfficeSiteRegion *string `json:"OfficeSiteRegion,omitempty" xml:"OfficeSiteRegion,omitempty"`
	// The ID of the virtual leased line.
	//
	// example:
	//
	// sdn-bp103****
	SdnId *string `json:"SdnId,omitempty" xml:"SdnId,omitempty"`
}

func (s ModifySdnNameRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifySdnNameRequest) GoString() string {
	return s.String()
}

func (s *ModifySdnNameRequest) GetName() *string {
	return s.Name
}

func (s *ModifySdnNameRequest) GetOfficeSiteId() *string {
	return s.OfficeSiteId
}

func (s *ModifySdnNameRequest) GetOfficeSiteRegion() *string {
	return s.OfficeSiteRegion
}

func (s *ModifySdnNameRequest) GetSdnId() *string {
	return s.SdnId
}

func (s *ModifySdnNameRequest) SetName(v string) *ModifySdnNameRequest {
	s.Name = &v
	return s
}

func (s *ModifySdnNameRequest) SetOfficeSiteId(v string) *ModifySdnNameRequest {
	s.OfficeSiteId = &v
	return s
}

func (s *ModifySdnNameRequest) SetOfficeSiteRegion(v string) *ModifySdnNameRequest {
	s.OfficeSiteRegion = &v
	return s
}

func (s *ModifySdnNameRequest) SetSdnId(v string) *ModifySdnNameRequest {
	s.SdnId = &v
	return s
}

func (s *ModifySdnNameRequest) Validate() error {
	return dara.Validate(s)
}
