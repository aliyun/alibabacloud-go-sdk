// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iProcessProtectedOriginalResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ProcessProtectedOriginalResponseBody
	GetCode() *string
	SetData(v *ProcessProtectedOriginalResponseBodyData) *ProcessProtectedOriginalResponseBody
	GetData() *ProcessProtectedOriginalResponseBodyData
	SetHttpStatusCode(v int32) *ProcessProtectedOriginalResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ProcessProtectedOriginalResponseBody
	GetMessage() *string
	SetRequestId(v string) *ProcessProtectedOriginalResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ProcessProtectedOriginalResponseBody
	GetSuccess() *bool
}

type ProcessProtectedOriginalResponseBody struct {
	// 请求成功时返回 SUCCESS，失败时返回对应的错误码。
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// 返回当前资产和处理状态。
	Data *ProcessProtectedOriginalResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// 本次请求返回的 HTTP 状态码。
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// 请求的处理结果。请求失败时，可结合 code 查看原因。
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// 本次请求的唯一标识。排查问题时，请提供此 ID。
	//
	// example:
	//
	// A4B61D85-7B55-4CE2-A1AC-117D60F34026
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// 返回 true 表示已受理加工任务。请查询资产的 publishedResultAvailable 字段，确认加工结果是否已发布。
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s ProcessProtectedOriginalResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ProcessProtectedOriginalResponseBody) GoString() string {
	return s.String()
}

func (s *ProcessProtectedOriginalResponseBody) GetCode() *string {
	return s.Code
}

func (s *ProcessProtectedOriginalResponseBody) GetData() *ProcessProtectedOriginalResponseBodyData {
	return s.Data
}

func (s *ProcessProtectedOriginalResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ProcessProtectedOriginalResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ProcessProtectedOriginalResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ProcessProtectedOriginalResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ProcessProtectedOriginalResponseBody) SetCode(v string) *ProcessProtectedOriginalResponseBody {
	s.Code = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBody) SetData(v *ProcessProtectedOriginalResponseBodyData) *ProcessProtectedOriginalResponseBody {
	s.Data = v
	return s
}

