// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopDesktopsInGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDesktopGroupId(v string) *StopDesktopsInGroupRequest
	GetDesktopGroupId() *string
	SetRegionId(v string) *StopDesktopsInGroupRequest
	GetRegionId() *string
}

type StopDesktopsInGroupRequest struct {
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

func (s StopDesktopsInGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s StopDesktopsInGroupRequest) GoString() string {
	return s.String()
}

func (s *StopDesktopsInGroupRequest) GetDesktopGroupId() *string {
	return s.DesktopGroupId
}

func (s *StopDesktopsInGroupRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *StopDesktopsInGroupRequest) SetDesktopGroupId(v string) *StopDesktopsInGroupRequest {
	s.DesktopGroupId = &v
	return s
}

func (s *StopDesktopsInGroupRequest) SetRegionId(v string) *StopDesktopsInGroupRequest {
	s.RegionId = &v
	return s
}

func (s *StopDesktopsInGroupRequest) Validate() error {
	return dara.Validate(s)
}
