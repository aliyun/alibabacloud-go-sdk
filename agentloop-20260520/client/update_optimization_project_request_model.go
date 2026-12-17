// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateOptimizationProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfig(v map[string]interface{}) *UpdateOptimizationProjectRequest
	GetConfig() map[string]interface{}
	SetDescription(v string) *UpdateOptimizationProjectRequest
	GetDescription() *string
	SetDisplayName(v string) *UpdateOptimizationProjectRequest
	GetDisplayName() *string
	SetClientToken(v string) *UpdateOptimizationProjectRequest
	GetClientToken() *string
}

type UpdateOptimizationProjectRequest struct {
	// The project configuration. trajectoryFilter is the trajectory filtering object, and the automation switch takes effect independently.
	Config map[string]interface{} `json:"config,omitempty" xml:"config,omitempty"`
	// The description can be up to 256 characters in length and cannot contain NUL characters. Pass an empty string to clear the description.
	//
	// example:
	//
	// Improve issue troubleshooting and answer accuracy
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name must be 1 to 128 single-line characters in length after leading and trailing whitespaces are removed.
	//
	// example:
	//
	// DingTalk Q&A optimization
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Specifies the idempotency token used for request retries. The maximum length is 256 UTF-8 bytes after leading and trailing whitespaces are removed. The gateway also accepts values passed in the JSON request body by legacy clients. If the value is passed in both places, the values must be identical.
	//
	// example:
	//
	// a1b2c3d4-1234-5678-90ab-cdef12345678
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s UpdateOptimizationProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateOptimizationProjectRequest) GoString() string {
	return s.String()
}

func (s *UpdateOptimizationProjectRequest) GetConfig() map[string]interface{} {
	return s.Config
}

func (s *UpdateOptimizationProjectRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateOptimizationProjectRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateOptimizationProjectRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateOptimizationProjectRequest) SetConfig(v map[string]interface{}) *UpdateOptimizationProjectRequest {
	s.Config = v
	return s
}

func (s *UpdateOptimizationProjectRequest) SetDescription(v string) *UpdateOptimizationProjectRequest {
	s.Description = &v
	return s
}

func (s *UpdateOptimizationProjectRequest) SetDisplayName(v string) *UpdateOptimizationProjectRequest {
	s.DisplayName = &v
	return s
}

func (s *UpdateOptimizationProjectRequest) SetClientToken(v string) *UpdateOptimizationProjectRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateOptimizationProjectRequest) Validate() error {
	return dara.Validate(s)
}
