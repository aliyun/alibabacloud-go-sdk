// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendChatMessageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *SendChatMessageRequest
	GetAppToken() *string
	SetAutoPreference(v string) *SendChatMessageRequest
	GetAutoPreference() *string
	SetContent(v string) *SendChatMessageRequest
	GetContent() *string
	SetContentType(v string) *SendChatMessageRequest
	GetContentType() *string
	SetContextItems(v []*SendChatMessageRequestContextItems) *SendChatMessageRequest
	GetContextItems() []*SendChatMessageRequestContextItems
	SetDigitalEmployeeName(v []*string) *SendChatMessageRequest
	GetDigitalEmployeeName() []*string
	SetDirectChat(v bool) *SendChatMessageRequest
	GetDirectChat() *bool
	SetDirectMaxHistoryRounds(v interface{}) *SendChatMessageRequest
	GetDirectMaxHistoryRounds() interface{}
	SetEnableWebSearch(v bool) *SendChatMessageRequest
	GetEnableWebSearch() *bool
	SetFiles(v []*SendChatMessageRequestFiles) *SendChatMessageRequest
	GetFiles() []*SendChatMessageRequestFiles
	SetLocale(v string) *SendChatMessageRequest
	GetLocale() *string
	SetMcpCredentialParameters(v map[string]*string) *SendChatMessageRequest
	GetMcpCredentialParameters() map[string]*string
	SetModel(v string) *SendChatMessageRequest
	GetModel() *string
	SetOpsUserCode(v string) *SendChatMessageRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *SendChatMessageRequest
	GetOpsUserId() *string
	SetReuseLastSession(v bool) *SendChatMessageRequest
	GetReuseLastSession() *bool
	SetSegments(v []*SendChatMessageRequestSegments) *SendChatMessageRequest
	GetSegments() []*SendChatMessageRequestSegments
	SetSessionId(v string) *SendChatMessageRequest
	GetSessionId() *string
	SetStream(v bool) *SendChatMessageRequest
	GetStream() *bool
	SetTaskExecution(v *SendChatMessageRequestTaskExecution) *SendChatMessageRequest
	GetTaskExecution() *SendChatMessageRequestTaskExecution
	SetTenantId(v string) *SendChatMessageRequest
	GetTenantId() *string
	SetThinkingEnabled(v bool) *SendChatMessageRequest
	GetThinkingEnabled() *bool
	SetThinkingLevel(v string) *SendChatMessageRequest
	GetThinkingLevel() *string
	SetWorkMode(v string) *SendChatMessageRequest
	GetWorkMode() *string
}

