// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTelemetrySettingsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetTelemetrySettingsResponseBody
	GetCode() *string
	SetData(v []*GetTelemetrySettingsResponseBodyData) *GetTelemetrySettingsResponseBody
	GetData() []*GetTelemetrySettingsResponseBodyData
	SetErrorMessage(v string) *GetTelemetrySettingsResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *GetTelemetrySettingsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetTelemetrySettingsResponseBody
	GetSuccess() *bool
}

type GetTelemetrySettingsResponseBody struct {
	// The business error code. This parameter is usually empty or not returned when the request is successful.
	//
	// example:
	//
	// Telemetry.InvalidParams
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The array of observability configuration records that meet the conditions. An empty array is returned if no matching configuration is found. Records with a disabled status are not automatically appended.
	Data []*GetTelemetrySettingsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The business error message. This parameter is usually empty or not returned when the request is successful. The language is determined by the locale parameter.
	//
	// example:
	//
	// Invalid request parameters
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The request ID, which is used to locate and troubleshoot issues.
	//
	// example:
	//
	// 01A1F397-6D12-12CF-9575-FF4383C5EA11
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - `true`: The request is successful.
	//
	// - `false`: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetTelemetrySettingsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetTelemetrySettingsResponseBody) GoString() string {
	return s.String()
}

func (s *GetTelemetrySettingsResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetTelemetrySettingsResponseBody) GetData() []*GetTelemetrySettingsResponseBodyData {
	return s.Data
}

func (s *GetTelemetrySettingsResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetTelemetrySettingsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetTelemetrySettingsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetTelemetrySettingsResponseBody) SetCode(v string) *GetTelemetrySettingsResponseBody {
	s.Code = &v
	return s
}

func (s *GetTelemetrySettingsResponseBody) SetData(v []*GetTelemetrySettingsResponseBodyData) *GetTelemetrySettingsResponseBody {
	s.Data = v
	return s
}

func (s *GetTelemetrySettingsResponseBody) SetErrorMessage(v string) *GetTelemetrySettingsResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *GetTelemetrySettingsResponseBody) SetRequestId(v string) *GetTelemetrySettingsResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetTelemetrySettingsResponseBody) SetSuccess(v bool) *GetTelemetrySettingsResponseBody {
	s.Success = &v
	return s
}

func (s *GetTelemetrySettingsResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetTelemetrySettingsResponseBodyData struct {
	// The resource ID of the observability configuration. The current value is `all`, which indicates all models.
	//
	// example:
	//
	// all
	ResourceId *string `json:"resourceId,omitempty" xml:"resourceId,omitempty"`
	// The resource type of the observability configuration. The value is `model` for model scenarios.
	//
	// example:
	//
	// model
	ResourceType *string `json:"resourceType,omitempty" xml:"resourceType,omitempty"`
	// The status of the observability configuration. The value is in lowercase. Valid values:
	//
	// - `enable`: enabled.
	//
	// - `disable`: disabled.
	//
	// example:
	//
	// enable
	TelemetryStatus *string `json:"telemetryStatus,omitempty" xml:"telemetryStatus,omitempty"`
	// The type of the observability configuration. Valid values:
	//
	// - `AuditLog`: model audit logs.
	//
	// - `InferenceLog`: model inference logs.
	//
	// example:
	//
	// AuditLog
	TelemetryType *string `json:"telemetryType,omitempty" xml:"telemetryType,omitempty"`
	// The ID of the workspace to which the observability configuration belongs.
	//
	// example:
	//
	// ws-xxxxxxxxxxxxxxxx
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s GetTelemetrySettingsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetTelemetrySettingsResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetTelemetrySettingsResponseBodyData) GetResourceId() *string {
	return s.ResourceId
}

func (s *GetTelemetrySettingsResponseBodyData) GetResourceType() *string {
	return s.ResourceType
}

func (s *GetTelemetrySettingsResponseBodyData) GetTelemetryStatus() *string {
	return s.TelemetryStatus
}

func (s *GetTelemetrySettingsResponseBodyData) GetTelemetryType() *string {
	return s.TelemetryType
}

func (s *GetTelemetrySettingsResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetTelemetrySettingsResponseBodyData) SetResourceId(v string) *GetTelemetrySettingsResponseBodyData {
	s.ResourceId = &v
	return s
}

func (s *GetTelemetrySettingsResponseBodyData) SetResourceType(v string) *GetTelemetrySettingsResponseBodyData {
	s.ResourceType = &v
	return s
}

func (s *GetTelemetrySettingsResponseBodyData) SetTelemetryStatus(v string) *GetTelemetrySettingsResponseBodyData {
	s.TelemetryStatus = &v
	return s
}

func (s *GetTelemetrySettingsResponseBodyData) SetTelemetryType(v string) *GetTelemetrySettingsResponseBodyData {
	s.TelemetryType = &v
	return s
}

func (s *GetTelemetrySettingsResponseBodyData) SetWorkspaceId(v string) *GetTelemetrySettingsResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *GetTelemetrySettingsResponseBodyData) Validate() error {
	return dara.Validate(s)
}
