// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreatePersonalFeishuChatRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *CreatePersonalFeishuChatRequest
	GetAppToken() *string
	SetChatId(v string) *CreatePersonalFeishuChatRequest
	GetChatId() *string
	SetDescription(v string) *CreatePersonalFeishuChatRequest
	GetDescription() *string
	SetDirectoryId(v string) *CreatePersonalFeishuChatRequest
	GetDirectoryId() *string
	SetHistoryStartTime(v string) *CreatePersonalFeishuChatRequest
	GetHistoryStartTime() *string
	SetNotes(v string) *CreatePersonalFeishuChatRequest
	GetNotes() *string
	SetOperatingObjectName(v string) *CreatePersonalFeishuChatRequest
	GetOperatingObjectName() *string
	SetOpsUserCode(v string) *CreatePersonalFeishuChatRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreatePersonalFeishuChatRequest
	GetOpsUserId() *string
	SetSourceTags(v string) *CreatePersonalFeishuChatRequest
	GetSourceTags() *string
	SetTenantId(v string) *CreatePersonalFeishuChatRequest
	GetTenantId() *string
	SetUpdateFrequency(v *CreatePersonalFeishuChatRequestUpdateFrequency) *CreatePersonalFeishuChatRequest
	GetUpdateFrequency() *CreatePersonalFeishuChatRequestUpdateFrequency
}

type CreatePersonalFeishuChatRequest struct {
	// The platform application token issued by the console. If this parameter is specified, the operation is performed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The group chat ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// oc_abc123
	ChatId *string `json:"chatId,omitempty" xml:"chatId,omitempty"`
	// The description.
	//
	// example:
	//
	// Product R&D group chat history
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The directory ID.
	//
	// example:
	//
	// dir_personal_1
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
	// The start time of historical messages. The YYYY-MM-DD or YYYY-MM-DD HH:MM:SS format is supported. If this parameter is not specified, all visible history is pulled.
	//
	// example:
	//
	// 2026-08-01 00:00:00
	HistoryStartTime *string `json:"historyStartTime,omitempty" xml:"historyStartTime,omitempty"`
	// The content of meeting notes. This parameter is optional and is used for auxiliary analysis.
	//
	// example:
	//
	// Extract key decisions and to-do items
	Notes *string `json:"notes,omitempty" xml:"notes,omitempty"`
	// The name of the digital employee, which is the name of the operating object. This parameter is optional.
	//
	// example:
	//
	// R&D Assistant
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
	// The source tags.
	//
	// example:
	//
	// ["R&D"]
	SourceTags *string `json:"sourceTags,omitempty" xml:"sourceTags,omitempty"`
	// The ID of the effective tenant.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The update frequency.
	UpdateFrequency *CreatePersonalFeishuChatRequestUpdateFrequency `json:"updateFrequency,omitempty" xml:"updateFrequency,omitempty" type:"Struct"`
}

func (s CreatePersonalFeishuChatRequest) String() string {
	return dara.Prettify(s)
}

func (s CreatePersonalFeishuChatRequest) GoString() string {
	return s.String()
}

func (s *CreatePersonalFeishuChatRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreatePersonalFeishuChatRequest) GetChatId() *string {
	return s.ChatId
}

func (s *CreatePersonalFeishuChatRequest) GetDescription() *string {
	return s.Description
}

func (s *CreatePersonalFeishuChatRequest) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *CreatePersonalFeishuChatRequest) GetHistoryStartTime() *string {
	return s.HistoryStartTime
}

func (s *CreatePersonalFeishuChatRequest) GetNotes() *string {
	return s.Notes
}

func (s *CreatePersonalFeishuChatRequest) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *CreatePersonalFeishuChatRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreatePersonalFeishuChatRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreatePersonalFeishuChatRequest) GetSourceTags() *string {
	return s.SourceTags
}

func (s *CreatePersonalFeishuChatRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreatePersonalFeishuChatRequest) GetUpdateFrequency() *CreatePersonalFeishuChatRequestUpdateFrequency {
	return s.UpdateFrequency
}

