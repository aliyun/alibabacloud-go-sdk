// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableTelemetryRequest interface {
  dara.Model
  String() string
  GoString() string
  SetLocale(v string) *EnableTelemetryRequest
  GetLocale() *string 
  SetResourceId(v string) *EnableTelemetryRequest
  GetResourceId() *string 
  SetResourceType(v string) *EnableTelemetryRequest
  GetResourceType() *string 
  SetTelemetryType(v string) *EnableTelemetryRequest
  GetTelemetryType() *string 
  SetWorkspaceId(v string) *EnableTelemetryRequest
  GetWorkspaceId() *string 
}

type EnableTelemetryRequest struct {
  // The language of the returned business error messages. Valid values: `zh-CN` (Chinese) and `en-US` (English). Default value: `en-US`.
  // 
  // example:
  // 
  // zh-CN
  Locale *string `json:"locale,omitempty" xml:"locale,omitempty"`
  // The resource ID. Only `all` is supported, which indicates all models in the target workspace.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // all
  ResourceId *string `json:"resourceId,omitempty" xml:"resourceId,omitempty"`
  // The resource type. Only `model` is supported, which indicates a model.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // model
  ResourceType *string `json:"resourceType,omitempty" xml:"resourceType,omitempty"`
  // The telemetry type. Valid values: `AuditLog` for model audit logs, and `InferenceLog` for model inference logs. You must enable audit logs before enabling inference logs.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // AuditLog
  TelemetryType *string `json:"telemetryType,omitempty" xml:"telemetryType,omitempty"`
  // The ID of the workspace for which you want to enable model log telemetry.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // ws-xxxxxxxxxxxxxxxx
  WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s EnableTelemetryRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableTelemetryRequest) GoString() string {
  return s.String()
}

func (s *EnableTelemetryRequest) GetLocale() *string  {
  return s.Locale
}

func (s *EnableTelemetryRequest) GetResourceId() *string  {
  return s.ResourceId
}

func (s *EnableTelemetryRequest) GetResourceType() *string  {
  return s.ResourceType
}

func (s *EnableTelemetryRequest) GetTelemetryType() *string  {
  return s.TelemetryType
}

func (s *EnableTelemetryRequest) GetWorkspaceId() *string  {
  return s.WorkspaceId
}

func (s *EnableTelemetryRequest) SetLocale(v string) *EnableTelemetryRequest {
  s.Locale = &v
  return s
}

func (s *EnableTelemetryRequest) SetResourceId(v string) *EnableTelemetryRequest {
  s.ResourceId = &v
  return s
}

func (s *EnableTelemetryRequest) SetResourceType(v string) *EnableTelemetryRequest {
  s.ResourceType = &v
  return s
}

func (s *EnableTelemetryRequest) SetTelemetryType(v string) *EnableTelemetryRequest {
  s.TelemetryType = &v
  return s
}

func (s *EnableTelemetryRequest) SetWorkspaceId(v string) *EnableTelemetryRequest {
  s.WorkspaceId = &v
  return s
}

func (s *EnableTelemetryRequest) Validate() error {
  return dara.Validate(s)
}

