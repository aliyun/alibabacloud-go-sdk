// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateKBSyncLinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAiTableMcpEndpoint(v string) *UpdateKBSyncLinkRequest
	GetAiTableMcpEndpoint() *string
	SetChatMemberStaleTtlSeconds(v int32) *UpdateKBSyncLinkRequest
	GetChatMemberStaleTtlSeconds() *int32
	SetClientId(v string) *UpdateKBSyncLinkRequest
	GetClientId() *string
	SetClientSecret(v string) *UpdateKBSyncLinkRequest
	GetClientSecret() *string
	SetFeishuChatMemberStaleTtlSeconds(v int32) *UpdateKBSyncLinkRequest
	GetFeishuChatMemberStaleTtlSeconds() *int32
	SetKnowledgeBaseId(v string) *UpdateKBSyncLinkRequest
	GetKnowledgeBaseId() *string
	SetLinkId(v string) *UpdateKBSyncLinkRequest
	GetLinkId() *string
	SetMcpEndpoint(v string) *UpdateKBSyncLinkRequest
	GetMcpEndpoint() *string
	SetRegionId(v string) *UpdateKBSyncLinkRequest
	GetRegionId() *string
	SetSelectionMode(v string) *UpdateKBSyncLinkRequest
	GetSelectionMode() *string
	SetSelectionRules(v string) *UpdateKBSyncLinkRequest
	GetSelectionRules() *string
	SetSheetMcpEndpoint(v string) *UpdateKBSyncLinkRequest
	GetSheetMcpEndpoint() *string
	SetSourceConfig(v string) *UpdateKBSyncLinkRequest
	GetSourceConfig() *string
	SetSourceDeleteSyncEnabled(v bool) *UpdateKBSyncLinkRequest
	GetSourceDeleteSyncEnabled() *bool
	SetSyncEnabled(v bool) *UpdateKBSyncLinkRequest
	GetSyncEnabled() *bool
	SetSyncIntervalMinutes(v int32) *UpdateKBSyncLinkRequest
	GetSyncIntervalMinutes() *int32
	SetUserAccessToken(v string) *UpdateKBSyncLinkRequest
	GetUserAccessToken() *string
	SetUserId(v string) *UpdateKBSyncLinkRequest
	GetUserId() *string
	SetUserRefreshToken(v string) *UpdateKBSyncLinkRequest
	GetUserRefreshToken() *string
}

