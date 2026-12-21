// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyP2pDesktopEgressModeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDesktopId(v string) *ModifyP2pDesktopEgressModeRequest
	GetDesktopId() *string
	SetEgressMode(v string) *ModifyP2pDesktopEgressModeRequest
	GetEgressMode() *string
	SetRegionId(v string) *ModifyP2pDesktopEgressModeRequest
	GetRegionId() *string
}

type ModifyP2pDesktopEgressModeRequest struct {
	// The instance ID of the cloud desktop.
	//
	// This parameter is required.
	//
	// example:
	//
	// ecd-7gghnwdsgst8ysg1m
	DesktopId *string `json:"DesktopId,omitempty" xml:"DesktopId,omitempty"`
	// The egress mode for a single P2P desktop. Valid values: DIRECT (direct cloud egress) and BACKFLOW (user backflow).
	//
	// This parameter is required.
	//
	// example:
	//
	// DIRECT
	EgressMode *string `json:"EgressMode,omitempty" xml:"EgressMode,omitempty"`
	// The region ID of the cloud desktop, such as cn-hangzhou.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ModifyP2pDesktopEgressModeRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyP2pDesktopEgressModeRequest) GoString() string {
	return s.String()
}

func (s *ModifyP2pDesktopEgressModeRequest) GetDesktopId() *string {
	return s.DesktopId
}

func (s *ModifyP2pDesktopEgressModeRequest) GetEgressMode() *string {
	return s.EgressMode
}

func (s *ModifyP2pDesktopEgressModeRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyP2pDesktopEgressModeRequest) SetDesktopId(v string) *ModifyP2pDesktopEgressModeRequest {
	s.DesktopId = &v
	return s
}

func (s *ModifyP2pDesktopEgressModeRequest) SetEgressMode(v string) *ModifyP2pDesktopEgressModeRequest {
	s.EgressMode = &v
	return s
}

func (s *ModifyP2pDesktopEgressModeRequest) SetRegionId(v string) *ModifyP2pDesktopEgressModeRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyP2pDesktopEgressModeRequest) Validate() error {
	return dara.Validate(s)
}
