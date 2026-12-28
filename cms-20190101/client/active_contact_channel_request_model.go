// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iActiveContactChannelRequest interface {
	dara.Model
	String() string
	GoString() string
	SetActiveCode(v string) *ActiveContactChannelRequest
	GetActiveCode() *string
	SetChannel(v string) *ActiveContactChannelRequest
	GetChannel() *string
	SetRegionId(v string) *ActiveContactChannelRequest
	GetRegionId() *string
}

type ActiveContactChannelRequest struct {
	// The verification code used to activate the alert notification method.
	//
	// This parameter is required.
	//
	// example:
	//
	// ab12************************cd34
	ActiveCode *string `json:"ActiveCode,omitempty" xml:"ActiveCode,omitempty"`
	// The site identifier included in the activation link. `OFFICIAL` indicates the Chinese site, `SIN` indicates the Singapore site, and `JP` indicates the Japan site.
	//
	// This parameter is required.
	//
	// example:
	//
	// OFFICIAL
	Channel  *string `json:"Channel,omitempty" xml:"Channel,omitempty"`
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ActiveContactChannelRequest) String() string {
	return dara.Prettify(s)
}

func (s ActiveContactChannelRequest) GoString() string {
	return s.String()
}

func (s *ActiveContactChannelRequest) GetActiveCode() *string {
	return s.ActiveCode
}

func (s *ActiveContactChannelRequest) GetChannel() *string {
	return s.Channel
}

func (s *ActiveContactChannelRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ActiveContactChannelRequest) SetActiveCode(v string) *ActiveContactChannelRequest {
	s.ActiveCode = &v
	return s
}

func (s *ActiveContactChannelRequest) SetChannel(v string) *ActiveContactChannelRequest {
	s.Channel = &v
	return s
}

func (s *ActiveContactChannelRequest) SetRegionId(v string) *ActiveContactChannelRequest {
	s.RegionId = &v
	return s
}

func (s *ActiveContactChannelRequest) Validate() error {
	return dara.Validate(s)
}
