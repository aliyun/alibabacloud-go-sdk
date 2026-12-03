// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCommitFailoverRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSecurityToken(v string) *CommitFailoverRequest
	GetSecurityToken() *string
	SetServerId(v string) *CommitFailoverRequest
	GetServerId() *string
}

type CommitFailoverRequest struct {
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The ID of the protected server.
	//
	// example:
	//
	// sr-000bzkmmlwghq3soqry2
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
}

func (s CommitFailoverRequest) String() string {
	return dara.Prettify(s)
}

func (s CommitFailoverRequest) GoString() string {
	return s.String()
}

func (s *CommitFailoverRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *CommitFailoverRequest) GetServerId() *string {
	return s.ServerId
}

func (s *CommitFailoverRequest) SetSecurityToken(v string) *CommitFailoverRequest {
	s.SecurityToken = &v
	return s
}

func (s *CommitFailoverRequest) SetServerId(v string) *CommitFailoverRequest {
	s.ServerId = &v
	return s
}

func (s *CommitFailoverRequest) Validate() error {
	return dara.Validate(s)
}
