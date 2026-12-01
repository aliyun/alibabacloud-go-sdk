// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateKBSyncLinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAiTableMcpEndpoint(v string) *CreateKBSyncLinkRequest
	GetAiTableMcpEndpoint() *string
	SetChatMemberStaleTtlSeconds(v int32) *CreateKBSyncLinkRequest
	GetChatMemberStaleTtlSeconds() *int32
	SetClientId(v string) *CreateKBSyncLinkRequest
	GetClientId() *string
	SetClientSecret(v string) *CreateKBSyncLinkRequest
	GetClientSecret() *string
	SetDescription(v string) *CreateKBSyncLinkRequest
	GetDescription() *string
	SetFeishuChatMemberStaleTtlSeconds(v int32) *CreateKBSyncLinkRequest
	GetFeishuChatMemberStaleTtlSeconds() *int32
	SetKnowledgeBaseId(v string) *CreateKBSyncLinkRequest
	GetKnowledgeBaseId() *string
	SetLinkName(v string) *CreateKBSyncLinkRequest
	GetLinkName() *string
	SetMcpEndpoint(v string) *CreateKBSyncLinkRequest
	GetMcpEndpoint() *string
	SetRegionId(v string) *CreateKBSyncLinkRequest
	GetRegionId() *string
	SetSelectionMode(v string) *CreateKBSyncLinkRequest
	GetSelectionMode() *string
	SetSelectionRules(v string) *CreateKBSyncLinkRequest
	GetSelectionRules() *string
	SetSheetMcpEndpoint(v string) *CreateKBSyncLinkRequest
	GetSheetMcpEndpoint() *string
	SetSourceConfig(v string) *CreateKBSyncLinkRequest
	GetSourceConfig() *string
	SetSourceDeleteSyncEnabled(v bool) *CreateKBSyncLinkRequest
	GetSourceDeleteSyncEnabled() *bool
	SetSourceDir(v string) *CreateKBSyncLinkRequest
	GetSourceDir() *string
	SetSourceType(v string) *CreateKBSyncLinkRequest
	GetSourceType() *string
	SetSyncIntervalMinutes(v int32) *CreateKBSyncLinkRequest
	GetSyncIntervalMinutes() *int32
	SetTenantId(v string) *CreateKBSyncLinkRequest
	GetTenantId() *string
	SetUserAccessToken(v string) *CreateKBSyncLinkRequest
	GetUserAccessToken() *string
	SetUserId(v string) *CreateKBSyncLinkRequest
	GetUserId() *string
	SetUserRefreshToken(v string) *CreateKBSyncLinkRequest
	GetUserRefreshToken() *string
}

