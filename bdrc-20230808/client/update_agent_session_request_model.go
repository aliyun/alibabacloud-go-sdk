// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAgentSessionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *UpdateAgentSessionRequest
	GetClientToken() *string
	SetTitle(v string) *UpdateAgentSessionRequest
	GetTitle() *string
}

type UpdateAgentSessionRequest struct {
	// Ensures the idempotence of the request. Generate a parameter value on your client to ensure that the value is unique across different requests. The ClientToken parameter supports only ASCII characters and can be up to 64 characters in length.
	//
	// example:
	//
	// 7e9c1f2a-***-5a6b
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The session title. The maximum length is 128 characters.
	//
	// example:
	//
	// ECS backup***Hangzhou
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s UpdateAgentSessionRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAgentSessionRequest) GoString() string {
	return s.String()
}

func (s *UpdateAgentSessionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateAgentSessionRequest) GetTitle() *string {
	return s.Title
}

func (s *UpdateAgentSessionRequest) SetClientToken(v string) *UpdateAgentSessionRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateAgentSessionRequest) SetTitle(v string) *UpdateAgentSessionRequest {
	s.Title = &v
	return s
}

func (s *UpdateAgentSessionRequest) Validate() error {
	return dara.Validate(s)
}
