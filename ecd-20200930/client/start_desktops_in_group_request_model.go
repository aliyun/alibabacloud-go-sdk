// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartDesktopsInGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDesktopGroupId(v string) *StartDesktopsInGroupRequest
	GetDesktopGroupId() *string
	SetRegionId(v string) *StartDesktopsInGroupRequest
	GetRegionId() *string
}

type StartDesktopsInGroupRequest struct {
	// The ID of the cloud computer pool.
	//
	// example:
	//
	// dg-2i8qxpv6t1a03****
	DesktopGroupId *string `json:"DesktopGroupId,omitempty" xml:"DesktopGroupId,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s StartDesktopsInGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s StartDesktopsInGroupRequest) GoString() string {
	return s.String()
}

func (s *StartDesktopsInGroupRequest) GetDesktopGroupId() *string {
	return s.DesktopGroupId
}

func (s *StartDesktopsInGroupRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *StartDesktopsInGroupRequest) SetDesktopGroupId(v string) *StartDesktopsInGroupRequest {
	s.DesktopGroupId = &v
	return s
}

func (s *StartDesktopsInGroupRequest) SetRegionId(v string) *StartDesktopsInGroupRequest {
	s.RegionId = &v
	return s
}

func (s *StartDesktopsInGroupRequest) Validate() error {
	return dara.Validate(s)
}
