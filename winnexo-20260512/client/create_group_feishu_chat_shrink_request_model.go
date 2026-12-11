// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGroupFeishuChatShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *CreateGroupFeishuChatShrinkRequest
	GetAppToken() *string
	SetChatId(v string) *CreateGroupFeishuChatShrinkRequest
	GetChatId() *string
	SetDescription(v string) *CreateGroupFeishuChatShrinkRequest
	GetDescription() *string
	SetDirectoryId(v string) *CreateGroupFeishuChatShrinkRequest
	GetDirectoryId() *string
	SetGroupId(v string) *CreateGroupFeishuChatShrinkRequest
	GetGroupId() *string
	SetHistoryStartTime(v string) *CreateGroupFeishuChatShrinkRequest
	GetHistoryStartTime() *string
	SetNotes(v string) *CreateGroupFeishuChatShrinkRequest
	GetNotes() *string
	SetOperatingObjectName(v string) *CreateGroupFeishuChatShrinkRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *CreateGroupFeishuChatShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreateGroupFeishuChatShrinkRequest
	GetOpsUserId() *string
	SetSourceTags(v string) *CreateGroupFeishuChatShrinkRequest
	GetSourceTags() *string
	SetTenantId(v string) *CreateGroupFeishuChatShrinkRequest
	GetTenantId() *string
	SetUpdateFrequencyShrink(v string) *CreateGroupFeishuChatShrinkRequest
	GetUpdateFrequencyShrink() *string
}

type CreateGroupFeishuChatShrinkRequest struct {
	// The platform application token issued by the console. If specified, the operation is performed as the user identified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The DingTalk group chat ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cidxxxxxxxx
	ChatId *string `json:"chatId,omitempty" xml:"chatId,omitempty"`
	// The pipeline description.
	//
	// example:
	//
	// string_value
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The folder ID.
	//
	// example:
	//
	// exampleDirectoryId
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
	// The project group ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleGroupId
	GroupId *string `json:"groupId,omitempty" xml:"groupId,omitempty"`
	// The start time of historical messages. The format is YYYY-MM-DD or YYYY-MM-DD HH:MM:SS. If you do not specify this parameter, all visible historical messages are pulled.
	//
	// example:
	//
	// 2026-08-01
	HistoryStartTime *string `json:"historyStartTime,omitempty" xml:"historyStartTime,omitempty"`
	// The meeting notes content (optional). This content is used for auxiliary analysis.
	//
	// example:
	//
	// Focus on identifying customer requirements and to-do items
	Notes *string `json:"notes,omitempty" xml:"notes,omitempty"`
	// The name of the digital worker (the name of the operating object, optional).
	//
	// example:
	//
	// string_value
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserId. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Specify either this parameter or opsUserCode. If both are specified, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The source tags.
	//
	// example:
	//
	// ["Important", "Document"]
	SourceTags *string `json:"sourceTags,omitempty" xml:"sourceTags,omitempty"`
	// The tenant ID. This is a common parameter. If you use winnexo-cli, explicitly specify this parameter by using --tenant-id.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The feature update frequency.
	UpdateFrequencyShrink *string `json:"updateFrequency,omitempty" xml:"updateFrequency,omitempty"`
}

func (s CreateGroupFeishuChatShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateGroupFeishuChatShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateGroupFeishuChatShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreateGroupFeishuChatShrinkRequest) GetChatId() *string {
	return s.ChatId
}

func (s *CreateGroupFeishuChatShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateGroupFeishuChatShrinkRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *CreateGroupFeishuChatShrinkRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *CreateGroupFeishuChatShrinkRequest) GetHistoryStartTime() *string {
	return s.HistoryStartTime
}

func (s *CreateGroupFeishuChatShrinkRequest) GetNotes() *string {
	return s.Notes
}

func (s *CreateGroupFeishuChatShrinkRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *CreateGroupFeishuChatShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreateGroupFeishuChatShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreateGroupFeishuChatShrinkRequest) GetSourceTags() *string {
	return s.SourceTags
}

func (s *CreateGroupFeishuChatShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateGroupFeishuChatShrinkRequest) GetUpdateFrequencyShrink() *string {
	return s.UpdateFrequencyShrink
}

func (s *CreateGroupFeishuChatShrinkRequest) SetAppToken(v string) *CreateGroupFeishuChatShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *CreateGroupFeishuChatShrinkRequest) SetChatId(v string) *CreateGroupFeishuChatShrinkRequest {
	s.ChatId = &v
	return s
}

func (s *CreateGroupFeishuChatShrinkRequest) SetDescription(v string) *CreateGroupFeishuChatShrinkRequest {
	s.Description = &v
	return s
}

func (s *CreateGroupFeishuChatShrinkRequest) SetDirectoryId(v string) *CreateGroupFeishuChatShrinkRequest {
	s.DirectoryId = &v
	return s
}

func (s *CreateGroupFeishuChatShrinkRequest) SetGroupId(v string) *CreateGroupFeishuChatShrinkRequest {
	s.GroupId = &v
	return s
}

func (s *CreateGroupFeishuChatShrinkRequest) SetHistoryStartTime(v string) *CreateGroupFeishuChatShrinkRequest {
	s.HistoryStartTime = &v
	return s
}

func (s *CreateGroupFeishuChatShrinkRequest) SetNotes(v string) *CreateGroupFeishuChatShrinkRequest {
	s.Notes = &v
	return s
}

func (s *CreateGroupFeishuChatShrinkRequest) SetOperatingObjectName(v string) *CreateGroupFeishuChatShrinkRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *CreateGroupFeishuChatShrinkRequest) SetOpsUserCode(v string) *CreateGroupFeishuChatShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreateGroupFeishuChatShrinkRequest) SetOpsUserId(v string) *CreateGroupFeishuChatShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreateGroupFeishuChatShrinkRequest) SetSourceTags(v string) *CreateGroupFeishuChatShrinkRequest {
	s.SourceTags = &v
	return s
}

func (s *CreateGroupFeishuChatShrinkRequest) SetTenantId(v string) *CreateGroupFeishuChatShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *CreateGroupFeishuChatShrinkRequest) SetUpdateFrequencyShrink(v string) *CreateGroupFeishuChatShrinkRequest {
	s.UpdateFrequencyShrink = &v
	return s
}

func (s *CreateGroupFeishuChatShrinkRequest) Validate() error {
	return dara.Validate(s)
}
