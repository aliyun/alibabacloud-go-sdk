// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentSessionConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *GetAgentSessionConfigRequest
	GetId() *string
	SetJsonrpc(v string) *GetAgentSessionConfigRequest
	GetJsonrpc() *string
	SetParams(v *GetAgentSessionConfigRequestParams) *GetAgentSessionConfigRequest
	GetParams() *GetAgentSessionConfigRequestParams
}

type GetAgentSessionConfigRequest struct {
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
	Params *GetAgentSessionConfigRequestParams `json:"Params,omitempty" xml:"Params,omitempty" type:"Struct"`
}

func (s GetAgentSessionConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSessionConfigRequest) GoString() string {
	return s.String()
}

func (s *GetAgentSessionConfigRequest) GetId() *string {
	return s.Id
}

func (s *GetAgentSessionConfigRequest) GetJsonrpc() *string {
	return s.Jsonrpc
}

func (s *GetAgentSessionConfigRequest) GetParams() *GetAgentSessionConfigRequestParams {
	return s.Params
}

func (s *GetAgentSessionConfigRequest) SetId(v string) *GetAgentSessionConfigRequest {
	s.Id = &v
	return s
}

func (s *GetAgentSessionConfigRequest) SetJsonrpc(v string) *GetAgentSessionConfigRequest {
	s.Jsonrpc = &v
	return s
}

func (s *GetAgentSessionConfigRequest) SetParams(v *GetAgentSessionConfigRequestParams) *GetAgentSessionConfigRequest {
	s.Params = v
	return s
}

func (s *GetAgentSessionConfigRequest) Validate() error {
	if s.Params != nil {
		if err := s.Params.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAgentSessionConfigRequestParams struct {
	// The session ID returned by CreateAgentSession.
	//
	// This parameter is required.
	//
	// example:
	//
	// 4a2b5e2f-1385-4b0b-84bc-79c8f20c9ba3
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
}

func (s GetAgentSessionConfigRequestParams) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSessionConfigRequestParams) GoString() string {
	return s.String()
}

func (s *GetAgentSessionConfigRequestParams) GetSessionId() *string {
	return s.SessionId
}

func (s *GetAgentSessionConfigRequestParams) SetSessionId(v string) *GetAgentSessionConfigRequestParams {
	s.SessionId = &v
	return s
}

func (s *GetAgentSessionConfigRequestParams) Validate() error {
	return dara.Validate(s)
}
