// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableTelemetryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLocale(v string) *DisableTelemetryRequest
	GetLocale() *string
	SetResourceId(v string) *DisableTelemetryRequest
	GetResourceId() *string
	SetResourceType(v string) *DisableTelemetryRequest
	GetResourceType() *string
	SetTelemetryType(v string) *DisableTelemetryRequest
	GetTelemetryType() *string
	SetWorkspaceId(v string) *DisableTelemetryRequest
	GetWorkspaceId() *string
}

type DisableTelemetryRequest struct {
	// The language used to return business error messages. `zh-CN`: Chinese. `en-US`: English. Default value: `en-US`.
	//
	// example:
	//
	// zh-CN
	Locale *string `json:"locale,omitempty" xml:"locale,omitempty"`
	// The resource ID. Currently, only `all` is supported, which indicates all models in the target workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// all
	ResourceId *string `json:"resourceId,omitempty" xml:"resourceId,omitempty"`
	// The resource type. Currently, only `model` is supported, which indicates a model.
	//
	// This parameter is required.
	//
	// example:
	//
	// model
	ResourceType *string `json:"resourceType,omitempty" xml:"resourceType,omitempty"`
	// The telemetry type to disable. `AuditLog`: model audit logs. `InferenceLog`: model inference logs. You must disable inference logs before disabling audit logs.
	//
	// This parameter is required.
	//
	// example:
	//
	// InferenceLog
	TelemetryType *string `json:"telemetryType,omitempty" xml:"telemetryType,omitempty"`
	// The ID of the workspace for which to disable model log telemetry.
	//
	// This parameter is required.
	//
	// example:
	//
	// ws-xxxxxxxxxxxxxxxx
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s DisableTelemetryRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableTelemetryRequest) GoString() string {
	return s.String()
}

func (s *DisableTelemetryRequest) GetLocale() *string {
	return s.Locale
}

func (s *DisableTelemetryRequest) GetResourceId() *string {
	return s.ResourceId
}

func (s *DisableTelemetryRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *DisableTelemetryRequest) GetTelemetryType() *string {
	return s.TelemetryType
}

func (s *DisableTelemetryRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *DisableTelemetryRequest) SetLocale(v string) *DisableTelemetryRequest {
	s.Locale = &v
	return s
}

func (s *DisableTelemetryRequest) SetResourceId(v string) *DisableTelemetryRequest {
	s.ResourceId = &v
	return s
}

func (s *DisableTelemetryRequest) SetResourceType(v string) *DisableTelemetryRequest {
	s.ResourceType = &v
	return s
}

func (s *DisableTelemetryRequest) SetTelemetryType(v string) *DisableTelemetryRequest {
	s.TelemetryType = &v
	return s
}

func (s *DisableTelemetryRequest) SetWorkspaceId(v string) *DisableTelemetryRequest {
	s.WorkspaceId = &v
	return s
}

func (s *DisableTelemetryRequest) Validate() error {
	return dara.Validate(s)
}