type CreateKBSyncLinkRequest struct {
	// The endpoint of the DingTalk AI Tables MCP server.
	//
	// example:
	//
	// https://mcp-gw.dingtalk.com/server/example
	AiTableMcpEndpoint *string `json:"AiTableMcpEndpoint,omitempty" xml:"AiTableMcpEndpoint,omitempty"`
	// The validity period of the successful chat member snapshot for fallback reuse, in seconds. Applicable to DINGTALK and FEISHU synchronization links. If this field is explicitly configured, it takes precedence. If not configured, FEISHU falls back to FeishuChatMemberStaleTtlSeconds. A value of -1 indicates that the snapshot never expires. A value of 0 disables snapshot fallback reuse. A positive integer indicates the maximum age of a successful snapshot in the same workspace, enterprise, and chat group allowed for reuse. If omitted, FEISHU falls back to the legacy dedicated field. If neither is configured, the default value is -1.
	//
	// example:
	//
	// -1
	ChatMemberStaleTtlSeconds *int32 `json:"ChatMemberStaleTtlSeconds,omitempty" xml:"ChatMemberStaleTtlSeconds,omitempty"`
	// The client identifier.
	//
	// example:
	//
	// cli_xxxxxxbe8
	ClientId *string `json:"ClientId,omitempty" xml:"ClientId,omitempty"`
	// The client secret.
	//
	// example:
	//
	// example-client-secret
	ClientSecret *string `json:"ClientSecret,omitempty" xml:"ClientSecret,omitempty"`
	// The description of the synchronization link.
	//
	// example:
	//
	// testDesc
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The validity period of the successful Feishu chat member snapshot for fallback reuse, in seconds. Can be explicitly set only for FEISHU synchronization links. A value of -1 indicates that the snapshot never expires. A value of 0 disables snapshot fallback reuse. A positive integer indicates the maximum age of a snapshot allowed for reuse. Default value: -1. If omitted, -1 takes effect.
	//
	// example:
	//
	// -1
	FeishuChatMemberStaleTtlSeconds *int32 `json:"FeishuChatMemberStaleTtlSeconds,omitempty" xml:"FeishuChatMemberStaleTtlSeconds,omitempty"`
	// The unique identifier of the knowledge base.
	//
	// This parameter is required.
	//
	// example:
	//
	// pkb-xxxxx
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
	// The name of the synchronization link.
	//
	// This parameter is required.
	//
	// example:
	//
	// testName
	LinkName *string `json:"LinkName,omitempty" xml:"LinkName,omitempty"`
	// The endpoint of the DingTalk Docs MCP server.
	//
	// example:
	//
	// https://mcp-gw.dingtalk.com/server/1a2b3cxxxxxx789?key=d5e6fxxxxxx876
	McpEndpoint *string `json:"McpEndpoint,omitempty" xml:"McpEndpoint,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// Applicable only to the DINGTALK source. Must be set together with SelectionRules. Valid values: ALL (synchronizes files in the source directory that are not excluded by excludes; includes must be an empty array) and SELECTED (synchronizes only files that match includes and are not excluded by excludes; if includes is empty, no files are selected). New configurations take effect starting from the next synchronization.
	//
	// example:
	//
	// SELECTED
	SelectionMode *string `json:"SelectionMode,omitempty" xml:"SelectionMode,omitempty"`
	// The file path filtering rules in JSON format. Contains only two required string arrays: includes and excludes. Paths are relative to SourceDir. Exclusion rules take precedence. GLOB is supported: 	- and ? do not cross directories, and *	- matches zero or more directory levels when it occupies a path segment alone. The two arrays can contain a combined maximum of 256 entries. Each entry must be 1 to 512 characters in length. The maximum size of the JSON text is 65,536 UTF-8 bytes. After a file is removed from the synchronization scope, the corresponding document imported by this synchronization link is cleaned up. This does not affect the source file or documents in other synchronization links.
	SelectionRules *string `json:"SelectionRules,omitempty" xml:"SelectionRules,omitempty"`
	// The endpoint of the DingTalk Sheets MCP server.
	//
	// example:
	//
	// https://mcp-gw.dingtalk.com/server/1a2b3cxxxxxx567?key=d5e6fxxxxxx543
	SheetMcpEndpoint *string `json:"SheetMcpEndpoint,omitempty" xml:"SheetMcpEndpoint,omitempty"`
	// Required only for DINGTALK_MINUTES. The value is a JSON string. The scope field is required. Valid values for scope: SPECIFIC (selects DingTalk Minutes by taskUuids, which must be a non-empty string array), TAG (selects DingTalk Minutes by tagIds, which must be a non-empty string array; results from multiple tags are unioned and deduplicated), and ACCESSIBLE (synchronizes DingTalk Minutes created by and shared with the MCP-authorized identity; historyStartTime is required as the lower bound for the creation time filter, using ISO 8601 format with a time zone, such as 2026-01-01T00:00:00+08:00 or 2026-01-01T00:00:00Z). The selection fields for the three scope values cannot be mixed. The contentMode field is optional. Valid values: SUMMARY (default, summary only), TRANSCRIPT (transcript only), and SUMMARY_AND_TRANSCRIPT (summary and transcript merged into a single Markdown file). Each DingTalk Minute corresponds to one file within each link. Subsequent synchronizations re-read content to detect changes. Narrowing the scope or removing tags does not automatically delete synchronized copies. SPECIFIC example: {"scope":"SPECIFIC","taskUuids":["313233343536373839305f393837363534333231305f31"],"contentMode":"SUMMARY_AND_TRANSCRIPT"}. TAG example: {"scope":"TAG","tagIds":["80f11c70-1d15-4f2f-86d4-b294af913262"],"contentMode":"SUMMARY"}. ACCESSIBLE example: {"scope":"ACCESSIBLE","historyStartTime":"2026-01-01T00:00:00+08:00","contentMode":"TRANSCRIPT"}.
	//
	// example:
	//
	// {"scope":"SPECIFIC","taskUuids":["313233343536373839305f393837363534333231305f31"],"contentMode":"SUMMARY_AND_TRANSCRIPT"}
	SourceConfig *string `json:"SourceConfig,omitempty" xml:"SourceConfig,omitempty"`
	// Specifies whether to clean up copies in the current link following confirmed deletions at the source. Default value: false. DINGTALK_MINUTES does not support this feature. Do not pass this parameter or set it to false. Removing a DingTalk Minute from a tag or scope does not automatically delete the synchronized copy. For other sources, this parameter takes effect based on their respective capabilities. Subsequent synchronizations after configuration propagation use the new value.
	//
	// example:
	//
	// false
	SourceDeleteSyncEnabled *bool `json:"SourceDeleteSyncEnabled,omitempty" xml:"SourceDeleteSyncEnabled,omitempty"`
	// The address of the source directory for synchronization.
	//
	// example:
	//
	// https://example.feishu.cn/wiki/space/xxxxxx
	SourceDir *string `json:"SourceDir,omitempty" xml:"SourceDir,omitempty"`
	// The type of the data source. Valid values: OSS, DINGTALK, FEISHU, and SHAREPOINT.
	//
	// This parameter is required.
	//
	// example:
	//
	// FEISHU
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The synchronization interval, in minutes.
	//
	// example:
	//
	// 30
	SyncIntervalMinutes *int32 `json:"SyncIntervalMinutes,omitempty" xml:"SyncIntervalMinutes,omitempty"`
	// The source tenant ID. Required when SourceType is SHAREPOINT (Entra tenant ID), FEISHU (tenant_key), or DINGTALK (corpId). Not required when SourceType is OSS.
	//
	// example:
	//
	// 63eexxxx-xxxx-xxxx-xxxx-xxxxxx090f82
	TenantId *string `json:"TenantId,omitempty" xml:"TenantId,omitempty"`
	// The Feishu user access token. Used only when the application identity cannot expand chat members because the bot is not in the chat group.
	//
	// example:
	//
	// example-user-access-token
	UserAccessToken *string `json:"UserAccessToken,omitempty" xml:"UserAccessToken,omitempty"`
	// The ID of the DingTalk operation user.
	//
	// example:
	//
	// 123***56
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
	// The Feishu user refresh token. Must be provided together with UserAccessToken to automatically rotate the fallback identity for chat member expansion.
	//
	// example:
	//
	// example-user-refresh-token
	UserRefreshToken *string `json:"UserRefreshToken,omitempty" xml:"UserRefreshToken,omitempty"`
}

func (s CreateKBSyncLinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateKBSyncLinkRequest) GoString() string {
	return s.String()
}

func (s *CreateKBSyncLinkRequest) GetAiTableMcpEndpoint() *string {
	return s.AiTableMcpEndpoint
}

func (s *CreateKBSyncLinkRequest) GetChatMemberStaleTtlSeconds() *int32 {
	return s.ChatMemberStaleTtlSeconds
}

func (s *CreateKBSyncLinkRequest) GetClientId() *string {
	return s.ClientId
}

func (s *CreateKBSyncLinkRequest) GetClientSecret() *string {
	return s.ClientSecret
}

func (s *CreateKBSyncLinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateKBSyncLinkRequest) GetFeishuChatMemberStaleTtlSeconds() *int32 {
	return s.FeishuChatMemberStaleTtlSeconds
}

func (s *CreateKBSyncLinkRequest) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *CreateKBSyncLinkRequest) GetLinkName() *string {
	return s.LinkName
}

func (s *CreateKBSyncLinkRequest) GetMcpEndpoint() *string {
	return s.McpEndpoint
}

func (s *CreateKBSyncLinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateKBSyncLinkRequest) GetSelectionMode() *string {
	return s.SelectionMode
}

func (s *CreateKBSyncLinkRequest) GetSelectionRules() *string {
	return s.SelectionRules
}

func (s *CreateKBSyncLinkRequest) GetSheetMcpEndpoint() *string {
	return s.SheetMcpEndpoint
}

func (s *CreateKBSyncLinkRequest) GetSourceConfig() *string {
	return s.SourceConfig
}

func (s *CreateKBSyncLinkRequest) GetSourceDeleteSyncEnabled() *bool {
	return s.SourceDeleteSyncEnabled
}

func (s *CreateKBSyncLinkRequest) GetSourceDir() *string {
	return s.SourceDir
}

func (s *CreateKBSyncLinkRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *CreateKBSyncLinkRequest) GetSyncIntervalMinutes() *int32 {
	return s.SyncIntervalMinutes
}

func (s *CreateKBSyncLinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateKBSyncLinkRequest) GetUserAccessToken() *string {
	return s.UserAccessToken
}

func (s *CreateKBSyncLinkRequest) GetUserId() *string {
	return s.UserId
}

func (s *CreateKBSyncLinkRequest) GetUserRefreshToken() *string {
	return s.UserRefreshToken
}

func (s *CreateKBSyncLinkRequest) SetAiTableMcpEndpoint(v string) *CreateKBSyncLinkRequest {
	s.AiTableMcpEndpoint = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetChatMemberStaleTtlSeconds(v int32) *CreateKBSyncLinkRequest {
	s.ChatMemberStaleTtlSeconds = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetClientId(v string) *CreateKBSyncLinkRequest {
	s.ClientId = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetClientSecret(v string) *CreateKBSyncLinkRequest {
	s.ClientSecret = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetDescription(v string) *CreateKBSyncLinkRequest {
	s.Description = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetFeishuChatMemberStaleTtlSeconds(v int32) *CreateKBSyncLinkRequest {
	s.FeishuChatMemberStaleTtlSeconds = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetKnowledgeBaseId(v string) *CreateKBSyncLinkRequest {
	s.KnowledgeBaseId = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetLinkName(v string) *CreateKBSyncLinkRequest {
	s.LinkName = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetMcpEndpoint(v string) *CreateKBSyncLinkRequest {
	s.McpEndpoint = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetRegionId(v string) *CreateKBSyncLinkRequest {
	s.RegionId = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetSelectionMode(v string) *CreateKBSyncLinkRequest {
	s.SelectionMode = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetSelectionRules(v string) *CreateKBSyncLinkRequest {
	s.SelectionRules = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetSheetMcpEndpoint(v string) *CreateKBSyncLinkRequest {
	s.SheetMcpEndpoint = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetSourceConfig(v string) *CreateKBSyncLinkRequest {
	s.SourceConfig = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetSourceDeleteSyncEnabled(v bool) *CreateKBSyncLinkRequest {
	s.SourceDeleteSyncEnabled = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetSourceDir(v string) *CreateKBSyncLinkRequest {
	s.SourceDir = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetSourceType(v string) *CreateKBSyncLinkRequest {
	s.SourceType = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetSyncIntervalMinutes(v int32) *CreateKBSyncLinkRequest {
	s.SyncIntervalMinutes = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetTenantId(v string) *CreateKBSyncLinkRequest {
	s.TenantId = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetUserAccessToken(v string) *CreateKBSyncLinkRequest {
	s.UserAccessToken = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetUserId(v string) *CreateKBSyncLinkRequest {
	s.UserId = &v
	return s
}

func (s *CreateKBSyncLinkRequest) SetUserRefreshToken(v string) *CreateKBSyncLinkRequest {
	s.UserRefreshToken = &v
	return s
}

func (s *CreateKBSyncLinkRequest) Validate() error {
	return dara.Validate(s)
}
