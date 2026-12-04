// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreatePersonalFeishuDocShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *CreatePersonalFeishuDocShrinkRequest
	GetAppToken() *string
	SetDescription(v string) *CreatePersonalFeishuDocShrinkRequest
	GetDescription() *string
	SetDirectoryId(v string) *CreatePersonalFeishuDocShrinkRequest
	GetDirectoryId() *string
	SetDocUrl(v string) *CreatePersonalFeishuDocShrinkRequest
	GetDocUrl() *string
	SetName(v string) *CreatePersonalFeishuDocShrinkRequest
	GetName() *string
	SetNotes(v string) *CreatePersonalFeishuDocShrinkRequest
	GetNotes() *string
	SetObjectBindingsShrink(v string) *CreatePersonalFeishuDocShrinkRequest
	GetObjectBindingsShrink() *string
	SetOperatingObjectName(v string) *CreatePersonalFeishuDocShrinkRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *CreatePersonalFeishuDocShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreatePersonalFeishuDocShrinkRequest
	GetOpsUserId() *string
	SetSourceTags(v string) *CreatePersonalFeishuDocShrinkRequest
	GetSourceTags() *string
	SetSyncConfigShrink(v string) *CreatePersonalFeishuDocShrinkRequest
	GetSyncConfigShrink() *string
	SetTenantId(v string) *CreatePersonalFeishuDocShrinkRequest
	GetTenantId() *string
}

type CreatePersonalFeishuDocShrinkRequest struct {
	// The platform application token issued by the console. If specified, the operation is performed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The pipeline description.
	//
	// example:
	//
	// Project design document
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The folder ID.
	//
	// example:
	//
	// dir_personal_child
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
	// The document URL.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example.feishu.cn/docx/doxcnExample
	DocUrl *string `json:"docUrl,omitempty" xml:"docUrl,omitempty"`
	// The updated name of the filter view.
	//
	// example:
	//
	// Project proposal
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The content of the meeting notes. This parameter is optional and is used for auxiliary analysis.
	//
	// example:
	//
	// Extract decisions and to-dos
	Notes *string `json:"notes,omitempty" xml:"notes,omitempty"`
	// The object bindings.
	ObjectBindingsShrink *string `json:"objectBindings,omitempty" xml:"objectBindings,omitempty"`
	// The name of the digital employee (operating object name). This parameter is optional.
	//
	// example:
	//
	// R&D assistant
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
	// The proxy user code, which is unique within the tenant. This parameter is used only when the application credential is configured as source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user ID, which is the WINNEXO platform user ID. This parameter is used only when the application credential is configured as winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The resource tags. This parameter is optional and accepts a JSON string list, such as ["tagA","tagB"].
	//
	// example:
	//
	// ["R&D"]
	SourceTags *string `json:"sourceTags,omitempty" xml:"sourceTags,omitempty"`
	// The synchronization settings.
	SyncConfigShrink *string `json:"syncConfig,omitempty" xml:"syncConfig,omitempty"`
	// The tenant ID.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s CreatePersonalFeishuDocShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreatePersonalFeishuDocShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreatePersonalFeishuDocShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreatePersonalFeishuDocShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreatePersonalFeishuDocShrinkRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *CreatePersonalFeishuDocShrinkRequest) GetDocUrl() *string {
	return s.DocUrl
}

func (s *CreatePersonalFeishuDocShrinkRequest) GetName() *string {
	return s.Name
}

func (s *CreatePersonalFeishuDocShrinkRequest) GetNotes() *string {
	return s.Notes
}

func (s *CreatePersonalFeishuDocShrinkRequest) GetObjectBindingsShrink() *string {
	return s.ObjectBindingsShrink
}

func (s *CreatePersonalFeishuDocShrinkRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *CreatePersonalFeishuDocShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreatePersonalFeishuDocShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreatePersonalFeishuDocShrinkRequest) GetSourceTags() *string {
	return s.SourceTags
}

func (s *CreatePersonalFeishuDocShrinkRequest) GetSyncConfigShrink() *string {
	return s.SyncConfigShrink
}

func (s *CreatePersonalFeishuDocShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreatePersonalFeishuDocShrinkRequest) SetAppToken(v string) *CreatePersonalFeishuDocShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *CreatePersonalFeishuDocShrinkRequest) SetDescription(v string) *CreatePersonalFeishuDocShrinkRequest {
	s.Description = &v
	return s
}

func (s *CreatePersonalFeishuDocShrinkRequest) SetDirectoryId(v string) *CreatePersonalFeishuDocShrinkRequest {
	s.DirectoryId = &v
	return s
}

func (s *CreatePersonalFeishuDocShrinkRequest) SetDocUrl(v string) *CreatePersonalFeishuDocShrinkRequest {
	s.DocUrl = &v
	return s
}

func (s *CreatePersonalFeishuDocShrinkRequest) SetName(v string) *CreatePersonalFeishuDocShrinkRequest {
	s.Name = &v
	return s
}

func (s *CreatePersonalFeishuDocShrinkRequest) SetNotes(v string) *CreatePersonalFeishuDocShrinkRequest {
	s.Notes = &v
	return s
}

func (s *CreatePersonalFeishuDocShrinkRequest) SetObjectBindingsShrink(v string) *CreatePersonalFeishuDocShrinkRequest {
	s.ObjectBindingsShrink = &v
	return s
}

func (s *CreatePersonalFeishuDocShrinkRequest) SetOperatingObjectName(v string) *CreatePersonalFeishuDocShrinkRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *CreatePersonalFeishuDocShrinkRequest) SetOpsUserCode(v string) *CreatePersonalFeishuDocShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreatePersonalFeishuDocShrinkRequest) SetOpsUserId(v string) *CreatePersonalFeishuDocShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreatePersonalFeishuDocShrinkRequest) SetSourceTags(v string) *CreatePersonalFeishuDocShrinkRequest {
	s.SourceTags = &v
	return s
}

func (s *CreatePersonalFeishuDocShrinkRequest) SetSyncConfigShrink(v string) *CreatePersonalFeishuDocShrinkRequest {
	s.SyncConfigShrink = &v
	return s
}

func (s *CreatePersonalFeishuDocShrinkRequest) SetTenantId(v string) *CreatePersonalFeishuDocShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *CreatePersonalFeishuDocShrinkRequest) Validate() error {
	return dara.Validate(s)
}
