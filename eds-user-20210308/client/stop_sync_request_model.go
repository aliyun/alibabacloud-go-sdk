// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopSyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAdDomain(v string) *StopSyncRequest
	GetAdDomain() *string
	SetBusinessChannel(v string) *StopSyncRequest
	GetBusinessChannel() *string
	SetIdpId(v string) *StopSyncRequest
	GetIdpId() *string
	SetOfficeSiteId(v string) *StopSyncRequest
	GetOfficeSiteId() *string
}

type StopSyncRequest struct {
	// The enterprise AD domain name.
	//
	// example:
	//
	// ad.example.com
	AdDomain *string `json:"AdDomain,omitempty" xml:"AdDomain,omitempty"`
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The ID of the identity provider.
	//
	// example:
	//
	// idp-hlyexfvwert9m8****
	IdpId *string `json:"IdpId,omitempty" xml:"IdpId,omitempty"`
	// The ID of the office network.
	//
	// example:
	//
	// cn-hangzhou+dir-363353****
	OfficeSiteId *string `json:"OfficeSiteId,omitempty" xml:"OfficeSiteId,omitempty"`
}

func (s StopSyncRequest) String() string {
	return dara.Prettify(s)
}

func (s StopSyncRequest) GoString() string {
	return s.String()
}

func (s *StopSyncRequest) GetAdDomain() *string {
	return s.AdDomain
}

func (s *StopSyncRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *StopSyncRequest) GetIdpId() *string {
	return s.IdpId
}

func (s *StopSyncRequest) GetOfficeSiteId() *string {
	return s.OfficeSiteId
}

func (s *StopSyncRequest) SetAdDomain(v string) *StopSyncRequest {
	s.AdDomain = &v
	return s
}

func (s *StopSyncRequest) SetBusinessChannel(v string) *StopSyncRequest {
	s.BusinessChannel = &v
	return s
}

func (s *StopSyncRequest) SetIdpId(v string) *StopSyncRequest {
	s.IdpId = &v
	return s
}

func (s *StopSyncRequest) SetOfficeSiteId(v string) *StopSyncRequest {
	s.OfficeSiteId = &v
	return s
}

func (s *StopSyncRequest) Validate() error {
	return dara.Validate(s)
}
