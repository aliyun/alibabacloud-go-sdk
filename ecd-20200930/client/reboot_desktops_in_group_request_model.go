// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRebootDesktopsInGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDesktopGroupId(v string) *RebootDesktopsInGroupRequest
	GetDesktopGroupId() *string
	SetRegionId(v string) *RebootDesktopsInGroupRequest
	GetRegionId() *string
}

type RebootDesktopsInGroupRequest struct {
	// The cloud computer pool ID.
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

func (s RebootDesktopsInGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s RebootDesktopsInGroupRequest) GoString() string {
	return s.String()
}

func (s *RebootDesktopsInGroupRequest) GetDesktopGroupId() *string {
	return s.DesktopGroupId
}

func (s *RebootDesktopsInGroupRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *RebootDesktopsInGroupRequest) SetDesktopGroupId(v string) *RebootDesktopsInGroupRequest {
	s.DesktopGroupId = &v
	return s
}

func (s *RebootDesktopsInGroupRequest) SetRegionId(v string) *RebootDesktopsInGroupRequest {
	s.RegionId = &v
	return s
}

func (s *RebootDesktopsInGroupRequest) Validate() error {
	return dara.Validate(s)
}
