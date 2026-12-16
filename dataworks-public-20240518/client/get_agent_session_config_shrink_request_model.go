// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentSessionConfigShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *GetAgentSessionConfigShrinkRequest
	GetId() *string
	SetJsonrpc(v string) *GetAgentSessionConfigShrinkRequest
	GetJsonrpc() *string
	SetParamsShrink(v string) *GetAgentSessionConfigShrinkRequest
	GetParamsShrink() *string
}

type GetAgentSessionConfigShrinkRequest struct {
	// The request ID of the caller.
	//
	// example:
	//
	// session-config-001
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The JSON-RPC version.
	//
	// example:
	//
	// 2.0
	Jsonrpc *string `json:"Jsonrpc,omitempty" xml:"Jsonrpc,omitempty"`
	// The session configuration query request.
	//
	// This parameter is required.
	ParamsShrink *string `json:"Params,omitempty" xml:"Params,omitempty"`
}

func (s GetAgentSessionConfigShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSessionConfigShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetAgentSessionConfigShrinkRequest) GetId() *string {
	return s.Id
}

func (s *GetAgentSessionConfigShrinkRequest) GetJsonrpc() *string {
	return s.Jsonrpc
}

func (s *GetAgentSessionConfigShrinkRequest) GetParamsShrink() *string {
	return s.ParamsShrink
}

func (s *GetAgentSessionConfigShrinkRequest) SetId(v string) *GetAgentSessionConfigShrinkRequest {
	s.Id = &v
	return s
}

func (s *GetAgentSessionConfigShrinkRequest) SetJsonrpc(v string) *GetAgentSessionConfigShrinkRequest {
	s.Jsonrpc = &v
	return s
}

func (s *GetAgentSessionConfigShrinkRequest) SetParamsShrink(v string) *GetAgentSessionConfigShrinkRequest {
	s.ParamsShrink = &v
	return s
}

func (s *GetAgentSessionConfigShrinkRequest) Validate() error {
	return dara.Validate(s)
}
