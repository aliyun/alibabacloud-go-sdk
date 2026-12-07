// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteInvitationCodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInvitationCode(v string) *DeleteInvitationCodeRequest
	GetInvitationCode() *string
}

type DeleteInvitationCodeRequest struct {
	// The desktop client management invitation code to delete.
	//
	// example:
	//
	// 000000
	InvitationCode *string `json:"InvitationCode,omitempty" xml:"InvitationCode,omitempty"`
}

func (s DeleteInvitationCodeRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteInvitationCodeRequest) GoString() string {
	return s.String()
}

func (s *DeleteInvitationCodeRequest) GetInvitationCode() *string {
	return s.InvitationCode
}

func (s *DeleteInvitationCodeRequest) SetInvitationCode(v string) *DeleteInvitationCodeRequest {
	s.InvitationCode = &v
	return s
}

func (s *DeleteInvitationCodeRequest) Validate() error {
	return dara.Validate(s)
}
