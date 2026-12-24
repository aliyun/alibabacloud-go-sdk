// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTelemetrySettingsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLocale(v string) *GetTelemetrySettingsRequest
	GetLocale() *string
	SetResourceIds(v []*string) *GetTelemetrySettingsRequest
	GetResourceIds() []*string
	SetResourceType(v string) *GetTelemetrySettingsRequest
	GetResourceType() *string
	SetTelemetryType(v string) *GetTelemetrySettingsRequest
	GetTelemetryType() *string
	SetWorkspaceId(v string) *GetTelemetrySettingsRequest
	GetWorkspaceId() *string
}

type GetTelemetrySettingsRequest struct {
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
	ResourceIds []*string `json:"resourceIds,omitempty" xml:"resourceIds,omitempty" type:"Repeated"`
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

func (s GetTelemetrySettingsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTelemetrySettingsRequest) GoString() string {
	return s.String()
}

func (s *GetTelemetrySettingsRequest) GetLocale() *string {
	return s.Locale
}

func (s *GetTelemetrySettingsRequest) GetResourceIds() []*string {
	return s.ResourceIds
}

func (s *GetTelemetrySettingsRequest) GetResourceType() *string {
	return s.ResourceType
}

func (s *GetTelemetrySettingsRequest) GetTelemetryType() *string {
	return s.TelemetryType
}

func (s *GetTelemetrySettingsRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetTelemetrySettingsRequest) SetLocale(v string) *GetTelemetrySettingsRequest {
	s.Locale = &v
	return s
}

func (s *GetTelemetrySettingsRequest) SetResourceIds(v []*string) *GetTelemetrySettingsRequest {
	s.ResourceIds = v
	return s
}

func (s *GetTelemetrySettingsRequest) SetResourceType(v string) *GetTelemetrySettingsRequest {
	s.ResourceType = &v
	return s
}

func (s *GetTelemetrySettingsRequest) SetTelemetryType(v string) *GetTelemetrySettingsRequest {
	s.TelemetryType = &v
	return s
}

func (s *GetTelemetrySettingsRequest) SetWorkspaceId(v string) *GetTelemetrySettingsRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetTelemetrySettingsRequest) Validate() error {
	return dara.Validate(s)
}
