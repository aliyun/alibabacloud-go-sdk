// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnregisterServerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSecurityToken(v string) *UnregisterServerRequest
	GetSecurityToken() *string
	SetServerId(v string) *UnregisterServerRequest
	GetServerId() *string
}

type UnregisterServerRequest struct {
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The ID of the protected server.
	//
	// This parameter is required.
	//
	// example:
	//
	// sr-000jf20efavec47ucq5g
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
}

func (s UnregisterServerRequest) String() string {
	return dara.Prettify(s)
}

func (s UnregisterServerRequest) GoString() string {
	return s.String()
}

func (s *UnregisterServerRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *UnregisterServerRequest) GetServerId() *string {
	return s.ServerId
}

func (s *UnregisterServerRequest) SetSecurityToken(v string) *UnregisterServerRequest {
	s.SecurityToken = &v
	return s
}

func (s *UnregisterServerRequest) SetServerId(v string) *UnregisterServerRequest {
	s.ServerId = &v
	return s
}

func (s *UnregisterServerRequest) Validate() error {
	return dara.Validate(s)
}
