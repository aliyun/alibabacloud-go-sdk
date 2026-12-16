// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *UpdateProjectRequest
	GetDescription() *string
	SetDevEnvironmentEnabled(v bool) *UpdateProjectRequest
	GetDevEnvironmentEnabled() *bool
	SetDevRoleDisabled(v bool) *UpdateProjectRequest
	GetDevRoleDisabled() *bool
	SetDisplayName(v string) *UpdateProjectRequest
	GetDisplayName() *string
	SetId(v int64) *UpdateProjectRequest
	GetId() *int64
	SetPaiTaskEnabled(v bool) *UpdateProjectRequest
	GetPaiTaskEnabled() *bool
	SetStatus(v string) *UpdateProjectRequest
	GetStatus() *string
}

type UpdateProjectRequest struct {
	// The description of the workspace.
	//
	// example:
	//
	// Financial analysis group project data development
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether to enable an independent development environment. Set this parameter to true to upgrade a workspace in basic mode to standard mode and enable an independent development environment. The development environment of a workspace in standard mode cannot be disabled.
	//
	// example:
	//
	// true
	DevEnvironmentEnabled *bool `json:"DevEnvironmentEnabled,omitempty" xml:"DevEnvironmentEnabled,omitempty"`
	// Specifies whether to disable the development role. Set this parameter to false to enable the development role, which allows users to edit workflows and code. After the development role is enabled, it cannot be disabled.
	//
	// example:
	//
	// false
	DevRoleDisabled *bool `json:"DevRoleDisabled,omitempty" xml:"DevRoleDisabled,omitempty"`
	// The display name of the workspace.
	//
	// example:
	//
	// Sora financial analysis Space
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The ID of the DataWorks workspace to update. You can obtain the ID from the PagingInfo.Projects[].Id field in the response of the [ListProjects](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListProjects) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Specifies whether to enable Platform for AI (PAI) task scheduling. A value of true indicates that PAI task scheduling is enabled. A value of false indicates that PAI task scheduling is disabled. Before you enable this feature for the first time, PAI must be activated for the current DataWorks tenant.
	//
	// example:
	//
	// true
	PaiTaskEnabled *bool `json:"PaiTaskEnabled,omitempty" xml:"PaiTaskEnabled,omitempty"`
	// Disables or enables the workspace. Valid values:
	//
	// - Available: enables the workspace.
	//
	// - Forbidden: disables the workspace.
	//
	// example:
	//
	// Forbidden
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s UpdateProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateProjectRequest) GoString() string {
	return s.String()
}

func (s *UpdateProjectRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateProjectRequest) GetDevEnvironmentEnabled() *bool {
	return s.DevEnvironmentEnabled
}

func (s *UpdateProjectRequest) GetDevRoleDisabled() *bool {
	return s.DevRoleDisabled
}

func (s *UpdateProjectRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateProjectRequest) GetId() *int64 {
	return s.Id
}

func (s *UpdateProjectRequest) GetPaiTaskEnabled() *bool {
	return s.PaiTaskEnabled
}

func (s *UpdateProjectRequest) GetStatus() *string {
	return s.Status
}

func (s *UpdateProjectRequest) SetDescription(v string) *UpdateProjectRequest {
	s.Description = &v
	return s
}

func (s *UpdateProjectRequest) SetDevEnvironmentEnabled(v bool) *UpdateProjectRequest {
	s.DevEnvironmentEnabled = &v
	return s
}

func (s *UpdateProjectRequest) SetDevRoleDisabled(v bool) *UpdateProjectRequest {
	s.DevRoleDisabled = &v
	return s
}

func (s *UpdateProjectRequest) SetDisplayName(v string) *UpdateProjectRequest {
	s.DisplayName = &v
	return s
}

func (s *UpdateProjectRequest) SetId(v int64) *UpdateProjectRequest {
	s.Id = &v
	return s
}

func (s *UpdateProjectRequest) SetPaiTaskEnabled(v bool) *UpdateProjectRequest {
	s.PaiTaskEnabled = &v
	return s
}

func (s *UpdateProjectRequest) SetStatus(v string) *UpdateProjectRequest {
	s.Status = &v
	return s
}

func (s *UpdateProjectRequest) Validate() error {
	return dara.Validate(s)
}
