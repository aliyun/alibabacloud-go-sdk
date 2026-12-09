// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetP2PTokenRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDesktopId(v string) *GetP2PTokenRequest
	GetDesktopId() *string
	SetRegionId(v string) *GetP2PTokenRequest
	GetRegionId() *string
}

type GetP2PTokenRequest struct {
	// The cloud desktop ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ecd-gx2x1dhsmucyy****
	DesktopId *string `json:"DesktopId,omitempty" xml:"DesktopId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s GetP2PTokenRequest) String() string {
	return dara.Prettify(s)
}

func (s GetP2PTokenRequest) GoString() string {
	return s.String()
}

func (s *GetP2PTokenRequest) GetDesktopId() *string {
	return s.DesktopId
}

func (s *GetP2PTokenRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetP2PTokenRequest) SetDesktopId(v string) *GetP2PTokenRequest {
	s.DesktopId = &v
	return s
}

func (s *GetP2PTokenRequest) SetRegionId(v string) *GetP2PTokenRequest {
	s.RegionId = &v
	return s
}

func (s *GetP2PTokenRequest) Validate() error {
	return dara.Validate(s)
}
