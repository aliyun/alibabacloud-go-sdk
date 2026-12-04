// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTenantDirectoryShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *UpdateTenantDirectoryShrinkRequest
	GetAppToken() *string
	SetChangeRecordEnabled(v bool) *UpdateTenantDirectoryShrinkRequest
	GetChangeRecordEnabled() *bool
	SetDescription(v string) *UpdateTenantDirectoryShrinkRequest
	GetDescription() *string
	SetDirectoryId(v string) *UpdateTenantDirectoryShrinkRequest
	GetDirectoryId() *string
	SetName(v string) *UpdateTenantDirectoryShrinkRequest
	GetName() *string
	SetOoVisibilityMode(v string) *UpdateTenantDirectoryShrinkRequest
	GetOoVisibilityMode() *string
	SetOperatingObjectNamesShrink(v string) *UpdateTenantDirectoryShrinkRequest
	GetOperatingObjectNamesShrink() *string
	SetOpsUserCode(v string) *UpdateTenantDirectoryShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *UpdateTenantDirectoryShrinkRequest
	GetOpsUserId() *string
	SetParentId(v int64) *UpdateTenantDirectoryShrinkRequest
	GetParentId() *int64
	SetPath(v string) *UpdateTenantDirectoryShrinkRequest
	GetPath() *string
	SetTenantId(v string) *UpdateTenantDirectoryShrinkRequest
	GetTenantId() *string
}

type UpdateTenantDirectoryShrinkRequest struct {
	// The platform application credential. Pass this parameter when using the application proxy mode, and specify the operator by using opsUserId or opsUserCode based on the application configuration. Do not use real credentials in logs or public examples.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// Specifies whether to generate AI version summaries for subsequent content updates. Valid values: true: enabled. false: disabled. If this parameter is omitted or set to null, the configuration is not modified. Disabling this feature does not delete existing summaries. This parameter is supported only for standard enterprise knowledge base root directories.
	ChangeRecordEnabled *bool `json:"changeRecordEnabled,omitempty" xml:"changeRecordEnabled,omitempty"`
	// The new directory description. If this parameter is omitted or set to null, the original value is retained.
	//
	// example:
	//
	// Team product materials and operation guides
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The business ID of the enterprise knowledge base directory for the current tenant. This is not an internal primary key. When digital employee associations or version summary configurations are included, the target must be a standard enterprise knowledge base root directory.
	//
	// example:
	//
	// kb-example
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
	// The new directory name. The name can be up to 256 characters in length. If this parameter is omitted or set to null, the original value is retained.
	//
	// example:
	//
	// Product Knowledge Base
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The digital employee association mode. Valid values: ALL: indicates that the directory is visible to all digital employees, and operatingObjectNames can only be omitted, set to null, or set to an empty array. SPECIFIED: indicates that the directory is associated based on a list, and operatingObjectNames must be explicitly provided. An empty array indicates that no employees are associated. If this parameter is omitted or set to null, the association configuration is not modified. This parameter is supported only for standard enterprise knowledge base root directories.
	//
	// example:
	//
	// SPECIFIED
	OoVisibilityMode *string `json:"ooVisibilityMode,omitempty" xml:"ooVisibilityMode,omitempty"`
	// The list of internal names of the specified associated digital employees. This parameter must be used together with ooVisibilityMode. This parameter is required when ooVisibilityMode is set to SPECIFIED. An empty array indicates that all associations are cleared. When ooVisibilityMode is set to ALL, this parameter can only be omitted, set to null, or set to an empty array. A maximum of 100 items are allowed. Each item must be 1 to 256 characters in length after leading and trailing spaces are removed. The server validates that the employees exist and are available in the current tenant, and fully replaces the associations after deduplication.
	OperatingObjectNamesShrink *string `json:"operatingObjectNames,omitempty" xml:"operatingObjectNames,omitempty"`
	// The unique code of the proxied user within the tenant. This parameter is used only when the identity mapping mode of the application credential is source_uid. You cannot use this parameter to bypass tenant or knowledge base permission validation.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The ID of the proxied WINNEXO platform user. This parameter is used only when the identity mapping mode of the application credential is winnexo_uid. You cannot use this parameter to bypass tenant or knowledge base permission validation.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The internal primary key of the new parent folder. If this parameter is omitted or set to null, the original parent folder is retained. If a non-null value is passed, knowledge base management permissions on the knowledge base to which the target parent folder belongs are required. This parameter cannot be committed together with digital employee associate or version summary configurations.
	//
	// example:
	//
	// 1001
	ParentId *int64 `json:"parentId,omitempty" xml:"parentId,omitempty"`
	// The new directory path. If this parameter is omitted or set to null, a new path is not explicitly specified and is processed by the directory service.
	//
	// example:
	//
	// /Product Knowledge Base
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The ID of the target tenant. This parameter is used for tenant routing in public requests. The server authentication chain validates access permissions based on this parameter. You cannot use this parameter to access unauthorized tenants.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s UpdateTenantDirectoryShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateTenantDirectoryShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateTenantDirectoryShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *UpdateTenantDirectoryShrinkRequest) GetChangeRecordEnabled() *bool {
	return s.ChangeRecordEnabled
}

func (s *UpdateTenantDirectoryShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateTenantDirectoryShrinkRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *UpdateTenantDirectoryShrinkRequest) GetName() *string {
	return s.Name
}

func (s *UpdateTenantDirectoryShrinkRequest) GetOoVisibilityMode() *string {
	return s.OoVisibilityMode
}

func (s *UpdateTenantDirectoryShrinkRequest) GetOperatingObjectNamesShrink() *string {
	return s.OperatingObjectNamesShrink
}

func (s *UpdateTenantDirectoryShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *UpdateTenantDirectoryShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *UpdateTenantDirectoryShrinkRequest) GetParentId() *int64 {
	return s.ParentId
}

func (s *UpdateTenantDirectoryShrinkRequest) GetPath() *string {
	return s.Path
}

func (s *UpdateTenantDirectoryShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *UpdateTenantDirectoryShrinkRequest) SetAppToken(v string) *UpdateTenantDirectoryShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *UpdateTenantDirectoryShrinkRequest) SetChangeRecordEnabled(v bool) *UpdateTenantDirectoryShrinkRequest {
	s.ChangeRecordEnabled = &v
	return s
}

func (s *UpdateTenantDirectoryShrinkRequest) SetDescription(v string) *UpdateTenantDirectoryShrinkRequest {
	s.Description = &v
	return s
}

func (s *UpdateTenantDirectoryShrinkRequest) SetDirectoryId(v string) *UpdateTenantDirectoryShrinkRequest {
	s.DirectoryId = &v
	return s
}

func (s *UpdateTenantDirectoryShrinkRequest) SetName(v string) *UpdateTenantDirectoryShrinkRequest {
	s.Name = &v
	return s
}

func (s *UpdateTenantDirectoryShrinkRequest) SetOoVisibilityMode(v string) *UpdateTenantDirectoryShrinkRequest {
	s.OoVisibilityMode = &v
	return s
}

func (s *UpdateTenantDirectoryShrinkRequest) SetOperatingObjectNamesShrink(v string) *UpdateTenantDirectoryShrinkRequest {
	s.OperatingObjectNamesShrink = &v
	return s
}

func (s *UpdateTenantDirectoryShrinkRequest) SetOpsUserCode(v string) *UpdateTenantDirectoryShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *UpdateTenantDirectoryShrinkRequest) SetOpsUserId(v string) *UpdateTenantDirectoryShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *UpdateTenantDirectoryShrinkRequest) SetParentId(v int64) *UpdateTenantDirectoryShrinkRequest {
	s.ParentId = &v
	return s
}

func (s *UpdateTenantDirectoryShrinkRequest) SetPath(v string) *UpdateTenantDirectoryShrinkRequest {
	s.Path = &v
	return s
}

func (s *UpdateTenantDirectoryShrinkRequest) SetTenantId(v string) *UpdateTenantDirectoryShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *UpdateTenantDirectoryShrinkRequest) Validate() error {
	return dara.Validate(s)
}
