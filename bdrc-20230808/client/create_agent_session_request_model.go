// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentSessionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateAgentSessionRequest
	GetClientToken() *string
	SetTitle(v string) *CreateAgentSessionRequest
	GetTitle() *string
}

type CreateAgentSessionRequest struct {
	// Ensures the idempotence of the request. You can generate a parameter value on your client to ensure that the value is unique across different requests. The ClientToken parameter supports only ASCII characters and can be up to 64 characters in length.
	//
	// example:
	//
	// 7e9c1f2a-***-5a6b
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The title of the session. The title can be up to 256 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// ECS file **	- consultation
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s CreateAgentSessionRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentSessionRequest) GoString() string {
	return s.String()
}

func (s *CreateAgentSessionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateAgentSessionRequest) GetTitle() *string {
	return s.Title
}

func (s *CreateAgentSessionRequest) SetClientToken(v string) *CreateAgentSessionRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateAgentSessionRequest) SetTitle(v string) *CreateAgentSessionRequest {
	s.Title = &v
	return s
}

func (s *CreateAgentSessionRequest) Validate() error {
	return dara.Validate(s)
}
