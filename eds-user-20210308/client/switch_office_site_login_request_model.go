// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSwitchOfficeSiteLoginRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *SwitchOfficeSiteLoginRequest
	GetBusinessChannel() *string
	SetEnabled(v bool) *SwitchOfficeSiteLoginRequest
	GetEnabled() *bool
}

type SwitchOfficeSiteLoginRequest struct {
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// Specifies whether to enable the workspace logon feature.
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
}

func (s SwitchOfficeSiteLoginRequest) String() string {
	return dara.Prettify(s)
}

func (s SwitchOfficeSiteLoginRequest) GoString() string {
	return s.String()
}

func (s *SwitchOfficeSiteLoginRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *SwitchOfficeSiteLoginRequest) GetEnabled() *bool {
	return s.Enabled
}

func (s *SwitchOfficeSiteLoginRequest) SetBusinessChannel(v string) *SwitchOfficeSiteLoginRequest {
	s.BusinessChannel = &v
	return s
}

func (s *SwitchOfficeSiteLoginRequest) SetEnabled(v bool) *SwitchOfficeSiteLoginRequest {
	s.Enabled = &v
	return s
}

func (s *SwitchOfficeSiteLoginRequest) Validate() error {
	return dara.Validate(s)
}
