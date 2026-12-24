// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTelemetrySettingsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLocale(v string) *GetTelemetrySettingsShrinkRequest
	GetLocale() *string
	SetResourceIdsShrink(v string) *GetTelemetrySettingsShrinkRequest
	GetResourceIdsShrink() *string
	SetResourceType(v string) *GetTelemetrySettingsShrinkRequest
	GetResourceType() *string
	SetTelemetryType(v string) *GetTelemetrySettingsShrinkRequest
	GetTelemetryType() *string
	SetWorkspaceId(v string) *GetTelemetrySettingsShrinkRequest
	GetWorkspaceId() *string
}

type GetTelemetrySettingsShrinkRequest struct {
	// The language used for returning business error messages. Valid values:
	//
	// - `zh-CN`: Chinese.
	//
	// - `en-US`: English.
	//
	// Default value: `en-US`.
	//
	// example:
	//
	// zh-CN
	Locale *string `json:"locale,omitempty" xml:"locale,omitempty"`
	// The array of resource IDs to query. Currently, only the JSON array `["all"]` is supported. The array length is fixed to 1, which indicates all models. Pass the value as an array without wrapping it in extra JSON string quotes.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["all"]
	ResourceIdsShrink *string `json:"resourceIds,omitempty" xml:"resourceIds,omitempty"`
	// The resource type. Currently, only `model` is supported, which indicates a model.
	//
	// This parameter is required.
	//
	// example:
	//
	// model
	ResourceType *string `json:"resourceType,omitempty" xml:"resourceType,omitempty"`
	// The observability type to query. Valid values:
	//
	// - `AuditLog`: model audit logs.
	//
	// - `InferenceLog`: model inference logs.
	//
	// This parameter is required.
	//
	// example:
	//
	// AuditLog
	TelemetryType *string `json:"telemetryType,omitempty" xml:"telemetryType,omitempty"`
	// The workspace ID used for authentication and determining the query scope. A sub-workspace queries only its own configurations. A main workspace may query configurations of multiple workspaces under the account. Refer to the workspaceId in the returned records.
	//
	// This parameter is required.
	//
	// example:
	//
	// ws-xxxxxxxxxxxxxxxx
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s GetTelemetrySettingsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTelemetrySettingsShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetTelemetrySettingsShrinkRequest) GetLocale() *string {
	return s.Locale
}

func (s *GetTelemetrySettingsShrinkRequest) GetResourceIdsShrink() *string {
	return s.ResourceIdsShrink
}

func (s *GetTelemetrySettingsShrinkRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *GetTelemetrySettingsShrinkRequest) GetTelemetryType() *string {
	return s.TelemetryType
}

func (s *GetTelemetrySettingsShrinkRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetTelemetrySettingsShrinkRequest) SetLocale(v string) *GetTelemetrySettingsShrinkRequest {
	s.Locale = &v
	return s
}

func (s *GetTelemetrySettingsShrinkRequest) SetResourceIdsShrink(v string) *GetTelemetrySettingsShrinkRequest {
	s.ResourceIdsShrink = &v
	return s
}

func (s *GetTelemetrySettingsShrinkRequest) SetResourceType(v string) *GetTelemetrySettingsShrinkRequest {
	s.ResourceType = &v
	return s
}

func (s *GetTelemetrySettingsShrinkRequest) SetTelemetryType(v string) *GetTelemetrySettingsShrinkRequest {
	s.TelemetryType = &v
	return s
}

func (s *GetTelemetrySettingsShrinkRequest) SetWorkspaceId(v string) *GetTelemetrySettingsShrinkRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetTelemetrySettingsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
