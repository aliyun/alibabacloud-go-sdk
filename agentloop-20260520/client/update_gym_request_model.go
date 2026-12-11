// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGymRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfig(v map[string]interface{}) *UpdateGymRequest
	GetConfig() map[string]interface{}
	SetDescription(v string) *UpdateGymRequest
	GetDescription() *string
	SetDesiredState(v string) *UpdateGymRequest
	GetDesiredState() *string
	SetDisplayName(v string) *UpdateGymRequest
	GetDisplayName() *string
	SetClientToken(v string) *UpdateGymRequest
	GetClientToken() *string
}

type UpdateGymRequest struct {
	// The type-specific extended configuration. The configuration is merged by explicit subfields.
	//
	// example:
	//
	// {}
	Config map[string]interface{} `json:"config,omitempty" xml:"config,omitempty"`
	// The description of the gym. The description can be up to 512 characters in length.
	//
	// example:
	//
	// Linux gym for the Q&A bot
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The desired O&M state. Valid values: active, draining, and disabled.
	//
	// example:
	//
	// draining
	DesiredState *string `json:"desiredState,omitempty" xml:"desiredState,omitempty"`
	// The display name of the gym. The name must be 1 to 128 characters in length.
	//
	// example:
	//
	// Q&A bot gym
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The optional idempotency token. The token can contain up to 64 ASCII characters.
	//
	// example:
	//
	// gym-request-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s UpdateGymRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateGymRequest) GoString() string {
	return s.String()
}

func (s *UpdateGymRequest) GetConfig() map[string]interface{} {
	return s.Config
}

func (s *UpdateGymRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateGymRequest) GetDesiredState() *string {
	return s.DesiredState
}

func (s *UpdateGymRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateGymRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateGymRequest) SetConfig(v map[string]interface{}) *UpdateGymRequest {
	s.Config = v
	return s
}

func (s *UpdateGymRequest) SetDescription(v string) *UpdateGymRequest {
	s.Description = &v
	return s
}

func (s *UpdateGymRequest) SetDesiredState(v string) *UpdateGymRequest {
	s.DesiredState = &v
	return s
}

func (s *UpdateGymRequest) SetDisplayName(v string) *UpdateGymRequest {
	s.DisplayName = &v
	return s
}

func (s *UpdateGymRequest) SetClientToken(v string) *UpdateGymRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateGymRequest) Validate() error {
	return dara.Validate(s)
}
