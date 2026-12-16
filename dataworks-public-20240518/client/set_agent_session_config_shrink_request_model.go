// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetAgentSessionConfigShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *SetAgentSessionConfigShrinkRequest
	GetId() *string
	SetJsonrpc(v string) *SetAgentSessionConfigShrinkRequest
	GetJsonrpc() *string
	SetParamsShrink(v string) *SetAgentSessionConfigShrinkRequest
	GetParamsShrink() *string
}

type SetAgentSessionConfigShrinkRequest struct {
	// The ID of the caller request.
	//
	// example:
	//
	// session-config-set-001
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The JSON-RPC version.
	//
	// example:
	//
	// 2.0
	Jsonrpc *string `json:"Jsonrpc,omitempty" xml:"Jsonrpc,omitempty"`
	// The session configuration update request.
	//
	// This parameter is required.
	ParamsShrink *string `json:"Params,omitempty" xml:"Params,omitempty"`
}

func (s SetAgentSessionConfigShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SetAgentSessionConfigShrinkRequest) GoString() string {
	return s.String()
}

func (s *SetAgentSessionConfigShrinkRequest) GetId() *string {
	return s.Id
}

func (s *SetAgentSessionConfigShrinkRequest) GetJsonrpc() *string {
	return s.Jsonrpc
}

func (s *SetAgentSessionConfigShrinkRequest) GetParamsShrink() *string {
	return s.ParamsShrink
}

func (s *SetAgentSessionConfigShrinkRequest) SetId(v string) *SetAgentSessionConfigShrinkRequest {
	s.Id = &v
	return s
}

func (s *SetAgentSessionConfigShrinkRequest) SetJsonrpc(v string) *SetAgentSessionConfigShrinkRequest {
	s.Jsonrpc = &v
	return s
}

func (s *SetAgentSessionConfigShrinkRequest) SetParamsShrink(v string) *SetAgentSessionConfigShrinkRequest {
	s.ParamsShrink = &v
	return s
}

func (s *SetAgentSessionConfigShrinkRequest) Validate() error {
	return dara.Validate(s)
}
