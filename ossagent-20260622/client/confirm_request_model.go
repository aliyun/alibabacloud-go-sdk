// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConfirmRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfirmed(v bool) *ConfirmRequest
	GetConfirmed() *bool
	SetPhase(v string) *ConfirmRequest
	GetPhase() *string
	SetReason(v string) *ConfirmRequest
	GetReason() *string
	SetSessionId(v string) *ConfirmRequest
	GetSessionId() *string
	SetToolCalls(v []*ConfirmRequestToolCalls) *ConfirmRequest
	GetToolCalls() []*ConfirmRequestToolCalls
	SetEnv(v string) *ConfirmRequest
	GetEnv() *string
}

type ConfirmRequest struct {
	// Specifies whether the tool execution is approved.
	//
	// example:
	//
	// true
	Confirmed *bool `json:"confirmed,omitempty" xml:"confirmed,omitempty"`
	// The current execution phase.
	//
	// example:
	//
	// PARAM_INPUT
	Phase *string `json:"phase,omitempty" xml:"phase,omitempty"`
	// The reason for the tool call decision.
	//
	// example:
	//
	// null
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
	// The ID of the Q&A session.
	//
	// example:
	//
	// UUID
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// The tool invocations.
	ToolCalls []*ConfirmRequestToolCalls `json:"toolCalls,omitempty" xml:"toolCalls,omitempty" type:"Repeated"`
	// The dedicated environment name of the agent.
	//
	// example:
	//
	// poc
	Env *string `json:"env,omitempty" xml:"env,omitempty"`
}

func (s ConfirmRequest) String() string {
	return dara.Prettify(s)
}

func (s ConfirmRequest) GoString() string {
	return s.String()
}

func (s *ConfirmRequest) GetConfirmed() *bool {
	return s.Confirmed
}

func (s *ConfirmRequest) GetPhase() *string {
	return s.Phase
}

func (s *ConfirmRequest) GetReason() *string {
	return s.Reason
}

func (s *ConfirmRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *ConfirmRequest) GetToolCalls() []*ConfirmRequestToolCalls {
	return s.ToolCalls
}

func (s *ConfirmRequest) GetEnv() *string {
	return s.Env
}

func (s *ConfirmRequest) SetConfirmed(v bool) *ConfirmRequest {
	s.Confirmed = &v
	return s
}

func (s *ConfirmRequest) SetPhase(v string) *ConfirmRequest {
	s.Phase = &v
	return s
}

func (s *ConfirmRequest) SetReason(v string) *ConfirmRequest {
	s.Reason = &v
	return s
}

func (s *ConfirmRequest) SetSessionId(v string) *ConfirmRequest {
	s.SessionId = &v
	return s
}

func (s *ConfirmRequest) SetToolCalls(v []*ConfirmRequestToolCalls) *ConfirmRequest {
	s.ToolCalls = v
	return s
}

func (s *ConfirmRequest) SetEnv(v string) *ConfirmRequest {
	s.Env = &v
	return s
}

func (s *ConfirmRequest) Validate() error {
	if s.ToolCalls != nil {
		for _, item := range s.ToolCalls {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ConfirmRequestToolCalls struct {
	// The tool ID returned by the Chat operation.
	//
	// example:
	//
	// call_662cc029b3444d8d923a7ea6
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The parameters for the tool invocation, returned by the Chat operation.
	//
	// example:
	//
	// {
	//
	//     "region": "cn-beijing",
	//
	//      "command": "api put-bucket-acl --bucket xxx --acl private"
	//
	// }
	Input map[string]interface{} `json:"input,omitempty" xml:"input,omitempty"`
	// The type of the tool invocation, returned by the Chat operation.
	//
	// example:
	//
	// create_bucket
	InputType *string `json:"inputType,omitempty" xml:"inputType,omitempty"`
	// The command executed during the tool invocation, returned by the Chat operation.
	//
	// example:
	//
	// {
	//
	//     "command": "api put-bucket-acl --bucket xxx --acl private",
	//
	//     "region": "cn-hangzhou"
	//
	// }
	ModifiedInput map[string]interface{} `json:"modifiedInput,omitempty" xml:"modifiedInput,omitempty"`
	// The consumer name.
	//
	// example:
	//
	// ossutil_safe
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// Specifies whether the user needs to provide the confirmed field. This value is returned by the Chat operation.
	//
	// example:
	//
	// true
	RequiresConfirmation *bool `json:"requiresConfirmation,omitempty" xml:"requiresConfirmation,omitempty"`
	// Specifies whether the user needs to provide modified parameters. This value is returned by the Chat operation.
	//
	// example:
	//
	// true
	RequiresParamInput *bool `json:"requiresParamInput,omitempty" xml:"requiresParamInput,omitempty"`
}

func (s ConfirmRequestToolCalls) String() string {
	return dara.Prettify(s)
}

func (s ConfirmRequestToolCalls) GoString() string {
	return s.String()
}

func (s *ConfirmRequestToolCalls) GetId() *string {
	return s.Id
}

func (s *ConfirmRequestToolCalls) GetInput() map[string]interface{} {
	return s.Input
}

func (s *ConfirmRequestToolCalls) GetInputType() *string {
	return s.InputType
}

func (s *ConfirmRequestToolCalls) GetModifiedInput() map[string]interface{} {
	return s.ModifiedInput
}

func (s *ConfirmRequestToolCalls) GetName() *string {
	return s.Name
}

func (s *ConfirmRequestToolCalls) GetRequiresConfirmation() *bool {
	return s.RequiresConfirmation
}

func (s *ConfirmRequestToolCalls) GetRequiresParamInput() *bool {
	return s.RequiresParamInput
}

func (s *ConfirmRequestToolCalls) SetId(v string) *ConfirmRequestToolCalls {
	s.Id = &v
	return s
}

func (s *ConfirmRequestToolCalls) SetInput(v map[string]interface{}) *ConfirmRequestToolCalls {
	s.Input = v
	return s
}

func (s *ConfirmRequestToolCalls) SetInputType(v string) *ConfirmRequestToolCalls {
	s.InputType = &v
	return s
}

func (s *ConfirmRequestToolCalls) SetModifiedInput(v map[string]interface{}) *ConfirmRequestToolCalls {
	s.ModifiedInput = v
	return s
}

func (s *ConfirmRequestToolCalls) SetName(v string) *ConfirmRequestToolCalls {
	s.Name = &v
	return s
}

func (s *ConfirmRequestToolCalls) SetRequiresConfirmation(v bool) *ConfirmRequestToolCalls {
	s.RequiresConfirmation = &v
	return s
}

func (s *ConfirmRequestToolCalls) SetRequiresParamInput(v bool) *ConfirmRequestToolCalls {
	s.RequiresParamInput = &v
	return s
}

func (s *ConfirmRequestToolCalls) Validate() error {
	return dara.Validate(s)
}
