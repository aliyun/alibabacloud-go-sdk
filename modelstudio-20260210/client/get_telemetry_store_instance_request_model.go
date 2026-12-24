// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTelemetryStoreInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLocale(v string) *GetTelemetryStoreInstanceRequest
	GetLocale() *string
	SetServiceType(v string) *GetTelemetryStoreInstanceRequest
	GetServiceType() *string
	SetWorkspaceId(v string) *GetTelemetryStoreInstanceRequest
	GetWorkspaceId() *string
}

type GetTelemetryStoreInstanceRequest struct {
	// The language used to return business error messages. Valid values: `zh-CN` for Chinese and `en-US` for English. Default value: `en-US`.
	//
	// example:
	//
	// zh-CN
	Locale *string `json:"locale,omitempty" xml:"locale,omitempty"`
	// The log storage type to query or initialize. Valid values: `ModelAuditLog` for model audit logs and `ModelInferenceLog` for model inference logs.
	//
	// This parameter is required.
	//
	// example:
	//
	// ModelAuditLog
	ServiceType *string `json:"serviceType,omitempty" xml:"serviceType,omitempty"`
	// The workspace ID, which is used for workspace authentication and call context. Model log storage instances are shared by the current account, service region, and log type, and are not independently created for each workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// ws-xxxxxxxxxxxxxxxx
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s GetTelemetryStoreInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTelemetryStoreInstanceRequest) GoString() string {
	return s.String()
}

func (s *GetTelemetryStoreInstanceRequest) GetLocale() *string {
	return s.Locale
}

func (s *GetTelemetryStoreInstanceRequest) GetServiceType() *string {
	return s.ServiceType
}

func (s *GetTelemetryStoreInstanceRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetTelemetryStoreInstanceRequest) SetLocale(v string) *GetTelemetryStoreInstanceRequest {
	s.Locale = &v
	return s
}

func (s *GetTelemetryStoreInstanceRequest) SetServiceType(v string) *GetTelemetryStoreInstanceRequest {
	s.ServiceType = &v
	return s
}

func (s *GetTelemetryStoreInstanceRequest) SetWorkspaceId(v string) *GetTelemetryStoreInstanceRequest {
	s.WorkspaceId = &v
	return s
}

func (s *GetTelemetryStoreInstanceRequest) Validate() error {
	return dara.Validate(s)
}
