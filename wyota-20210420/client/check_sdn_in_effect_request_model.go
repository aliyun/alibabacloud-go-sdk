// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckSdnInEffectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOfficeSiteId(v string) *CheckSdnInEffectRequest
	GetOfficeSiteId() *string
	SetOfficeSiteRegion(v string) *CheckSdnInEffectRequest
	GetOfficeSiteRegion() *string
}

type CheckSdnInEffectRequest struct {
	// The workspace ID.
	//
	// example:
	//
	// cn-hangzhou+dir-363353****
	OfficeSiteId *string `json:"OfficeSiteId,omitempty" xml:"OfficeSiteId,omitempty"`
	// The workspace region.
	//
	// example:
	//
	// cn-hangzhou
	OfficeSiteRegion *string `json:"OfficeSiteRegion,omitempty" xml:"OfficeSiteRegion,omitempty"`
}

func (s CheckSdnInEffectRequest) String() string {
	return dara.Prettify(s)
}

func (s CheckSdnInEffectRequest) GoString() string {
	return s.String()
}

func (s *CheckSdnInEffectRequest) GetOfficeSiteId() *string {
	return s.OfficeSiteId
}

func (s *CheckSdnInEffectRequest) GetOfficeSiteRegion() *string {
	return s.OfficeSiteRegion
}

func (s *CheckSdnInEffectRequest) SetOfficeSiteId(v string) *CheckSdnInEffectRequest {
	s.OfficeSiteId = &v
	return s
}

func (s *CheckSdnInEffectRequest) SetOfficeSiteRegion(v string) *CheckSdnInEffectRequest {
	s.OfficeSiteRegion = &v
	return s
}

func (s *CheckSdnInEffectRequest) Validate() error {
	return dara.Validate(s)
}
