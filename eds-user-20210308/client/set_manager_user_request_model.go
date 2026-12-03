// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetManagerUserRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *SetManagerUserRequest
	GetBusinessChannel() *string
	SetEndUserId(v string) *SetManagerUserRequest
	GetEndUserId() *string
	SetIsTenantManager(v bool) *SetManagerUserRequest
	GetIsTenantManager() *bool
}

type SetManagerUserRequest struct {
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The username of the convenience account.
	//
	// This parameter is required.
	//
	// example:
	//
	// alice
	EndUserId *string `json:"EndUserId,omitempty" xml:"EndUserId,omitempty"`
	// Specifies whether to set the user as a tenant administrator.
	IsTenantManager *bool `json:"IsTenantManager,omitempty" xml:"IsTenantManager,omitempty"`
}

func (s SetManagerUserRequest) String() string {
	return dara.Prettify(s)
}

func (s SetManagerUserRequest) GoString() string {
	return s.String()
}

func (s *SetManagerUserRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *SetManagerUserRequest) GetEndUserId() *string {
	return s.EndUserId
}

func (s *SetManagerUserRequest) GetIsTenantManager() *bool {
	return s.IsTenantManager
}

func (s *SetManagerUserRequest) SetBusinessChannel(v string) *SetManagerUserRequest {
	s.BusinessChannel = &v
	return s
}

func (s *SetManagerUserRequest) SetEndUserId(v string) *SetManagerUserRequest {
	s.EndUserId = &v
	return s
}

func (s *SetManagerUserRequest) SetIsTenantManager(v bool) *SetManagerUserRequest {
	s.IsTenantManager = &v
	return s
}

func (s *SetManagerUserRequest) Validate() error {
	return dara.Validate(s)
}
