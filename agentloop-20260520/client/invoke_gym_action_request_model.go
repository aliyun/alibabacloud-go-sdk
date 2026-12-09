// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInvokeGymActionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAction(v string) *InvokeGymActionRequest
	GetAction() *string
	SetParams(v map[string]interface{}) *InvokeGymActionRequest
	GetParams() map[string]interface{}
	SetTriggerId(v string) *InvokeGymActionRequest
	GetTriggerId() *string
	SetClientToken(v string) *InvokeGymActionRequest
	GetClientToken() *string
}

type InvokeGymActionRequest struct {
	// The name of the gym action. Currently, only smoke is supported, which asynchronously triggers a cloud smoke test.
	//
	// This parameter is required.
	//
	// example:
	//
	// smoke
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// The extended parameters for the action. When the action is set to smoke, the following parameters are supported: sampleInput (a JSON object or string) and force (a Boolean value, default value: false).
	//
	// example:
	//
	// {"sampleInput":{"query":"Return the connectivity self-check response"},"force":false}
	Params map[string]interface{} `json:"params,omitempty" xml:"params,omitempty"`
	// The optional trigger ID for the action. The ID must be 1 to 64 characters in length and is deduplicated within 24 hours. If you omit this parameter, the server generates the ID.
	//
	// example:
	//
	// smoke-001
	TriggerId *string `json:"triggerId,omitempty" xml:"triggerId,omitempty"`
	// The optional client token for idempotency. The token can contain up to 64 ASCII characters.
	//
	// example:
	//
	// gym-action-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s InvokeGymActionRequest) String() string {
	return dara.Prettify(s)
}

func (s InvokeGymActionRequest) GoString() string {
	return s.String()
}

func (s *InvokeGymActionRequest) GetAction() *string {
	return s.Action
}

func (s *InvokeGymActionRequest) GetParams() map[string]interface{} {
	return s.Params
}

func (s *InvokeGymActionRequest) GetTriggerId() *string {
	return s.TriggerId
}

func (s *InvokeGymActionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *InvokeGymActionRequest) SetAction(v string) *InvokeGymActionRequest {
	s.Action = &v
	return s
}

func (s *InvokeGymActionRequest) SetParams(v map[string]interface{}) *InvokeGymActionRequest {
	s.Params = v
	return s
}

func (s *InvokeGymActionRequest) SetTriggerId(v string) *InvokeGymActionRequest {
	s.TriggerId = &v
	return s
}

func (s *InvokeGymActionRequest) SetClientToken(v string) *InvokeGymActionRequest {
	s.ClientToken = &v
	return s
}

func (s *InvokeGymActionRequest) Validate() error {
	return dara.Validate(s)
}
