// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAdOfficeSitesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *ListAdOfficeSitesRequest
	GetBusinessChannel() *string
}

type ListAdOfficeSitesRequest struct {
	// The business channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
}

func (s ListAdOfficeSitesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAdOfficeSitesRequest) GoString() string {
	return s.String()
}

func (s *ListAdOfficeSitesRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *ListAdOfficeSitesRequest) SetBusinessChannel(v string) *ListAdOfficeSitesRequest {
	s.BusinessChannel = &v
	return s
}

func (s *ListAdOfficeSitesRequest) Validate() error {
	return dara.Validate(s)
}
