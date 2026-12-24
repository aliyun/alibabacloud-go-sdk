// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAuthorizeSaseRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *AuthorizeSaseRequest
	GetBusinessChannel() *string
}

type AuthorizeSaseRequest struct {
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
}

func (s AuthorizeSaseRequest) String() string {
	return dara.Prettify(s)
}

func (s AuthorizeSaseRequest) GoString() string {
	return s.String()
}

func (s *AuthorizeSaseRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *AuthorizeSaseRequest) SetBusinessChannel(v string) *AuthorizeSaseRequest {
	s.BusinessChannel = &v
	return s
}

func (s *AuthorizeSaseRequest) Validate() error {
	return dara.Validate(s)
}