type UpdateKBSyncLinkRequest struct {
	// The MCP server endpoint for DingTalk AI Tables. An empty string indicates deletion.
	//
	// example:
	//
	// https://mcp-gw.dingtalk.com/server/example
	AiTableMcpEndpoint *string `json:"AiTableMcpEndpoint,omitempty" xml:"AiTableMcpEndpoint,omitempty"`
	// The validity period of the successful group member snapshot for fallback reuse, in seconds. This parameter is applicable to DINGTALK and FEISHU synchronization links. If this field is explicitly configured, it takes precedence. If it is not configured, Feishu uses FeishuChatMemberStaleTtlSeconds. A value of -1 indicates that the snapshot never expires. A value of 0 indicates that snapshot fallback reuse is disabled. A positive integer indicates the maximum age of successful snapshots in the same workspace, enterprise, and group allowed for reuse. If this parameter is omitted, the original value is retained. Explicitly specifying -1 restores the default behavior.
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
	// The client secret information.
	//
	// example:
	//
	// example-client-secret
	ClientSecret *string `json:"ClientSecret,omitempty" xml:"ClientSecret,omitempty"`
	// The validity period of the successful Feishu group member snapshot for fallback reuse, in seconds. This parameter can only be explicitly set for FEISHU synchronization links. A value of -1 indicates that the snapshot never expires. A value of 0 indicates that snapshot fallback reuse is disabled. A positive integer indicates the maximum age of the snapshot allowed for reuse. If this parameter is omitted, the original value is retained. Explicitly specifying -1 restores the default behavior.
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
	// The ID of the synchronization link.
	//
	// This parameter is required.
	//
	// example:
	//
	// pkbl-xxxxx
	LinkId *string `json:"LinkId,omitempty" xml:"LinkId,omitempty"`
	// The MCP server endpoint for DingTalk Docs.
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
	// Applicable only to DingTalk sources (DINGTALK). Must be set together with SelectionRules. Valid values: ALL (synchronizes files in the source directory that are not excluded by excludes; includes must be an empty array), and SELECTED (synchronizes only files that match includes and are not excluded by excludes; if includes is empty, no files are selected). If this parameter is omitted, the original configuration is retained. If both parameters are provided, the original rules are replaced. This parameter cannot be modified together with SyncEnabled. The new configuration takes effect from the next synchronization task.
	//
	// example:
	//
	// SELECTED
	SelectionMode *string `json:"SelectionMode,omitempty" xml:"SelectionMode,omitempty"`
	// The file path filtering rules in JSON format. It only contains two required string arrays: includes and excludes. Paths are relative to SourceDir, and exclusion rules take precedence. GLOB is supported: 	- and ? do not cross directories, and *	- matches zero or more directory levels when it occupies a path segment alone. The two arrays can contain a maximum of 256 entries in total. Each entry must be 1 to 512 characters in length. The maximum size of the JSON text is 65,536 UTF-8 bytes. After a file is removed from the synchronization scope, the corresponding document imported by this synchronization link is cleaned up, which does not affect the source file or documents in other synchronization links.
	SelectionRules *string `json:"SelectionRules,omitempty" xml:"SelectionRules,omitempty"`
	// The MCP server endpoint for DingTalk Sheets.
	//
	// example:
	//
	// https://mcp-gw.dingtalk.com/server/1a2b3cxxxxxx567?key=d5e6fxxxxxx543
	SheetMcpEndpoint *string `json:"SheetMcpEndpoint,omitempty" xml:"SheetMcpEndpoint,omitempty"`
	// Supported only for DINGTALK_MINUTES. If this field is omitted, the original configuration is retained. If specified, it completely replaces the original scope JSON. Unspecified optional sub-fields are processed with default values. This field cannot be specified together with SyncEnabled. The scope parameter is required. Valid values: SPECIFIC (selects DingTalk Minutes by taskUuids; taskUuids must be a non-empty array of strings), TAG (selects DingTalk Minutes by tagIds; tagIds must be a non-empty array of strings; results from multiple tags are unioned and deduplicated), and ACCESSIBLE (synchronizes DingTalk Minutes created by the MCP-authorized identity and shared DingTalk Minutes; historyStartTime is required and serves as the lower limit for filtering by creation time; use ISO 8601 format with a time zone, such as 2026-01-01T00:00:00+08:00 or 2026-01-01T00:00:00Z). The selection fields for the three scope values cannot be mixed. The contentMode parameter is optional. Valid values: SUMMARY (default, summary only), TRANSCRIPT (transcript only), and SUMMARY_AND_TRANSCRIPT (summary and transcript merged into a single Markdown file). Each DingTalk Minute corresponds to one file within each link. Subsequent synchronization tasks re-read the content to detect changes. Narrowing the scope or removing tags does not automatically delete synchronized copies.
	//
	// example:
	//
	// {"scope":"ACCESSIBLE","historyStartTime":"2026-01-01T00:00:00+08:00","contentMode":"TRANSCRIPT"}
	SourceConfig *string `json:"SourceConfig,omitempty" xml:"SourceConfig,omitempty"`
	// Specifies whether to clean up copies in the current link following confirmed deletions at the source. If this parameter is omitted, the original configuration is retained. DINGTALK_MINUTES does not currently support this capability. Do not specify this parameter or set it to false. Removing DingTalk Minutes from tags or scopes does not automatically delete synchronized copies. For other sources, this parameter takes effect based on their supported capabilities. Subsequent synchronization tasks use the new value after the configuration is propagated.
	//
	// example:
	//
	// false
	SourceDeleteSyncEnabled *bool `json:"SourceDeleteSyncEnabled,omitempty" xml:"SourceDeleteSyncEnabled,omitempty"`
	// Specifies whether to enable automatic synchronization. This parameter can only be modified individually and cannot be changed together with other configurations.
	//
	// example:
	//
	// false
	SyncEnabled *bool `json:"SyncEnabled,omitempty" xml:"SyncEnabled,omitempty"`
	// The automatic synchronization interval, in minutes.
	//
	// example:
	//
	// 20
	SyncIntervalMinutes *int32 `json:"SyncIntervalMinutes,omitempty" xml:"SyncIntervalMinutes,omitempty"`
	// The new Feishu user access token.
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
	// The new Feishu user refresh token. It must be passed together with UserAccessToken. Two empty strings indicate deletion.
	//
	// example:
	//
	// example-user-refresh-token
	UserRefreshToken *string `json:"UserRefreshToken,omitempty" xml:"UserRefreshToken,omitempty"`
}

func (s UpdateKBSyncLinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateKBSyncLinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateKBSyncLinkRequest) GetAiTableMcpEndpoint() *string {
	return s.AiTableMcpEndpoint
}

