// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateOptimizationProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfig(v map[string]interface{}) *CreateOptimizationProjectRequest
	GetConfig() map[string]interface{}
	SetDescription(v string) *CreateOptimizationProjectRequest
	GetDescription() *string
	SetDisplayName(v string) *CreateOptimizationProjectRequest
	GetDisplayName() *string
	SetProjectName(v string) *CreateOptimizationProjectRequest
	GetProjectName() *string
	SetClientToken(v string) *CreateOptimizationProjectRequest
	GetClientToken() *string
}

type CreateOptimizationProjectRequest struct {
	// The project configuration. trajectoryFilter is the trajectory filter object, and automation switches take effect independently.
	Config map[string]interface{} `json:"config,omitempty" xml:"config,omitempty"`
	// The description of the optimization project. The maximum length is 256 characters. NUL characters are not allowed.
	//
	// example:
	//
	// Improve issue troubleshooting and response accuracy
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the optimization project. The length is 1 to 128 single-line characters after leading and trailing whitespaces are removed.
	//
	// This parameter is required.
	//
	// example:
	//
	// DingTalk Q&A optimization
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The name of the optimization project. The length is 3 to 28 characters after leading and trailing whitespaces are removed. It can contain lowercase letters, digits, hyphens, and underscores, and must start and end with a lowercase letter or a digit.
	//
	// This parameter is required.
	//
	// example:
	//
	// dingtalk-qa
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The idempotency token. Use the same value for retries of the same request. The maximum length is 256 UTF-8 bytes after leading and trailing whitespaces are removed. The gateway also accepts values passed in the JSON request body by legacy clients. If the value is passed in both places, the values must be identical.
	//
	// example:
	//
	// a1b2c3d4-1234-5678-90ab-cdef12345678
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s CreateOptimizationProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateOptimizationProjectRequest) GoString() string {
	return s.String()
}

func (s *CreateOptimizationProjectRequest) GetConfig() map[string]interface{} {
	return s.Config
}

func (s *CreateOptimizationProjectRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateOptimizationProjectRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateOptimizationProjectRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *CreateOptimizationProjectRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateOptimizationProjectRequest) SetConfig(v map[string]interface{}) *CreateOptimizationProjectRequest {
	s.Config = v
	return s
}

func (s *CreateOptimizationProjectRequest) SetDescription(v string) *CreateOptimizationProjectRequest {
	s.Description = &v
	return s
}

func (s *CreateOptimizationProjectRequest) SetDisplayName(v string) *CreateOptimizationProjectRequest {
	s.DisplayName = &v
	return s
}

func (s *CreateOptimizationProjectRequest) SetProjectName(v string) *CreateOptimizationProjectRequest {
	s.ProjectName = &v
	return s
}

func (s *CreateOptimizationProjectRequest) SetClientToken(v string) *CreateOptimizationProjectRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateOptimizationProjectRequest) Validate() error {
	return dara.Validate(s)
}
