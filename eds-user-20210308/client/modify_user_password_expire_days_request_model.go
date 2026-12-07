// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyUserPasswordExpireDaysRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *ModifyUserPasswordExpireDaysRequest
	GetBusinessChannel() *string
	SetEndUserIds(v []*string) *ModifyUserPasswordExpireDaysRequest
	GetEndUserIds() []*string
	SetPasswordExpireDays(v int32) *ModifyUserPasswordExpireDaysRequest
	GetPasswordExpireDays() *int32
}

type ModifyUserPasswordExpireDaysRequest struct {
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The list of usernames for which to set the password expiration period.
	//
	// This parameter is required.
	EndUserIds []*string `json:"EndUserIds,omitempty" xml:"EndUserIds,omitempty" type:"Repeated"`
	// The password expiration period for the user, in days.
	//
	// example:
	//
	// 30
	PasswordExpireDays *int32 `json:"PasswordExpireDays,omitempty" xml:"PasswordExpireDays,omitempty"`
}

func (s ModifyUserPasswordExpireDaysRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyUserPasswordExpireDaysRequest) GoString() string {
	return s.String()
}

func (s *ModifyUserPasswordExpireDaysRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *ModifyUserPasswordExpireDaysRequest) GetEndUserIds() []*string {
	return s.EndUserIds
}

func (s *ModifyUserPasswordExpireDaysRequest) GetPasswordExpireDays() *int32 {
	return s.PasswordExpireDays
}

func (s *ModifyUserPasswordExpireDaysRequest) SetBusinessChannel(v string) *ModifyUserPasswordExpireDaysRequest {
	s.BusinessChannel = &v
	return s
}

func (s *ModifyUserPasswordExpireDaysRequest) SetEndUserIds(v []*string) *ModifyUserPasswordExpireDaysRequest {
	s.EndUserIds = v
	return s
}

func (s *ModifyUserPasswordExpireDaysRequest) SetPasswordExpireDays(v int32) *ModifyUserPasswordExpireDaysRequest {
	s.PasswordExpireDays = &v
	return s
}

func (s *ModifyUserPasswordExpireDaysRequest) Validate() error {
	return dara.Validate(s)
}