type SendChatMessageRequest struct {
	// The platform application token (issued by the console). If provided, the operation is executed with the identity of the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The AUTO preference. Valid values: none (default), performance (effect first), and credit (cost first). If omitted or null, the session preference is inherited. An empty value resets the preference to none.
	//
	// example:
	//
	// performance
	AutoPreference *string `json:"autoPreference,omitempty" xml:"autoPreference,omitempty"`
	// The body of the user message.
	//
	// This parameter is required.
	//
	// example:
	//
	// Sample content
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The message type. Valid values: Text and Markdown.
	//
	// example:
	//
	// Text
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// The message or file entries referenced as context for the current turn.
	//
	// example:
	//
	// []
	ContextItems []*SendChatMessageRequestContextItems `json:"contextItems,omitempty" xml:"contextItems,omitempty" type:"Repeated"`
	// The list of digital employee names. For compatibility with the legacy format, a single string can also be passed.
	//
	// example:
	//
	// string_value
	DigitalEmployeeName []*string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty" type:"Repeated"`
	// Specifies whether to enable direct connection mode. If set to true, regular scenario routing is skipped and the direct conversation scenario is entered directly.
	//
	// example:
	//
	// false
	DirectChat *bool `json:"directChat,omitempty" xml:"directChat,omitempty"`
	// The number of recent complete direct Q&A rounds carried in the current turn, excluding the input of the current turn. This parameter takes effect only when workMode is set to direct or directChat is set to true. Valid values: JSON integers from 0 to 100. If omitted, the backend processes it as 0, carrying no history but still saving the current turn. Null, Boolean values, strings, decimals, and out-of-bound values are processed through the original direct path, and the gateway retains the original values for backend determination. This field is ignored in work or ask mode. This parameter does not limit the history range when converted to work mode.
	//
	// example:
	//
	// 1
	DirectMaxHistoryRounds interface{} `json:"directMaxHistoryRounds,omitempty" xml:"directMaxHistoryRounds,omitempty"`
	// Specifies whether to enable web search. Default value: false. In the task execution scenario (when taskExecution is passed), the task configuration prevails.
	//
	// example:
	//
	// false
	EnableWebSearch *bool `json:"enableWebSearch,omitempty" xml:"enableWebSearch,omitempty"`
	// The list of file references. Each item is an object, and fileId is required (returned by uploadChatFile).
	Files []*SendChatMessageRequestFiles `json:"files,omitempty" xml:"files,omitempty" type:"Repeated"`
	// The language for the current turn. Valid values: zh-CN and en-US. This parameter is used for API error messages and passed through to CodeAgent. If omitted, the current language behavior is retained and user settings are not modified.
	//
	// example:
	//
	// en-US
	Locale *string `json:"locale,omitempty" xml:"locale,omitempty"`
	// The MCP credential parameters used for the current chat turn. The key is a case-sensitive placeholder name, and the value is a string. After the asynchronous receipt is returned, the backend continues to use the values of the current turn. You must pass them again for the next turn in the same session.
	//
	// example:
	//
	// {"Finance-Auth":"mcp-demo-value-20261207"}
	McpCredentialParameters map[string]*string `json:"mcpCredentialParameters,omitempty" xml:"mcpCredentialParameters,omitempty"`
	// The abstract model tier. Valid values: quick, standard, and flagship. If omitted, standard is used for new sessions, and the current tier is retained for existing sessions.
	//
	// example:
	//
	// quick
	Model *string `json:"model,omitempty" xml:"model,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserId. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserCode. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// Specifies whether to reuse the most recent session under the digital employee when sessionId is not passed (CLI scenario). Default value: false, which means a new session is created.
	//
	// example:
	//
	// false
	ReuseLastSession *bool `json:"reuseLastSession,omitempty" xml:"reuseLastSession,omitempty"`
	// The structured segments in the message, such as sessions or object mentions.
	//
	// example:
	//
	// []
	Segments []*SendChatMessageRequestSegments `json:"segments,omitempty" xml:"segments,omitempty" type:"Repeated"`
	// The session ID.
	//
	// example:
	//
	// exampleSessionId
	SessionId *string `json:"sessionId,omitempty" xml:"sessionId,omitempty"`
	// Specifies whether to use streaming output.
	//
	// example:
	//
	// true
	Stream *bool `json:"stream,omitempty" xml:"stream,omitempty"`
	// The task execution metadata returned by executeScheduledTask. If passed, the request is processed through the task execution pipeline.
	TaskExecution *SendChatMessageRequestTaskExecution `json:"taskExecution,omitempty" xml:"taskExecution,omitempty" type:"Struct"`
	// The effective tenant ID.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// Specifies whether to explicitly override the thinking mode for the current turn. If not passed in AUTO mode, the decision model determines it. If not passed in a fixed tier, the personal settings are retained. The final behavior complies with the model capabilities and tenant switches.
	//
	// example:
	//
	// true
	ThinkingEnabled *bool `json:"thinkingEnabled,omitempty" xml:"thinkingEnabled,omitempty"`
	// The explicit override for the thinking intensity for the current turn. If not passed in AUTO mode, the decision model determines it. If not passed in a fixed tier, the personal settings are retained. The final behavior complies with the model capabilities and tenant switches.
	//
	// example:
	//
	// medium
	ThinkingLevel *string `json:"thinkingLevel,omitempty" xml:"thinkingLevel,omitempty"`
	// The session work mode. Valid values: ask (quick Q&A, which trims tools, skills, and connectors for single-turn direct answers), work (deep work, which is the default), and direct (direct connection mode at the request level, which does not start the sandbox and prevents context pollution, equivalent to directChat=true). The ask and work modes are session-level: the mode is fixed when a new session is created, and subsequent chats inherit the session mode by default. If the explicitly passed value is inconsistent with the session mode, a parameter error is returned. To switch modes, create a new session or fork the session. In multi-digital-employee or task execution scenarios, if ask is passed, it takes effect as work. If directChat is set to true, this parameter is ignored.
	//
	// example:
	//
	// work
	WorkMode *string `json:"workMode,omitempty" xml:"workMode,omitempty"`
}

func (s SendChatMessageRequest) String() string {
	return dara.Prettify(s)
}

func (s SendChatMessageRequest) GoString() string {
	return s.String()
}

func (s *SendChatMessageRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *SendChatMessageRequest) GetAutoPreference() *string {
	return s.AutoPreference
}

func (s *SendChatMessageRequest) GetContent() *string {
	return s.Content
}

func (s *SendChatMessageRequest) GetContentType() *string {
	return s.ContentType
}

func (s *SendChatMessageRequest) GetContextItems() []*SendChatMessageRequestContextItems {
	return s.ContextItems
}

func (s *SendChatMessageRequest) GetDigitalEmployeeName() []*string {
	return s.DigitalEmployeeName
}

func (s *SendChatMessageRequest) GetDirectChat() *bool {
	return s.DirectChat
}

func (s *SendChatMessageRequest) GetDirectMaxHistoryRounds() interface{} {
	return s.DirectMaxHistoryRounds
}

func (s *SendChatMessageRequest) GetEnableWebSearch() *bool {
	return s.EnableWebSearch
}

func (s *SendChatMessageRequest) GetFiles() []*SendChatMessageRequestFiles {
	return s.Files
}

func (s *SendChatMessageRequest) GetLocale() *string {
	return s.Locale
}

func (s *SendChatMessageRequest) GetMcpCredentialParameters() map[string]*string {
	return s.McpCredentialParameters
}

func (s *SendChatMessageRequest) GetModel() *string {
	return s.Model
}

func (s *SendChatMessageRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *SendChatMessageRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *SendChatMessageRequest) GetReuseLastSession() *bool {
	return s.ReuseLastSession
}

func (s *SendChatMessageRequest) GetSegments() []*SendChatMessageRequestSegments {
	return s.Segments
}

func (s *SendChatMessageRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *SendChatMessageRequest) GetStream() *bool {
	return s.Stream
}

func (s *SendChatMessageRequest) GetTaskExecution() *SendChatMessageRequestTaskExecution {
	return s.TaskExecution
}

func (s *SendChatMessageRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *SendChatMessageRequest) GetThinkingEnabled() *bool {
	return s.ThinkingEnabled
}

func (s *SendChatMessageRequest) GetThinkingLevel() *string {
	return s.ThinkingLevel
}

func (s *SendChatMessageRequest) GetWorkMode() *string {
	return s.WorkMode
}

func (s *SendChatMessageRequest) SetAppToken(v string) *SendChatMessageRequest {
	s.AppToken = &v
	return s
}

func (s *SendChatMessageRequest) SetAutoPreference(v string) *SendChatMessageRequest {
	s.AutoPreference = &v
	return s
}

func (s *SendChatMessageRequest) SetContent(v string) *SendChatMessageRequest {
	s.Content = &v
	return s
}

func (s *SendChatMessageRequest) SetContentType(v string) *SendChatMessageRequest {
	s.ContentType = &v
	return s
}

func (s *SendChatMessageRequest) SetContextItems(v []*SendChatMessageRequestContextItems) *SendChatMessageRequest {
	s.ContextItems = v
	return s
}

func (s *SendChatMessageRequest) SetDigitalEmployeeName(v []*string) *SendChatMessageRequest {
	s.DigitalEmployeeName = v
	return s
}

func (s *SendChatMessageRequest) SetDirectChat(v bool) *SendChatMessageRequest {
	s.DirectChat = &v
	return s
}

func (s *SendChatMessageRequest) SetDirectMaxHistoryRounds(v interface{}) *SendChatMessageRequest {
	s.DirectMaxHistoryRounds = v
	return s
}

func (s *SendChatMessageRequest) SetEnableWebSearch(v bool) *SendChatMessageRequest {
	s.EnableWebSearch = &v
	return s
}

func (s *SendChatMessageRequest) SetFiles(v []*SendChatMessageRequestFiles) *SendChatMessageRequest {
	s.Files = v
	return s
}

func (s *SendChatMessageRequest) SetLocale(v string) *SendChatMessageRequest {
	s.Locale = &v
	return s
}

func (s *SendChatMessageRequest) SetMcpCredentialParameters(v map[string]*string) *SendChatMessageRequest {
	s.McpCredentialParameters = v
	return s
}

func (s *SendChatMessageRequest) SetModel(v string) *SendChatMessageRequest {
	s.Model = &v
	return s
}

func (s *SendChatMessageRequest) SetOpsUserCode(v string) *SendChatMessageRequest {
	s.OpsUserCode = &v
	return s
}

func (s *SendChatMessageRequest) SetOpsUserId(v string) *SendChatMessageRequest {
	s.OpsUserId = &v
	return s
}

func (s *SendChatMessageRequest) SetReuseLastSession(v bool) *SendChatMessageRequest {
	s.ReuseLastSession = &v
	return s
}

func (s *SendChatMessageRequest) SetSegments(v []*SendChatMessageRequestSegments) *SendChatMessageRequest {
	s.Segments = v
	return s
}

func (s *SendChatMessageRequest) SetSessionId(v string) *SendChatMessageRequest {
	s.SessionId = &v
	return s
}

func (s *SendChatMessageRequest) SetStream(v bool) *SendChatMessageRequest {
	s.Stream = &v
	return s
}

func (s *SendChatMessageRequest) SetTaskExecution(v *SendChatMessageRequestTaskExecution) *SendChatMessageRequest {
	s.TaskExecution = v
	return s
}

func (s *SendChatMessageRequest) SetTenantId(v string) *SendChatMessageRequest {
	s.TenantId = &v
	return s
}

func (s *SendChatMessageRequest) SetThinkingEnabled(v bool) *SendChatMessageRequest {
	s.ThinkingEnabled = &v
	return s
}

func (s *SendChatMessageRequest) SetThinkingLevel(v string) *SendChatMessageRequest {
	s.ThinkingLevel = &v
	return s
}

func (s *SendChatMessageRequest) SetWorkMode(v string) *SendChatMessageRequest {
	s.WorkMode = &v
	return s
}

func (s *SendChatMessageRequest) Validate() error {
	if s.ContextItems != nil {
		for _, item := range s.ContextItems {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Files != nil {
		for _, item := range s.Files {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Segments != nil {
		for _, item := range s.Segments {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TaskExecution != nil {
		if err := s.TaskExecution.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendChatMessageRequestContextItems struct {
	// The user\"s annotation on the referenced content.
	//
	// example:
	//
	// Please verify the data for the East China region
	Annotation *string `json:"annotation,omitempty" xml:"annotation,omitempty"`
	// The list of files associated with the annotation.
	//
	// example:
	//
	// []
	AnnotationFiles []*SendChatMessageRequestContextItemsAnnotationFiles `json:"annotationFiles,omitempty" xml:"annotationFiles,omitempty" type:"Repeated"`
	// The body of the referenced content.
	//
	// example:
	//
	// Sales revenue for this month
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The ID of the referenced file.
	//
	// example:
	//
	// exampleFileId
	FileId *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	// The name of the referenced file.
	//
	// example:
	//
	// Sales data.xlsx
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The type of the referenced file.
	//
	// example:
	//
	// xlsx
	FileType *string `json:"fileType,omitempty" xml:"fileType,omitempty"`
	// The ID of the referenced message.
	//
	// example:
	//
	// exampleMessageId
	MessageId *string `json:"messageId,omitempty" xml:"messageId,omitempty"`
	// The name of the message sender.
	//
	// example:
	//
	// Sales Assistant
	SenderName *string `json:"senderName,omitempty" xml:"senderName,omitempty"`
	// The context entry type.
	//
	// example:
	//
	// message_annotation
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s SendChatMessageRequestContextItems) String() string {
	return dara.Prettify(s)
}

func (s SendChatMessageRequestContextItems) GoString() string {
	return s.String()
}

func (s *SendChatMessageRequestContextItems) GetAnnotation() *string {
	return s.Annotation
}

func (s *SendChatMessageRequestContextItems) GetAnnotationFiles() []*SendChatMessageRequestContextItemsAnnotationFiles {
	return s.AnnotationFiles
}

func (s *SendChatMessageRequestContextItems) GetContent() *string {
	return s.Content
}

func (s *SendChatMessageRequestContextItems) GetFileId() *string {
	return s.FileId
}

func (s *SendChatMessageRequestContextItems) GetFileName() *string {
	return s.FileName
}

func (s *SendChatMessageRequestContextItems) GetFileType() *string {
	return s.FileType
}

func (s *SendChatMessageRequestContextItems) GetMessageId() *string {
	return s.MessageId
}

func (s *SendChatMessageRequestContextItems) GetSenderName() *string {
	return s.SenderName
}

func (s *SendChatMessageRequestContextItems) GetType() *string {
	return s.Type
}

func (s *SendChatMessageRequestContextItems) SetAnnotation(v string) *SendChatMessageRequestContextItems {
	s.Annotation = &v
	return s
}

func (s *SendChatMessageRequestContextItems) SetAnnotationFiles(v []*SendChatMessageRequestContextItemsAnnotationFiles) *SendChatMessageRequestContextItems {
	s.AnnotationFiles = v
	return s
}

func (s *SendChatMessageRequestContextItems) SetContent(v string) *SendChatMessageRequestContextItems {
	s.Content = &v
	return s
}

func (s *SendChatMessageRequestContextItems) SetFileId(v string) *SendChatMessageRequestContextItems {
	s.FileId = &v
	return s
}

func (s *SendChatMessageRequestContextItems) SetFileName(v string) *SendChatMessageRequestContextItems {
	s.FileName = &v
	return s
}

func (s *SendChatMessageRequestContextItems) SetFileType(v string) *SendChatMessageRequestContextItems {
	s.FileType = &v
	return s
}

func (s *SendChatMessageRequestContextItems) SetMessageId(v string) *SendChatMessageRequestContextItems {
	s.MessageId = &v
	return s
}

func (s *SendChatMessageRequestContextItems) SetSenderName(v string) *SendChatMessageRequestContextItems {
	s.SenderName = &v
	return s
}

func (s *SendChatMessageRequestContextItems) SetType(v string) *SendChatMessageRequestContextItems {
	s.Type = &v
	return s
}

func (s *SendChatMessageRequestContextItems) Validate() error {
	if s.AnnotationFiles != nil {
		for _, item := range s.AnnotationFiles {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SendChatMessageRequestContextItemsAnnotationFiles struct {
	// The file name.
	//
	// example:
	//
	// Supplementary notes.pdf
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The public access URL of the file.
	//
	// example:
	//
	// https://example.com/public/file
	FilePublicUrl *string `json:"filePublicUrl,omitempty" xml:"filePublicUrl,omitempty"`
	// The file record ID.
	//
	// example:
	//
	// exampleFileRecordId
	FileRecordId *string `json:"fileRecordId,omitempty" xml:"fileRecordId,omitempty"`
	// The internal access URL of the file.
	//
	// example:
	//
	// https://example.com/file
	FileUrl *string `json:"fileUrl,omitempty" xml:"fileUrl,omitempty"`
}

func (s SendChatMessageRequestContextItemsAnnotationFiles) String() string {
	return dara.Prettify(s)
}

func (s SendChatMessageRequestContextItemsAnnotationFiles) GoString() string {
	return s.String()
}

func (s *SendChatMessageRequestContextItemsAnnotationFiles) GetFileName() *string {
	return s.FileName
}

func (s *SendChatMessageRequestContextItemsAnnotationFiles) GetFilePublicUrl() *string {
	return s.FilePublicUrl
}

func (s *SendChatMessageRequestContextItemsAnnotationFiles) GetFileRecordId() *string {
	return s.FileRecordId
}

func (s *SendChatMessageRequestContextItemsAnnotationFiles) GetFileUrl() *string {
	return s.FileUrl
}

func (s *SendChatMessageRequestContextItemsAnnotationFiles) SetFileName(v string) *SendChatMessageRequestContextItemsAnnotationFiles {
	s.FileName = &v
	return s
}

func (s *SendChatMessageRequestContextItemsAnnotationFiles) SetFilePublicUrl(v string) *SendChatMessageRequestContextItemsAnnotationFiles {
	s.FilePublicUrl = &v
	return s
}

func (s *SendChatMessageRequestContextItemsAnnotationFiles) SetFileRecordId(v string) *SendChatMessageRequestContextItemsAnnotationFiles {
	s.FileRecordId = &v
	return s
}

func (s *SendChatMessageRequestContextItemsAnnotationFiles) SetFileUrl(v string) *SendChatMessageRequestContextItemsAnnotationFiles {
	s.FileUrl = &v
	return s
}

func (s *SendChatMessageRequestContextItemsAnnotationFiles) Validate() error {
	return dara.Validate(s)
}

type SendChatMessageRequestFiles struct {
	// The file ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleFileId
	FileId *string `json:"fileId,omitempty" xml:"fileId,omitempty"`
	// The element type. Valid values: text, web_search, mention, and skill.
	//
	// example:
	//
	// text
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s SendChatMessageRequestFiles) String() string {
	return dara.Prettify(s)
}

func (s SendChatMessageRequestFiles) GoString() string {
	return s.String()
}

func (s *SendChatMessageRequestFiles) GetFileId() *string {
	return s.FileId
}

func (s *SendChatMessageRequestFiles) GetType() *string {
	return s.Type
}

func (s *SendChatMessageRequestFiles) SetFileId(v string) *SendChatMessageRequestFiles {
	s.FileId = &v
	return s
}

func (s *SendChatMessageRequestFiles) SetType(v string) *SendChatMessageRequestFiles {
	s.Type = &v
	return s
}

func (s *SendChatMessageRequestFiles) Validate() error {
	return dara.Validate(s)
}

type SendChatMessageRequestSegments struct {
	// 业务动作 ID
	//
	// example:
	//
	// 208
	ActionId *string `json:"actionId,omitempty" xml:"actionId,omitempty"`
	// 技能或连接编码
	//
	// example:
	//
	// quickbi
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// 多环境连接标识
	//
	// example:
	//
	// prod
	ConnectionId *string `json:"connectionId,omitempty" xml:"connectionId,omitempty"`
	// The display content of the segment.
	//
	// example:
	//
	// Previous session
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// 主对象所属图谱
	//
	// example:
	//
	// crm
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// 是否为目录
	//
	// example:
	//
	// false
	IsDir *bool `json:"isDir,omitempty" xml:"isDir,omitempty"`
	// The category of the mentioned object.
	//
	// example:
	//
	// conversations
	MentionType *string `json:"mentionType,omitempty" xml:"mentionType,omitempty"`
	// The name of the referenced object.
	//
	// example:
	//
	// Previous session
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The ID of the referenced object.
	//
	// example:
	//
	// exampleObjectId
	ObjectId *string `json:"objectId,omitempty" xml:"objectId,omitempty"`
	// The object type of the referenced object.
	//
	// example:
	//
	// conversation
	ObjectType *string `json:"objectType,omitempty" xml:"objectType,omitempty"`
	// 动作发布版本
	//
	// example:
	//
	// 3
	PublishedVersion *int64 `json:"publishedVersion,omitempty" xml:"publishedVersion,omitempty"`
	// The session type.
	//
	// example:
	//
	// personal
	SessionType *string `json:"sessionType,omitempty" xml:"sessionType,omitempty"`
	// The segment type.
	//
	// example:
	//
	// mention
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// 指定产出版本
	//
	// example:
	//
	// v1
	VersionId *string `json:"versionId,omitempty" xml:"versionId,omitempty"`
}

func (s SendChatMessageRequestSegments) String() string {
	return dara.Prettify(s)
}

func (s SendChatMessageRequestSegments) GoString() string {
	return s.String()
}

func (s *SendChatMessageRequestSegments) GetActionId() *string {
	return s.ActionId
}

func (s *SendChatMessageRequestSegments) GetCode() *string {
	return s.Code
}

func (s *SendChatMessageRequestSegments) GetConnectionId() *string {
	return s.ConnectionId
}

func (s *SendChatMessageRequestSegments) GetContent() *string {
	return s.Content
}

func (s *SendChatMessageRequestSegments) GetGraphName() *string {
	return s.GraphName
}

func (s *SendChatMessageRequestSegments) GetIsDir() *bool {
	return s.IsDir
}

func (s *SendChatMessageRequestSegments) GetMentionType() *string {
	return s.MentionType
}

func (s *SendChatMessageRequestSegments) GetName() *string {
	return s.Name
}

func (s *SendChatMessageRequestSegments) GetObjectId() *string {
	return s.ObjectId
}

func (s *SendChatMessageRequestSegments) GetObjectType() *string {
	return s.ObjectType
}

func (s *SendChatMessageRequestSegments) GetPublishedVersion() *int64 {
	return s.PublishedVersion
}

func (s *SendChatMessageRequestSegments) GetSessionType() *string {
	return s.SessionType
}

func (s *SendChatMessageRequestSegments) GetType() *string {
	return s.Type
}

func (s *SendChatMessageRequestSegments) GetVersionId() *string {
	return s.VersionId
}

func (s *SendChatMessageRequestSegments) SetActionId(v string) *SendChatMessageRequestSegments {
	s.ActionId = &v
	return s
}

func (s *SendChatMessageRequestSegments) SetCode(v string) *SendChatMessageRequestSegments {
	s.Code = &v
	return s
}

func (s *SendChatMessageRequestSegments) SetConnectionId(v string) *SendChatMessageRequestSegments {
	s.ConnectionId = &v
	return s
}

func (s *SendChatMessageRequestSegments) SetContent(v string) *SendChatMessageRequestSegments {
	s.Content = &v
	return s
}

func (s *SendChatMessageRequestSegments) SetGraphName(v string) *SendChatMessageRequestSegments {
	s.GraphName = &v
	return s
}

func (s *SendChatMessageRequestSegments) SetIsDir(v bool) *SendChatMessageRequestSegments {
	s.IsDir = &v
	return s
}

func (s *SendChatMessageRequestSegments) SetMentionType(v string) *SendChatMessageRequestSegments {
	s.MentionType = &v
	return s
}

func (s *SendChatMessageRequestSegments) SetName(v string) *SendChatMessageRequestSegments {
	s.Name = &v
	return s
}

func (s *SendChatMessageRequestSegments) SetObjectId(v string) *SendChatMessageRequestSegments {
	s.ObjectId = &v
	return s
}

func (s *SendChatMessageRequestSegments) SetObjectType(v string) *SendChatMessageRequestSegments {
	s.ObjectType = &v
	return s
}

func (s *SendChatMessageRequestSegments) SetPublishedVersion(v int64) *SendChatMessageRequestSegments {
	s.PublishedVersion = &v
	return s
}

func (s *SendChatMessageRequestSegments) SetSessionType(v string) *SendChatMessageRequestSegments {
	s.SessionType = &v
	return s
}

func (s *SendChatMessageRequestSegments) SetType(v string) *SendChatMessageRequestSegments {
	s.Type = &v
	return s
}

func (s *SendChatMessageRequestSegments) SetVersionId(v string) *SendChatMessageRequestSegments {
	s.VersionId = &v
	return s
}

func (s *SendChatMessageRequestSegments) Validate() error {
	return dara.Validate(s)
}

type SendChatMessageRequestTaskExecution struct {
	// The billing ID.
	//
	// example:
	//
	// exampleBillingId
	BillingId *string `json:"billingId,omitempty" xml:"billingId,omitempty"`
	// Specifies whether to enable web search.
	//
	// example:
	//
	// true
	EnableWebSearch *bool `json:"enableWebSearch,omitempty" xml:"enableWebSearch,omitempty"`
	// The execution record ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleExecutionId
	ExecutionId *string `json:"executionId,omitempty" xml:"executionId,omitempty"`
	// The digital employee name.
	//
	// example:
	//
	// string_value
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
	// The list of associated skill codes.
	//
	// example:
	//
	// string_value
	SkillCodes []*string `json:"skillCodes,omitempty" xml:"skillCodes,omitempty" type:"Repeated"`
	// The task ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// exampleTaskId
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The task name.
	//
	// example:
	//
	// string_value
	TaskName *string `json:"taskName,omitempty" xml:"taskName,omitempty"`
	// The task understanding content.
	//
	// example:
	//
	// string_value
	TaskUnderstand *string `json:"taskUnderstand,omitempty" xml:"taskUnderstand,omitempty"`
	// The ID of the tenant to which the task belongs.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The ID of the user to which the task belongs.
	//
	// example:
	//
	// exampleUserId
	UserId *string `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s SendChatMessageRequestTaskExecution) String() string {
	return dara.Prettify(s)
}