func (s *CreatePersonalFeishuChatRequest) SetAppToken(v string) *CreatePersonalFeishuChatRequest {
	s.AppToken = &v
	return s
}

func (s *CreatePersonalFeishuChatRequest) SetChatId(v string) *CreatePersonalFeishuChatRequest {
	s.ChatId = &v
	return s
}

func (s *CreatePersonalFeishuChatRequest) SetDescription(v string) *CreatePersonalFeishuChatRequest {
	s.Description = &v
	return s
}

func (s *CreatePersonalFeishuChatRequest) SetDirectoryId(v string) *CreatePersonalFeishuChatRequest {
	s.DirectoryId = &v
	return s
}

func (s *CreatePersonalFeishuChatRequest) SetHistoryStartTime(v string) *CreatePersonalFeishuChatRequest {
	s.HistoryStartTime = &v
	return s
}

func (s *CreatePersonalFeishuChatRequest) SetNotes(v string) *CreatePersonalFeishuChatRequest {
	s.Notes = &v
	return s
}

func (s *CreatePersonalFeishuChatRequest) SetOperatingObjectName(v string) *CreatePersonalFeishuChatRequest {
	s.OperatingObjectName = &v
	return s
}

func (s *CreatePersonalFeishuChatRequest) SetOpsUserCode(v string) *CreatePersonalFeishuChatRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreatePersonalFeishuChatRequest) SetOpsUserId(v string) *CreatePersonalFeishuChatRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreatePersonalFeishuChatRequest) SetSourceTags(v string) *CreatePersonalFeishuChatRequest {
	s.SourceTags = &v
	return s
}

func (s *CreatePersonalFeishuChatRequest) SetTenantId(v string) *CreatePersonalFeishuChatRequest {
	s.TenantId = &v
	return s
}

func (s *CreatePersonalFeishuChatRequest) SetUpdateFrequency(v *CreatePersonalFeishuChatRequestUpdateFrequency) *CreatePersonalFeishuChatRequest {
	s.UpdateFrequency = v
	return s
}

func (s *CreatePersonalFeishuChatRequest) Validate() error {
	if s.UpdateFrequency != nil {
		if err := s.UpdateFrequency.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreatePersonalFeishuChatRequestUpdateFrequency struct {
	// The cron expression for the timed scheduling node.
	//
	// example:
	//
	// 0 	- 	- 	- *
	Cron *string `json:"cron,omitempty" xml:"cron,omitempty"`
	// Specifies whether to enable the feature.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The synchronization preset. Valid values: hourly and daily_2am.
	//
	// example:
	//
	// hourly
	Preset *string `json:"preset,omitempty" xml:"preset,omitempty"`
}

func (s CreatePersonalFeishuChatRequestUpdateFrequency) String() string {
	return dara.Prettify(s)
}

func (s CreatePersonalFeishuChatRequestUpdateFrequency) GoString() string {
	return s.String()
}

func (s *CreatePersonalFeishuChatRequestUpdateFrequency) GetCron() *string {
	return s.Cron
}

func (s *CreatePersonalFeishuChatRequestUpdateFrequency) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreatePersonalFeishuChatRequestUpdateFrequency) GetPreset() *string {
	return s.Preset
}

func (s *CreatePersonalFeishuChatRequestUpdateFrequency) SetCron(v string) *CreatePersonalFeishuChatRequestUpdateFrequency {
	s.Cron = &v
	return s
}

func (s *CreatePersonalFeishuChatRequestUpdateFrequency) SetEnabled(v bool) *CreatePersonalFeishuChatRequestUpdateFrequency {
	s.Enabled = &v
	return s
}

func (s *CreatePersonalFeishuChatRequestUpdateFrequency) SetPreset(v string) *CreatePersonalFeishuChatRequestUpdateFrequency {
	s.Preset = &v
	return s
}

func (s *CreatePersonalFeishuChatRequestUpdateFrequency) Validate() error {
	return dara.Validate(s)
}
