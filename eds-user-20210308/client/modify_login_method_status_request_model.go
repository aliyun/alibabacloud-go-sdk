// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyLoginMethodStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *ModifyLoginMethodStatusRequest
	GetBusinessChannel() *string
	SetEnable(v bool) *ModifyLoginMethodStatusRequest
	GetEnable() *bool
	SetIdpId(v string) *ModifyLoginMethodStatusRequest
	GetIdpId() *string
}

type ModifyLoginMethodStatusRequest struct {
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// Specifies whether to enable the specified logon method.
	Enable *bool `json:"Enable,omitempty" xml:"Enable,omitempty"`
	// The ID of the identity source corresponding to the logon method.
	//
	// example:
	//
	// idp-hlyexfvwert9m8****
	IdpId *string `json:"IdpId,omitempty" xml:"IdpId,omitempty"`
}

func (s ModifyLoginMethodStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyLoginMethodStatusRequest) GoString() string {
	return s.String()
}

func (s *ModifyLoginMethodStatusRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *ModifyLoginMethodStatusRequest) GetEnable() *bool {
	return s.Enable
}

func (s *ModifyLoginMethodStatusRequest) GetIdpId() *string {
	return s.IdpId
}

func (s *ModifyLoginMethodStatusRequest) SetBusinessChannel(v string) *ModifyLoginMethodStatusRequest {
	s.BusinessChannel = &v
	return s
}

func (s *ModifyLoginMethodStatusRequest) SetEnable(v bool) *ModifyLoginMethodStatusRequest {
	s.Enable = &v
	return s
}

func (s *ModifyLoginMethodStatusRequest) SetIdpId(v string) *ModifyLoginMethodStatusRequest {
	s.IdpId = &v
	return s
}

func (s *ModifyLoginMethodStatusRequest) Validate() error {
	return dara.Validate(s)
}
