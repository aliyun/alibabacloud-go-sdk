// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGroupAliDingChatShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *CreateGroupAliDingChatShrinkRequest
	GetAppToken() *string
	SetChatId(v string) *CreateGroupAliDingChatShrinkRequest
	GetChatId() *string
	SetChatName(v string) *CreateGroupAliDingChatShrinkRequest
	GetChatName() *string
	SetDescription(v string) *CreateGroupAliDingChatShrinkRequest
	GetDescription() *string
	SetDirectoryId(v string) *CreateGroupAliDingChatShrinkRequest
	GetDirectoryId() *string
	SetGroupId(v string) *CreateGroupAliDingChatShrinkRequest
	GetGroupId() *string
	SetHistoryStartTime(v string) *CreateGroupAliDingChatShrinkRequest
	GetHistoryStartTime() *string
	SetNotes(v string) *CreateGroupAliDingChatShrinkRequest
	GetNotes() *string
	SetOperatingObjectName(v string) *CreateGroupAliDingChatShrinkRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *CreateGroupAliDingChatShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreateGroupAliDingChatShrinkRequest
	GetOpsUserId() *string
	SetSourceTags(v string) *CreateGroupAliDingChatShrinkRequest
	GetSourceTags() *string
	SetTenantId(v string) *CreateGroupAliDingChatShrinkRequest
	GetTenantId() *string
	SetUpdateFrequencyShrink(v string) *CreateGroupAliDingChatShrinkRequest
	GetUpdateFrequencyShrink() *string
}

type CreateGroupAliDingChatShrinkRequest struct {
	// The platform application token issued by the console. If specified, the operation is performed with the identity of the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The chat ID, typically used for JSSDK.
	//
	// This parameter is required.
	//
	// example:
	//
	// cidxxxxxxxx
	ChatId *string `json:"chatId,omitempty" xml:"chatId,omitempty"`
	// The name of the group chat.
	//
	// example:
	//
	// Customer project group
	ChatName *string `json:"chatName,omitempty" xml:"chatName,omitempty"`
	// The description of the AI assistant.
	//
	// example:
	//
	// Customer group chat history
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The directory ID.
	//
	// example:
	//
	// exampleDirectoryId
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
	// The group ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleGroupId
	GroupId *string `json:"groupId,omitempty" xml:"groupId,omitempty"`
	// The start time of chat history collection.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-08-01
	HistoryStartTime *string `json:"historyStartTime,omitempty" xml:"historyStartTime,omitempty"`
	// The content of the meeting notes (optional), which is used for auxiliary analysis.
	//
	// example:
	//
	// Focus on identifying customer demands and to-do items
	Notes *string `json:"notes,omitempty" xml:"notes,omitempty"`
	// The name of the digital employee (the name of the operating object, optional).
	//
	// example:
	//
	// my-agent
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). You must specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The identifier value of the proxy user, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). You must specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The resource tags (optional). The value is a JSON array of strings, such as ["tagA","tagB"].
	//
	// example:
	//
	// ["Customer","Group chat"]
	SourceTags *string `json:"sourceTags,omitempty" xml:"sourceTags,omitempty"`
	// The ID of the tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The update frequency.
	UpdateFrequencyShrink *string `json:"updateFrequency,omitempty" xml:"updateFrequency,omitempty"`
}

func (s CreateGroupAliDingChatShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateGroupAliDingChatShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateGroupAliDingChatShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreateGroupAliDingChatShrinkRequest) GetChatId() *string {
	return s.ChatId
}

func (s *CreateGroupAliDingChatShrinkRequest) GetChatName() *string {
	return s.ChatName
}

func (s *CreateGroupAliDingChatShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateGroupAliDingChatShrinkRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *CreateGroupAliDingChatShrinkRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *CreateGroupAliDingChatShrinkRequest) GetHistoryStartTime() *string {
	return s.HistoryStartTime
}

func (s *CreateGroupAliDingChatShrinkRequest) GetNotes() *string {
	return s.Notes
}

func (s *CreateGroupAliDingChatShrinkRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *CreateGroupAliDingChatShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreateGroupAliDingChatShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreateGroupAliDingChatShrinkRequest) GetSourceTags() *string {
	return s.SourceTags
}

func (s *CreateGroupAliDingChatShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateGroupAliDingChatShrinkRequest) GetUpdateFrequencyShrink() *string {
	return s.UpdateFrequencyShrink
}

func (s *CreateGroupAliDingChatShrinkRequest) SetAppToken(v string) *CreateGroupAliDingChatShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *CreateGroupAliDingChatShrinkRequest) SetChatId(v string) *CreateGroupAliDingChatShrinkRequest {
	s.ChatId = &v
	return s
}

func (s *CreateGroupAliDingChatShrinkRequest) SetChatName(v string) *CreateGroupAliDingChatShrinkRequest {
	s.ChatName = &v
	return s
}

func (s *CreateGroupAliDingChatShrinkRequest) SetDescription(v string) *CreateGroupAliDingChatShrinkRequest {
	s.Description = &v
	return s
}

func (s *CreateGroupAliDingChatShrinkRequest) SetDirectoryId(v string) *CreateGroupAliDingChatShrinkRequest {
	s.DirectoryId = &v
	return s
}

func (s *CreateGroupAliDingChatShrinkRequest) SetGroupId(v string) *CreateGroupAliDingChatShrinkRequest {
	s.GroupId = &v
	return s
}

func (s *CreateGroupAliDingChatShrinkRequest) SetHistoryStartTime(v string) *CreateGroupAliDingChatShrinkRequest {
	s.HistoryStartTime = &v
	return s
}

func (s *CreateGroupAliDingChatShrinkRequest) SetNotes(v string) *CreateGroupAliDingChatShrinkRequest {
	s.Notes = &v
	return s
}

func (s *CreateGroupAliDingChatShrinkRequest) SetOperatingObjectName(v string) *CreateGroupAliDingChatShrinkRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *CreateGroupAliDingChatShrinkRequest) SetOpsUserCode(v string) *CreateGroupAliDingChatShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreateGroupAliDingChatShrinkRequest) SetOpsUserId(v string) *CreateGroupAliDingChatShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreateGroupAliDingChatShrinkRequest) SetSourceTags(v string) *CreateGroupAliDingChatShrinkRequest {
	s.SourceTags = &v
	return s
}

func (s *CreateGroupAliDingChatShrinkRequest) SetTenantId(v string) *CreateGroupAliDingChatShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *CreateGroupAliDingChatShrinkRequest) SetUpdateFrequencyShrink(v string) *CreateGroupAliDingChatShrinkRequest {
	s.UpdateFrequencyShrink = &v
	return s
}

func (s *CreateGroupAliDingChatShrinkRequest) Validate() error {
	return dara.Validate(s)
}
