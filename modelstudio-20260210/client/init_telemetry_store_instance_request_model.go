// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInitTelemetryStoreInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLocale(v string) *InitTelemetryStoreInstanceRequest
	GetLocale() *string
	SetServiceType(v string) *InitTelemetryStoreInstanceRequest
	GetServiceType() *string
	SetWorkspaceId(v string) *InitTelemetryStoreInstanceRequest
	GetWorkspaceId() *string
}

type InitTelemetryStoreInstanceRequest struct {
	// The language used to return business error messages. Valid values: `zh-CN` for Chinese, and `en-US` for English. Default value: `en-US`.
	//
	// example:
	//
	// zh-CN
	Locale *string `json:"locale,omitempty" xml:"locale,omitempty"`
	// The log storage type to query or initialize. `ModelAuditLog` indicates model audit logs. `ModelInferenceLog` indicates model inference logs.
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

func (s InitTelemetryStoreInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s InitTelemetryStoreInstanceRequest) GoString() string {
	return s.String()
}

func (s *InitTelemetryStoreInstanceRequest) GetLocale() *string {
	return s.Locale
}

func (s *InitTelemetryStoreInstanceRequest) GetServiceType() *string {
	return s.ServiceType
}

func (s *InitTelemetryStoreInstanceRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *InitTelemetryStoreInstanceRequest) SetLocale(v string) *InitTelemetryStoreInstanceRequest {
	s.Locale = &v
	return s
}

func (s *InitTelemetryStoreInstanceRequest) SetServiceType(v string) *InitTelemetryStoreInstanceRequest {
	s.ServiceType = &v
	return s
}

func (s *InitTelemetryStoreInstanceRequest) SetWorkspaceId(v string) *InitTelemetryStoreInstanceRequest {
	s.WorkspaceId = &v
	return s
}

func (s *InitTelemetryStoreInstanceRequest) Validate() error {
	return dara.Validate(s)
}