func (s SendChatMessageRequestTaskExecution) GoString() string {
	return s.String()
}

func (s *SendChatMessageRequestTaskExecution) GetBillingId() *string {
	return s.BillingId
}

func (s *SendChatMessageRequestTaskExecution) GetEnableWebSearch() *bool {
	return s.EnableWebSearch
}

func (s *SendChatMessageRequestTaskExecution) GetExecutionId() *string {
	return s.ExecutionId
}

func (s *SendChatMessageRequestTaskExecution) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *SendChatMessageRequestTaskExecution) GetSkillCodes() []*string {
	return s.SkillCodes
}

func (s *SendChatMessageRequestTaskExecution) GetTaskId() *string {
	return s.TaskId
}

func (s *SendChatMessageRequestTaskExecution) GetTaskName() *string {
	return s.TaskName
}

func (s *SendChatMessageRequestTaskExecution) GetTaskUnderstand() *string {
	return s.TaskUnderstand
}

func (s *SendChatMessageRequestTaskExecution) GetTenantId() *string {
	return s.TenantId
}

func (s *SendChatMessageRequestTaskExecution) GetUserId() *string {
	return s.UserId
}

func (s *SendChatMessageRequestTaskExecution) SetBillingId(v string) *SendChatMessageRequestTaskExecution {
	s.BillingId = &v
	return s
}