func (s *UpdateKBSyncLinkRequest) GetChatMemberStaleTtlSeconds() *int32 {
	return s.ChatMemberStaleTtlSeconds
}

func (s *UpdateKBSyncLinkRequest) GetClientId() *string {
	return s.ClientId
}

func (s *UpdateKBSyncLinkRequest) GetClientSecret() *string {
	return s.ClientSecret
}

func (s *UpdateKBSyncLinkRequest) GetFeishuChatMemberStaleTtlSeconds() *int32 {
	return s.FeishuChatMemberStaleTtlSeconds
}

func (s *UpdateKBSyncLinkRequest) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *UpdateKBSyncLinkRequest) GetLinkId() *string {
	return s.LinkId
}

func (s *UpdateKBSyncLinkRequest) GetMcpEndpoint() *string {
	return s.McpEndpoint
}

func (s *UpdateKBSyncLinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *UpdateKBSyncLinkRequest) GetSelectionMode() *string {
	return s.SelectionMode
}

func (s *UpdateKBSyncLinkRequest) GetSelectionRules() *string {
	return s.SelectionRules
}

func (s *UpdateKBSyncLinkRequest) GetSheetMcpEndpoint() *string {
	return s.SheetMcpEndpoint
}

func (s *UpdateKBSyncLinkRequest) GetSourceConfig() *string {
	return s.SourceConfig
}

func (s *UpdateKBSyncLinkRequest) GetSourceDeleteSyncEnabled() *bool {
	return s.SourceDeleteSyncEnabled
}

func (s *UpdateKBSyncLinkRequest) GetSyncEnabled() *bool {
	return s.SyncEnabled
}

func (s *UpdateKBSyncLinkRequest) GetSyncIntervalMinutes() *int32 {
	return s.SyncIntervalMinutes
}

func (s *UpdateKBSyncLinkRequest) GetUserAccessToken() *string {
	return s.UserAccessToken
}

func (s *UpdateKBSyncLinkRequest) GetUserId() *string {
	return s.UserId
}

func (s *UpdateKBSyncLinkRequest) GetUserRefreshToken() *string {
	return s.UserRefreshToken
}

func (s *UpdateKBSyncLinkRequest) SetAiTableMcpEndpoint(v string) *UpdateKBSyncLinkRequest {
	s.AiTableMcpEndpoint = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetChatMemberStaleTtlSeconds(v int32) *UpdateKBSyncLinkRequest {
	s.ChatMemberStaleTtlSeconds = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetClientId(v string) *UpdateKBSyncLinkRequest {
	s.ClientId = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetClientSecret(v string) *UpdateKBSyncLinkRequest {
	s.ClientSecret = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetFeishuChatMemberStaleTtlSeconds(v int32) *UpdateKBSyncLinkRequest {
	s.FeishuChatMemberStaleTtlSeconds = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetKnowledgeBaseId(v string) *UpdateKBSyncLinkRequest {
	s.KnowledgeBaseId = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetLinkId(v string) *UpdateKBSyncLinkRequest {
	s.LinkId = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetMcpEndpoint(v string) *UpdateKBSyncLinkRequest {
	s.McpEndpoint = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetRegionId(v string) *UpdateKBSyncLinkRequest {
	s.RegionId = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetSelectionMode(v string) *UpdateKBSyncLinkRequest {
	s.SelectionMode = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetSelectionRules(v string) *UpdateKBSyncLinkRequest {
	s.SelectionRules = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetSheetMcpEndpoint(v string) *UpdateKBSyncLinkRequest {
	s.SheetMcpEndpoint = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetSourceConfig(v string) *UpdateKBSyncLinkRequest {
	s.SourceConfig = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetSourceDeleteSyncEnabled(v bool) *UpdateKBSyncLinkRequest {
	s.SourceDeleteSyncEnabled = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetSyncEnabled(v bool) *UpdateKBSyncLinkRequest {
	s.SyncEnabled = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetSyncIntervalMinutes(v int32) *UpdateKBSyncLinkRequest {
	s.SyncIntervalMinutes = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetUserAccessToken(v string) *UpdateKBSyncLinkRequest {
	s.UserAccessToken = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetUserId(v string) *UpdateKBSyncLinkRequest {
	s.UserId = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) SetUserRefreshToken(v string) *UpdateKBSyncLinkRequest {
	s.UserRefreshToken = &v
	return s
}

func (s *UpdateKBSyncLinkRequest) Validate() error {
	return dara.Validate(s)
}