func (s *ProcessProtectedOriginalResponseBody) SetHttpStatusCode(v int32) *ProcessProtectedOriginalResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBody) SetMessage(v string) *ProcessProtectedOriginalResponseBody {
	s.Message = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBody) SetRequestId(v string) *ProcessProtectedOriginalResponseBody {
	s.RequestId = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBody) SetSuccess(v bool) *ProcessProtectedOriginalResponseBody {
	s.Success = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ProcessProtectedOriginalResponseBodyData struct {
	// 资产的稳定 ID。新建时可指定；未指定 assetId 但提供 clientToken 时由平台按资源范围和 clientToken 稳定派生，两者均未提供时每次请求创建新资产。overwrite=true 可以为同一资产登记新的上传会话，新结果发布前继续使用旧发布版本。
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// 本次资产处理使用的有效分块配置。上传显式配置优先于知识库默认值；后续知识库配置修改不改变该快照。
	ChunkConfiguration *ProcessProtectedOriginalResponseBodyDataChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// 当前已发布结果的 Chunk 总数，首次发布前为 0；重新分块或编辑处理中仍统计已发布结果。
	//
	// example:
	//
	// 20
	ChunkCount *int32 `json:"chunkCount,omitempty" xml:"chunkCount,omitempty"`
	// 该资产上传原件的 MIME 类型。
	//
	// example:
	//
	// application/pdf
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// ISO 8601 UTC 时间。
	//
	// example:
	//
	// 2026-10-27T02:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// 禁用后不参与普通查看、检索和下载；管理接口仍受管理权限控制。
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// 当前上传原件的文件名；修改显示名称不改变此值。
	//
	// example:
	//
	// guide.pdf
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// 资产所属知识库。
	//
	// example:
	//
	// kb-001
	KnowledgeBaseId *string `json:"knowledgeBaseId,omitempty" xml:"knowledgeBaseId,omitempty"`
	// 当前上传或处理的脱敏错误；不含内部凭据、路径和运行标识。
	LastError *ProcessProtectedOriginalResponseBodyDataLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// 已生效的完整元数据键值列表，含常量和系统变量结果；涉及检索投影的补丁在新结果发布前不覆盖旧生效值。
	//
	// example:
	//
	// [{"key":"department","value":"engineering"}]
	Metadata []*ProcessProtectedOriginalResponseBodyDataMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Repeated"`
	// 默认采用上传文件名，可通过 UpdateAsset 修改显示名称。
	//
	// example:
	//
	// guide.pdf
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 已发布版本存在且资产未禁用、未删除时为 true；重新分块或编辑失败时可能仍为 true，首次处理失败时为 false。
	//
	// example:
	//
	// true
	PublishedResultAvailable *bool `json:"publishedResultAvailable,omitempty" xml:"publishedResultAvailable,omitempty"`
	// 当前原件字节数；上传确认前不返回，确认后返回经 OSS HEAD 校验的实际大小。
	//
	// example:
	//
	// 102400
	SizeBytes *int64 `json:"sizeBytes,omitempty" xml:"sizeBytes,omitempty"`
	// 源文件最后修改时间，UTC epoch 毫秒；未提供时不返回。
	//
	// example:
	//
	// 1793066400000
	SourceModifiedTime *int64 `json:"sourceModifiedTime,omitempty" xml:"sourceModifiedTime,omitempty"`
	// 资产导入渠道，如 UPLOAD、OSS；由平台根据可信接入路径记录，不用于授予访问权限。
	//
	// example:
	//
	// UPLOAD
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// 原件来源的 URI，仅用于溯源，不是下载授权，也不触发服务端抓取。
	//
	// example:
	//
	// oss://source-bucket/path/guide.pdf
	SourceUri *string `json:"sourceUri,omitempty" xml:"sourceUri,omitempty"`
	// 文档当前上传或处理状态。上传、重建和 Chunk 正文编辑均通过 GetAsset 轮询；PENDING 为等待处理，PROCESSING 为正在处理，完成发布后为 COMPLETED，最终失败为 FAILED 并返回 lastError。不表示某次历史请求的结果。首次处理失败没有可读结果；覆盖上传、重建或编辑期间以及失败后，已发布结果在启用和删除状态允许时仍可读。
	//
	// example:
	//
	// PROCESSING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// ISO 8601 UTC 时间。
	//
	// example:
	//
	// 2026-10-27T02:05:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// 资产所属工作空间。
	//
	// example:
	//
	// ws-001
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
}

func (s ProcessProtectedOriginalResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ProcessProtectedOriginalResponseBodyData) GoString() string {
	return s.String()
}

func (s *ProcessProtectedOriginalResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *ProcessProtectedOriginalResponseBodyData) GetChunkConfiguration() *ProcessProtectedOriginalResponseBodyDataChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *ProcessProtectedOriginalResponseBodyData) GetChunkCount() *int32 {
	return s.ChunkCount
}

func (s *ProcessProtectedOriginalResponseBodyData) GetContentType() *string {
	return s.ContentType
}

func (s *ProcessProtectedOriginalResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ProcessProtectedOriginalResponseBodyData) GetEnabled() *bool {
	return s.Enabled
}

func (s *ProcessProtectedOriginalResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *ProcessProtectedOriginalResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *ProcessProtectedOriginalResponseBodyData) GetLastError() *ProcessProtectedOriginalResponseBodyDataLastError {
	return s.LastError
}

func (s *ProcessProtectedOriginalResponseBodyData) GetMetadata() []*ProcessProtectedOriginalResponseBodyDataMetadata {
	return s.Metadata
}

func (s *ProcessProtectedOriginalResponseBodyData) GetName() *string {
	return s.Name
}

func (s *ProcessProtectedOriginalResponseBodyData) GetPublishedResultAvailable() *bool {
	return s.PublishedResultAvailable
}

