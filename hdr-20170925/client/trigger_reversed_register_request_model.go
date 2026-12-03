// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTriggerReversedRegisterRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSecurityToken(v string) *TriggerReversedRegisterRequest
	GetSecurityToken() *string
	SetServerId(v string) *TriggerReversedRegisterRequest
	GetServerId() *string
}

type TriggerReversedRegisterRequest struct {
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// ID of the protected server
	//
	// example:
	//
	// sr-0007rvzart0bneyhl4q1
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
}

func (s TriggerReversedRegisterRequest) String() string {
	return dara.Prettify(s)
}

func (s TriggerReversedRegisterRequest) GoString() string {
	return s.String()
}

func (s *TriggerReversedRegisterRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *TriggerReversedRegisterRequest) GetServerId() *string {
	return s.ServerId
}

func (s *TriggerReversedRegisterRequest) SetSecurityToken(v string) *TriggerReversedRegisterRequest {
	s.SecurityToken = &v
	return s
}

func (s *TriggerReversedRegisterRequest) SetServerId(v string) *TriggerReversedRegisterRequest {
	s.ServerId = &v
	return s
}

func (s *TriggerReversedRegisterRequest) Validate() error {
	return dara.Validate(s)
}
