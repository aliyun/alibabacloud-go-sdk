// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGuardAccessRequest interface {
	dara.Model
	String() string
	GoString() string
	SetChannel(v string) *ListGuardAccessRequest
	GetChannel() *string
	SetProtocol(v string) *ListGuardAccessRequest
	GetProtocol() *string
	SetRegionId(v string) *ListGuardAccessRequest
	GetRegionId() *string
}

type ListGuardAccessRequest struct {
	// The provisioning channel. This parameter is optional. If this parameter is left empty, the configurations for all channels of the tenant are returned and grouped by channel on the frontend.
	//
	// example:
	//
	// bailian
	Channel *string `json:"Channel,omitempty" xml:"Channel,omitempty"`
	// The protocol type.
	//
	// example:
	//
	// openai/anthropic
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ListGuardAccessRequest) String() string {
	return dara.Prettify(s)
}

func (s ListGuardAccessRequest) GoString() string {
	return s.String()
}

func (s *ListGuardAccessRequest) GetChannel() *string {
	return s.Channel
}

func (s *ListGuardAccessRequest) GetProtocol() *string {
	return s.Protocol
}

func (s *ListGuardAccessRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListGuardAccessRequest) SetChannel(v string) *ListGuardAccessRequest {
	s.Channel = &v
	return s
}

func (s *ListGuardAccessRequest) SetProtocol(v string) *ListGuardAccessRequest {
	s.Protocol = &v
	return s
}

func (s *ListGuardAccessRequest) SetRegionId(v string) *ListGuardAccessRequest {
	s.RegionId = &v
	return s
}

func (s *ListGuardAccessRequest) Validate() error {
	return dara.Validate(s)
}
