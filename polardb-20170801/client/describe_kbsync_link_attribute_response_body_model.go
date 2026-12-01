// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeKBSyncLinkAttributeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetClientId(v string) *DescribeKBSyncLinkAttributeResponseBody
	GetClientId() *string
	SetConfig(v *DescribeKBSyncLinkAttributeResponseBodyConfig) *DescribeKBSyncLinkAttributeResponseBody
	GetConfig() *DescribeKBSyncLinkAttributeResponseBodyConfig
	SetCreationTime(v string) *DescribeKBSyncLinkAttributeResponseBody
	GetCreationTime() *string
	SetDescription(v string) *DescribeKBSyncLinkAttributeResponseBody
	GetDescription() *string
	SetImPlatform(v string) *DescribeKBSyncLinkAttributeResponseBody
	GetImPlatform() *string
	SetLinkId(v string) *DescribeKBSyncLinkAttributeResponseBody
	GetLinkId() *string
	SetLinkName(v string) *DescribeKBSyncLinkAttributeResponseBody
	GetLinkName() *string
	SetRequestId(v string) *DescribeKBSyncLinkAttributeResponseBody
	GetRequestId() *string
	SetSelectionMode(v string) *DescribeKBSyncLinkAttributeResponseBody
	GetSelectionMode() *string
	SetSelectionRules(v string) *DescribeKBSyncLinkAttributeResponseBody
	GetSelectionRules() *string
	SetSourceConfig(v string) *DescribeKBSyncLinkAttributeResponseBody
	GetSourceConfig() *string
	SetSourceDeleteSyncEnabled(v bool) *DescribeKBSyncLinkAttributeResponseBody
	GetSourceDeleteSyncEnabled() *bool
	SetSourceDir(v string) *DescribeKBSyncLinkAttributeResponseBody
	GetSourceDir() *string
	SetSourceType(v string) *DescribeKBSyncLinkAttributeResponseBody
	GetSourceType() *string
	SetSyncIntervalMinutes(v int32) *DescribeKBSyncLinkAttributeResponseBody
	GetSyncIntervalMinutes() *int32
	SetSyncStatus(v string) *DescribeKBSyncLinkAttributeResponseBody
	GetSyncStatus() *string
}

type DescribeKBSyncLinkAttributeResponseBody struct {
	// The client ID of the source application.
	//
	// example:
	//
	// cli_a123456
	ClientId *string `json:"ClientId,omitempty" xml:"ClientId,omitempty"`
	// The synchronization configuration whitelist returned by source type. DINGTALK can return UserId, and FEISHU can return FeishuChatMemberStaleTtlSeconds.
	Config *DescribeKBSyncLinkAttributeResponseBodyConfig `json:"Config,omitempty" xml:"Config,omitempty" type:"Struct"`
	// The creation time of the synchronization link. The time is displayed in the YYYY-MM-DDTHH:mm:ssZ format (UTC time).
	//
	// example:
	//
	// 2026-09-22T12:00:00Z
	CreationTime *string `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	// The description of the synchronization link.
	//
	// example:
	//
	// Synchronize Lark knowledge base documents
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The source channel of the synchronization link. Valid values: OSS, DINGTALK, FEISHU, and SHAREPOINT.
	//
	// example:
	//
	// FEISHU
	ImPlatform *string `json:"ImPlatform,omitempty" xml:"ImPlatform,omitempty"`
	// The unique identifier of the synchronization link.
	//
	// example:
	//
	// pkbl-123456
	LinkId *string `json:"LinkId,omitempty" xml:"LinkId,omitempty"`
	// The name of the synchronization link.
	//
	// example:
	//
	// feishu-doc-sync
	LinkName *string `json:"LinkName,omitempty" xml:"LinkName,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 12345678-1234-1234-1234-1234567890ab
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Returns the current configuration, which does not indicate that synchronization is complete. This field may not be returned if it is not set.
	//
	// example:
	//
	// SELECTED
	SelectionMode *string `json:"SelectionMode,omitempty" xml:"SelectionMode,omitempty"`
	// Returns the current configuration, which does not indicate that synchronization is complete. This field may not be returned if it is not set.
	SelectionRules *string `json:"SelectionRules,omitempty" xml:"SelectionRules,omitempty"`
	// Returns a non-sensitive scope JSON only for the AI minutes source, excluding MCP addresses, keys, or other authentication information. The scope can be SPECIFIC, TAG, or ACCESSIBLE, which corresponds to taskUuids, tagIds, or historyStartTime with a time zone. The contentMode can be SUMMARY (default), TRANSCRIPT, or SUMMARY_AND_TRANSCRIPT. The SUMMARY_AND_TRANSCRIPT mode merges the summary and transcript into a single Markdown file.
	//
	// example:
	//
	// {"scope":"TAG","tagIds":["80f11c70-1d15-4f2f-86d4-b294af913262"],"contentMode":"SUMMARY"}
	SourceConfig *string `json:"SourceConfig,omitempty" xml:"SourceConfig,omitempty"`
	// The switch for source deletion synchronization.
	//
	// example:
	//
	// false
	SourceDeleteSyncEnabled *bool `json:"SourceDeleteSyncEnabled,omitempty" xml:"SourceDeleteSyncEnabled,omitempty"`
	// The source directory.
	//
	// example:
	//
	// /documents
	SourceDir *string `json:"SourceDir,omitempty" xml:"SourceDir,omitempty"`
	// The type of the data source. Valid values: OSS, DINGTALK, FEISHU, SHAREPOINT, and DINGTALK_MINUTES. DINGTALK_MINUTES indicates an independent source for DingTalk AI minutes.
	//
	// example:
	//
	// DINGTALK_MINUTES
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The automatic synchronization interval, in minutes.
	//
	// example:
	//
	// 60
	SyncIntervalMinutes *int32 `json:"SyncIntervalMinutes,omitempty" xml:"SyncIntervalMinutes,omitempty"`
	// The status of the synchronization link.
	//
	// example:
	//
	// RUNNING
	SyncStatus *string `json:"SyncStatus,omitempty" xml:"SyncStatus,omitempty"`
}

func (s DescribeKBSyncLinkAttributeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeKBSyncLinkAttributeResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeKBSyncLinkAttributeResponseBody) GetClientId() *string {
	return s.ClientId
}

func (s *DescribeKBSyncLinkAttributeResponseBody) GetConfig() *DescribeKBSyncLinkAttributeResponseBodyConfig {
	return s.Config
}

func (s *DescribeKBSyncLinkAttributeResponseBody) GetCreationTime() *string {
	return s.CreationTime
}

func (s *DescribeKBSyncLinkAttributeResponseBody) GetDescription() *string {
	return s.Description
}

func (s *DescribeKBSyncLinkAttributeResponseBody) GetImPlatform() *string {
	return s.ImPlatform
}

func (s *DescribeKBSyncLinkAttributeResponseBody) GetLinkId() *string {
	return s.LinkId
}

func (s *DescribeKBSyncLinkAttributeResponseBody) GetLinkName() *string {
	return s.LinkName
}

func (s *DescribeKBSyncLinkAttributeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeKBSyncLinkAttributeResponseBody) GetSelectionMode() *string {
	return s.SelectionMode
}

func (s *DescribeKBSyncLinkAttributeResponseBody) GetSelectionRules() *string {
	return s.SelectionRules
}

func (s *DescribeKBSyncLinkAttributeResponseBody) GetSourceConfig() *string {
	return s.SourceConfig
}

func (s *DescribeKBSyncLinkAttributeResponseBody) GetSourceDeleteSyncEnabled() *bool {
	return s.SourceDeleteSyncEnabled
}

func (s *DescribeKBSyncLinkAttributeResponseBody) GetSourceDir() *string {
	return s.SourceDir
}

func (s *DescribeKBSyncLinkAttributeResponseBody) GetSourceType() *string {
	return s.SourceType
}

func (s *DescribeKBSyncLinkAttributeResponseBody) GetSyncIntervalMinutes() *int32 {
	return s.SyncIntervalMinutes
}

func (s *DescribeKBSyncLinkAttributeResponseBody) GetSyncStatus() *string {
	return s.SyncStatus
}