func (s *SendChatMessageRequestTaskExecution) SetEnableWebSearch(v bool) *SendChatMessageRequestTaskExecution {
	s.EnableWebSearch = &v
	return s
}

func (s *SendChatMessageRequestTaskExecution) SetExecutionId(v string) *SendChatMessageRequestTaskExecution {
	s.ExecutionId = &v
	return s
}

func (s *SendChatMessageRequestTaskExecution) SetOperatingObjectName(v string) *SendChatMessageRequestTaskExecution {
	s.OperatingObjectName = &v
	return s
}

func (s *SendChatMessageRequestTaskExecution) SetSkillCodes(v []*string) *SendChatMessageRequestTaskExecution {
	s.SkillCodes = v
	return s
}

func (s *SendChatMessageRequestTaskExecution) SetTaskId(v string) *SendChatMessageRequestTaskExecution {
	s.TaskId = &v
	return s
}

func (s *SendChatMessageRequestTaskExecution) SetTaskName(v string) *SendChatMessageRequestTaskExecution {
	s.TaskName = &v
	return s
}

func (s *SendChatMessageRequestTaskExecution) SetTaskUnderstand(v string) *SendChatMessageRequestTaskExecution {
	s.TaskUnderstand = &v
	return s
}

func (s *SendChatMessageRequestTaskExecution) SetTenantId(v string) *SendChatMessageRequestTaskExecution {
	s.TenantId = &v
	return s
}

func (s *SendChatMessageRequestTaskExecution) SetUserId(v string) *SendChatMessageRequestTaskExecution {
	s.UserId = &v
	return s
}

func (s *SendChatMessageRequestTaskExecution) Validate() error {
	return dara.Validate(s)
}
