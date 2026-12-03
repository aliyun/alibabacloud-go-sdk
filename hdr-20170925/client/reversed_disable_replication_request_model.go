// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReversedDisableReplicationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSecurityToken(v string) *ReversedDisableReplicationRequest
	GetSecurityToken() *string
	SetServerId(v string) *ReversedDisableReplicationRequest
	GetServerId() *string
}

type ReversedDisableReplicationRequest struct {
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// ID of the protected server.
	//
	// example:
	//
	// sr-000cm9ax8sh2i6pc16u9
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
}

func (s ReversedDisableReplicationRequest) String() string {
	return dara.Prettify(s)
}

func (s ReversedDisableReplicationRequest) GoString() string {
	return s.String()
}

func (s *ReversedDisableReplicationRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *ReversedDisableReplicationRequest) GetServerId() *string {
	return s.ServerId
}

func (s *ReversedDisableReplicationRequest) SetSecurityToken(v string) *ReversedDisableReplicationRequest {
	s.SecurityToken = &v
	return s
}

func (s *ReversedDisableReplicationRequest) SetServerId(v string) *ReversedDisableReplicationRequest {
	s.ServerId = &v
	return s
}

func (s *ReversedDisableReplicationRequest) Validate() error {
	return dara.Validate(s)
}