func (s *DescribeKBSyncLinkAttributeResponseBody) SetClientId(v string) *DescribeKBSyncLinkAttributeResponseBody {
	s.ClientId = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBody) SetConfig(v *DescribeKBSyncLinkAttributeResponseBodyConfig) *DescribeKBSyncLinkAttributeResponseBody {
	s.Config = v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBody) SetCreationTime(v string) *DescribeKBSyncLinkAttributeResponseBody {
	s.CreationTime = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBody) SetDescription(v string) *DescribeKBSyncLinkAttributeResponseBody {
	s.Description = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBody) SetImPlatform(v string) *DescribeKBSyncLinkAttributeResponseBody {
	s.ImPlatform = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBody) SetLinkId(v string) *DescribeKBSyncLinkAttributeResponseBody {
	s.LinkId = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBody) SetLinkName(v string) *DescribeKBSyncLinkAttributeResponseBody {
	s.LinkName = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBody) SetRequestId(v string) *DescribeKBSyncLinkAttributeResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBody) SetSelectionMode(v string) *DescribeKBSyncLinkAttributeResponseBody {
	s.SelectionMode = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBody) SetSelectionRules(v string) *DescribeKBSyncLinkAttributeResponseBody {
	s.SelectionRules = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBody) SetSourceConfig(v string) *DescribeKBSyncLinkAttributeResponseBody {
	s.SourceConfig = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBody) SetSourceDeleteSyncEnabled(v bool) *DescribeKBSyncLinkAttributeResponseBody {
	s.SourceDeleteSyncEnabled = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBody) SetSourceDir(v string) *DescribeKBSyncLinkAttributeResponseBody {
	s.SourceDir = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBody) SetSourceType(v string) *DescribeKBSyncLinkAttributeResponseBody {
	s.SourceType = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBody) SetSyncIntervalMinutes(v int32) *DescribeKBSyncLinkAttributeResponseBody {
	s.SyncIntervalMinutes = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBody) SetSyncStatus(v string) *DescribeKBSyncLinkAttributeResponseBody {
	s.SyncStatus = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBody) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeKBSyncLinkAttributeResponseBodyConfig struct {
	// The validity period of the successful group member snapshot used for fallback reuse, in seconds. This field can be returned for DINGTALK and FEISHU synchronization links. Explicit general configurations take precedence. If not configured, Lark uses the legacy dedicated field. A value of -1 indicates that the snapshot never expires. A value of 0 indicates that snapshot fallback reuse is disabled. A positive integer indicates the maximum age of the snapshot allowed for reuse. If not configured for DingTalk, -1 is returned. If the general field is not explicitly configured for Lark, this field may not be returned, and the legacy dedicated field returns the valid value.
	//
	// example:
	//
	// -1
	ChatMemberStaleTtlSeconds *int32 `json:"ChatMemberStaleTtlSeconds,omitempty" xml:"ChatMemberStaleTtlSeconds,omitempty"`
	// The validity period of the successful Lark group member snapshot used for fallback reuse, in seconds. This field is returned only for FEISHU synchronization links. A value of -1 indicates that the snapshot never expires. A value of 0 indicates that snapshot fallback reuse is disabled. A positive integer indicates the maximum age of the snapshot allowed for reuse. The valid value configured for the link is returned. If it is not configured, the default value -1 is returned.
	//
	// example:
	//
	// -1
	FeishuChatMemberStaleTtlSeconds *int32 `json:"FeishuChatMemberStaleTtlSeconds,omitempty" xml:"FeishuChatMemberStaleTtlSeconds,omitempty"`
	// The ID of the DingTalk operation user. This field is returned only for DINGTALK synchronization links.
	//
	// example:
	//
	// manager123
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
}

func (s DescribeKBSyncLinkAttributeResponseBodyConfig) String() string {
	return dara.Prettify(s)
}

func (s DescribeKBSyncLinkAttributeResponseBodyConfig) GoString() string {
	return s.String()
}

func (s *DescribeKBSyncLinkAttributeResponseBodyConfig) GetChatMemberStaleTtlSeconds() *int32 {
	return s.ChatMemberStaleTtlSeconds
}

func (s *DescribeKBSyncLinkAttributeResponseBodyConfig) GetFeishuChatMemberStaleTtlSeconds() *int32 {
	return s.FeishuChatMemberStaleTtlSeconds
}

func (s *DescribeKBSyncLinkAttributeResponseBodyConfig) GetUserId() *string {
	return s.UserId
}

func (s *DescribeKBSyncLinkAttributeResponseBodyConfig) SetChatMemberStaleTtlSeconds(v int32) *DescribeKBSyncLinkAttributeResponseBodyConfig {
	s.ChatMemberStaleTtlSeconds = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBodyConfig) SetFeishuChatMemberStaleTtlSeconds(v int32) *DescribeKBSyncLinkAttributeResponseBodyConfig {
	s.FeishuChatMemberStaleTtlSeconds = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBodyConfig) SetUserId(v string) *DescribeKBSyncLinkAttributeResponseBodyConfig {
	s.UserId = &v
	return s
}

func (s *DescribeKBSyncLinkAttributeResponseBodyConfig) Validate() error {
	return dara.Validate(s)
}
