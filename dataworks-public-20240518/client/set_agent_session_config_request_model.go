// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetAgentSessionConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *SetAgentSessionConfigRequest
	GetId() *string
	SetJsonrpc(v string) *SetAgentSessionConfigRequest
	GetJsonrpc() *string
	SetParams(v *SetAgentSessionConfigRequestParams) *SetAgentSessionConfigRequest
	GetParams() *SetAgentSessionConfigRequestParams
}

type SetAgentSessionConfigRequest struct {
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
	Params *SetAgentSessionConfigRequestParams `json:"Params,omitempty" xml:"Params,omitempty" type:"Struct"`
}

func (s SetAgentSessionConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s SetAgentSessionConfigRequest) GoString() string {
	return s.String()
}

func (s *SetAgentSessionConfigRequest) GetId() *string {
	return s.Id
}

func (s *SetAgentSessionConfigRequest) GetJsonrpc() *string {
	return s.Jsonrpc
}

func (s *SetAgentSessionConfigRequest) GetParams() *SetAgentSessionConfigRequestParams {
	return s.Params
}

func (s *SetAgentSessionConfigRequest) SetId(v string) *SetAgentSessionConfigRequest {
	s.Id = &v
	return s
}

func (s *SetAgentSessionConfigRequest) SetJsonrpc(v string) *SetAgentSessionConfigRequest {
	s.Jsonrpc = &v
	return s
}

func (s *SetAgentSessionConfigRequest) SetParams(v *SetAgentSessionConfigRequestParams) *SetAgentSessionConfigRequest {
	s.Params = v
	return s
}

func (s *SetAgentSessionConfigRequest) Validate() error {
	if s.Params != nil {
		if err := s.Params.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SetAgentSessionConfigRequestParams struct {
	// Optional. The target execution mode. Valid values: plan, default, auto-edit, auto, and yolo. The actual valid values depend on the modes allowed for the current session.
	//
	// example:
	//
	// plan
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The ID of the target model. Specify a model ID supported by the current session.
	//
	// example:
	//
	// qwen3.8-max
	ModelId *string `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// Optional. The target reasoning effort. You can call ListAgentModels to query the reasoning effort levels supported by the target model. If you set this parameter to default, the default value of the model is used.
	//
	// example:
	//
	// medium
	ReasoningEffort *string `json:"ReasoningEffort,omitempty" xml:"ReasoningEffort,omitempty"`
	// The session ID returned by CreateAgentSession.
	//
	// This parameter is required.
	//
	// example:
	//
	// 4a2b5e2f-1385-4b0b-84bc-79c8f20c9ba3
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
}

func (s SetAgentSessionConfigRequestParams) String() string {
	return dara.Prettify(s)
}

func (s SetAgentSessionConfigRequestParams) GoString() string {
	return s.String()
}

func (s *SetAgentSessionConfigRequestParams) GetMode() *string {
	return s.Mode
}

func (s *SetAgentSessionConfigRequestParams) GetModelId() *string {
	return s.ModelId
}

func (s *SetAgentSessionConfigRequestParams) GetReasoningEffort() *string {
	return s.ReasoningEffort
}

func (s *SetAgentSessionConfigRequestParams) GetSessionId() *string {
	return s.SessionId
}

func (s *SetAgentSessionConfigRequestParams) SetMode(v string) *SetAgentSessionConfigRequestParams {
	s.Mode = &v
	return s
}

func (s *SetAgentSessionConfigRequestParams) SetModelId(v string) *SetAgentSessionConfigRequestParams {
	s.ModelId = &v
	return s
}

func (s *SetAgentSessionConfigRequestParams) SetReasoningEffort(v string) *SetAgentSessionConfigRequestParams {
	s.ReasoningEffort = &v
	return s
}

func (s *SetAgentSessionConfigRequestParams) SetSessionId(v string) *SetAgentSessionConfigRequestParams {
	s.SessionId = &v
	return s
}

func (s *SetAgentSessionConfigRequestParams) Validate() error {
	return dara.Validate(s)
}