func (s *ProcessProtectedOriginalResponseBodyData) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *ProcessProtectedOriginalResponseBodyData) GetSourceModifiedTime() *int64 {
	return s.SourceModifiedTime
}

func (s *ProcessProtectedOriginalResponseBodyData) GetSourceType() *string {
	return s.SourceType
}

func (s *ProcessProtectedOriginalResponseBodyData) GetSourceUri() *string {
	return s.SourceUri
}

func (s *ProcessProtectedOriginalResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *ProcessProtectedOriginalResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ProcessProtectedOriginalResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ProcessProtectedOriginalResponseBodyData) SetAssetId(v string) *ProcessProtectedOriginalResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetChunkConfiguration(v *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) *ProcessProtectedOriginalResponseBodyData {
	s.ChunkConfiguration = v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetChunkCount(v int32) *ProcessProtectedOriginalResponseBodyData {
	s.ChunkCount = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetContentType(v string) *ProcessProtectedOriginalResponseBodyData {
	s.ContentType = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetCreatedAt(v string) *ProcessProtectedOriginalResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetEnabled(v bool) *ProcessProtectedOriginalResponseBodyData {
	s.Enabled = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetFileName(v string) *ProcessProtectedOriginalResponseBodyData {
	s.FileName = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetKnowledgeBaseId(v string) *ProcessProtectedOriginalResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetLastError(v *ProcessProtectedOriginalResponseBodyDataLastError) *ProcessProtectedOriginalResponseBodyData {
	s.LastError = v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetMetadata(v []*ProcessProtectedOriginalResponseBodyDataMetadata) *ProcessProtectedOriginalResponseBodyData {
	s.Metadata = v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetName(v string) *ProcessProtectedOriginalResponseBodyData {
	s.Name = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetPublishedResultAvailable(v bool) *ProcessProtectedOriginalResponseBodyData {
	s.PublishedResultAvailable = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetSizeBytes(v int64) *ProcessProtectedOriginalResponseBodyData {
	s.SizeBytes = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetSourceModifiedTime(v int64) *ProcessProtectedOriginalResponseBodyData {
	s.SourceModifiedTime = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetSourceType(v string) *ProcessProtectedOriginalResponseBodyData {
	s.SourceType = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetSourceUri(v string) *ProcessProtectedOriginalResponseBodyData {
	s.SourceUri = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetStatus(v string) *ProcessProtectedOriginalResponseBodyData {
	s.Status = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetUpdatedAt(v string) *ProcessProtectedOriginalResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) SetWorkspaceId(v string) *ProcessProtectedOriginalResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyData) Validate() error {
	if s.ChunkConfiguration != nil {
		if err := s.ChunkConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.LastError != nil {
		if err := s.LastError.Validate(); err != nil {
			return err
		}
	}
	if s.Metadata != nil {
		for _, item := range s.Metadata {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ProcessProtectedOriginalResponseBodyDataChunkConfiguration struct {
	// BY_HEADING 下必填且范围为 1 至 6。小于等于此级数的标题均作为边界；更深标题保留在正文，超长节按段落或句子回退，无标题文档退化为智能切分。其他策略忽略，由后端按策略校验。
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// 1 至 6000 字符，沿用 EB 的字符长度口径，不是 Token 数；省略使用服务端默认值。
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// 仅 BY_LENGTH 生效，单位为字符，缺省为 0；有效值须大于等于 0 且小于有效 maxChunkSize，重叠后仍不超过最大分块长度。其他策略忽略，由后端按策略校验。
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// 切分前的文本预处理规则。
	PreprocessRules *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// BY_SEPARATOR 下必填且非空，按字面字符串整体匹配，不使用正则；其他策略忽略。
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// 返回已保存的分块策略。AUTO 为自动分块，BY_SEPARATOR 为分隔符分块；BY_LENGTH 和 BY_HEADING 仅为历史配置兼容返回，新建或更新配置时一期仅接受 AUTO 和 BY_SEPARATOR。
	//
	// This parameter is required.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s ProcessProtectedOriginalResponseBodyDataChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ProcessProtectedOriginalResponseBodyDataChunkConfiguration) GoString() string {
	return s.String()
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) GetPreprocessRules() *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) SetHeadingLevel(v int32) *ProcessProtectedOriginalResponseBodyDataChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) SetMaxChunkSize(v int32) *ProcessProtectedOriginalResponseBodyDataChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) SetOverlapSize(v int32) *ProcessProtectedOriginalResponseBodyDataChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) SetPreprocessRules(v *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) *ProcessProtectedOriginalResponseBodyDataChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) SetSeparator(v string) *ProcessProtectedOriginalResponseBodyDataChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) SetStrategy(v string) *ProcessProtectedOriginalResponseBodyDataChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules struct {
	// 是否在解析时删除 URL 和邮箱地址。
	//
	// example:
	//
	// false
	RemoveUrlsAndEmails *bool `json:"removeUrlsAndEmails,omitempty" xml:"removeUrlsAndEmails,omitempty"`
	// 是否将连续空格、换行、制表符替换为单个空格。
	//
	// example:
	//
	// true
	ReplaceConsecutiveWhitespace *bool `json:"replaceConsecutiveWhitespace,omitempty" xml:"replaceConsecutiveWhitespace,omitempty"`
}

func (s ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type ProcessProtectedOriginalResponseBodyDataLastError struct {
	// 稳定的产品错误码；不返回内部任务标识、堆栈或存储地址。
	//
	// example:
	//
	// ProcessingFailed
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// 可向用户展示的脱敏错误摘要。
	//
	// example:
	//
	// 文件解析失败。
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
}

func (s ProcessProtectedOriginalResponseBodyDataLastError) String() string {
	return dara.Prettify(s)
}

func (s ProcessProtectedOriginalResponseBodyDataLastError) GoString() string {
	return s.String()
}

func (s *ProcessProtectedOriginalResponseBodyDataLastError) GetCode() *string {
	return s.Code
}

func (s *ProcessProtectedOriginalResponseBodyDataLastError) GetMessage() *string {
	return s.Message
}

func (s *ProcessProtectedOriginalResponseBodyDataLastError) SetCode(v string) *ProcessProtectedOriginalResponseBodyDataLastError {
	s.Code = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataLastError) SetMessage(v string) *ProcessProtectedOriginalResponseBodyDataLastError {
	s.Message = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataLastError) Validate() error {
	return dara.Validate(s)
}

type ProcessProtectedOriginalResponseBodyDataMetadata struct {
	// metadataSchema 中声明的字段名；同一请求中不得重复。固定值及系统变量字段由服务端生成，不接受客户覆盖。
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// 按 schema 类型解析的字符串。上传时省略或空值表示未赋值，由 schema 填充；UpdateAsset 中省略、null 或空串表示删除该 key，未提交的 key 保持不变。DATETIME 接受 ISO 8601 含时区、yyyy-MM-dd HH:mm:ss 或 yyyy-MM-dd。
	//
	// example:
	//
	// engineering
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s ProcessProtectedOriginalResponseBodyDataMetadata) String() string {
	return dara.Prettify(s)
}

func (s ProcessProtectedOriginalResponseBodyDataMetadata) GoString() string {
	return s.String()
}

func (s *ProcessProtectedOriginalResponseBodyDataMetadata) GetKey() *string {
	return s.Key
}

func (s *ProcessProtectedOriginalResponseBodyDataMetadata) GetValue() *string {
	return s.Value
}

func (s *ProcessProtectedOriginalResponseBodyDataMetadata) SetKey(v string) *ProcessProtectedOriginalResponseBodyDataMetadata {
	s.Key = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataMetadata) SetValue(v string) *ProcessProtectedOriginalResponseBodyDataMetadata {
	s.Value = &v
	return s
}

func (s *ProcessProtectedOriginalResponseBodyDataMetadata) Validate() error {
	return dara.Validate(s)
}
