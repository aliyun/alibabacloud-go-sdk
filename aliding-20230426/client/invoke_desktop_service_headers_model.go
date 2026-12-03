// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInvokeDesktopServiceHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *InvokeDesktopServiceHeaders
	GetCommonHeaders() map[string]*string
	SetAgentIdentityToken(v string) *InvokeDesktopServiceHeaders
	GetAgentIdentityToken() *string
	SetAgentProofToken(v string) *InvokeDesktopServiceHeaders
	GetAgentProofToken() *string
}

type InvokeDesktopServiceHeaders struct {
	CommonHeaders      map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	AgentIdentityToken *string            `json:"Agent-Identity-Token,omitempty" xml:"Agent-Identity-Token,omitempty"`
	AgentProofToken    *string            `json:"Agent-Proof-Token,omitempty" xml:"Agent-Proof-Token,omitempty"`
}

func (s InvokeDesktopServiceHeaders) String() string {
	return dara.Prettify(s)
}

func (s InvokeDesktopServiceHeaders) GoString() string {
	return s.String()
}

func (s *InvokeDesktopServiceHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *InvokeDesktopServiceHeaders) GetAgentIdentityToken() *string {
	return s.AgentIdentityToken
}

func (s *InvokeDesktopServiceHeaders) GetAgentProofToken() *string {
	return s.AgentProofToken
}

func (s *InvokeDesktopServiceHeaders) SetCommonHeaders(v map[string]*string) *InvokeDesktopServiceHeaders {
	s.CommonHeaders = v
	return s
}

func (s *InvokeDesktopServiceHeaders) SetAgentIdentityToken(v string) *InvokeDesktopServiceHeaders {
	s.AgentIdentityToken = &v
	return s
}

func (s *InvokeDesktopServiceHeaders) SetAgentProofToken(v string) *InvokeDesktopServiceHeaders {
	s.AgentProofToken = &v
	return s
}

func (s *InvokeDesktopServiceHeaders) Validate() error {
	return dara.Validate(s)
}
