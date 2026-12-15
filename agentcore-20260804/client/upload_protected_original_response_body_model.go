// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadProtectedOriginalResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UploadProtectedOriginalResponseBody
	GetCode() *string
	SetData(v *UploadProtectedOriginalResponseBodyData) *UploadProtectedOriginalResponseBody
	GetData() *UploadProtectedOriginalResponseBodyData
	SetHttpStatusCode(v int32) *UploadProtectedOriginalResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UploadProtectedOriginalResponseBody
	GetMessage() *string
	SetRequestId(v string) *UploadProtectedOriginalResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UploadProtectedOriginalResponseBody
	GetSuccess() *bool
}

type UploadProtectedOriginalResponseBody struct {
	// 请求成功时返回 SUCCESS，失败时返回对应的错误码。
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// 已登记的原件及当前加工状态。ORIGINAL_STORED 表示已保存原件但未发布加工结果。
	Data *UploadProtectedOriginalResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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
	// 请求成功时返回 true。上传成功后，请调用 ProcessProtectedOriginal 提交加工任务。
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s UploadProtectedOriginalResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalResponseBody) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalResponseBody) GetCode() *string {
	return s.Code
}

func (s *UploadProtectedOriginalResponseBody) GetData() *UploadProtectedOriginalResponseBodyData {
	return s.Data
}

func (s *UploadProtectedOriginalResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UploadProtectedOriginalResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UploadProtectedOriginalResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UploadProtectedOriginalResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UploadProtectedOriginalResponseBody) SetCode(v string) *UploadProtectedOriginalResponseBody {
	s.Code = &v
	return s
}

func (s *UploadProtectedOriginalResponseBody) SetData(v *UploadProtectedOriginalResponseBodyData) *UploadProtectedOriginalResponseBody {
	s.Data = v
	return s
}

func (s *UploadProtectedOriginalResponseBody) SetHttpStatusCode(v int32) *UploadProtectedOriginalResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UploadProtectedOriginalResponseBody) SetMessage(v string) *UploadProtectedOriginalResponseBody {
	s.Message = &v
	return s
}

func (s *UploadProtectedOriginalResponseBody) SetRequestId(v string) *UploadProtectedOriginalResponseBody {
	s.RequestId = &v
	return s
}

func (s *UploadProtectedOriginalResponseBody) SetSuccess(v bool) *UploadProtectedOriginalResponseBody {
	s.Success = &v
	return s
}

func (s *UploadProtectedOriginalResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UploadProtectedOriginalResponseBodyData struct {
	// 资产的稳定 ID。新建时可指定；未指定 assetId 但提供 clientToken 时由平台按资源范围和 clientToken 稳定派生，两者均未提供时每次请求创建新资产。overwrite=true 可以为同一资产登记新的上传会话，新结果发布前继续使用旧发布版本。
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// 本次资产处理使用的有效分块配置。上传显式配置优先于知识库默认值；后续知识库配置修改不改变该快照。
	ChunkConfiguration *UploadProtectedOriginalResponseBodyDataChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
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
	LastError *UploadProtectedOriginalResponseBodyDataLastError `json:"lastError,omitempty" xml:"lastError,omitempty" type:"Struct"`
	// 已生效的完整元数据键值列表，含常量和系统变量结果；涉及检索投影的补丁在新结果发布前不覆盖旧生效值。
	//
	// example:
	//
	// [{"key":"department","value":"engineering"}]
	Metadata []*UploadProtectedOriginalResponseBodyDataMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Repeated"`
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

func (s UploadProtectedOriginalResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalResponseBodyData) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *UploadProtectedOriginalResponseBodyData) GetChunkConfiguration() *UploadProtectedOriginalResponseBodyDataChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *UploadProtectedOriginalResponseBodyData) GetChunkCount() *int32 {
	return s.ChunkCount
}

func (s *UploadProtectedOriginalResponseBodyData) GetContentType() *string {
	return s.ContentType
}

func (s *UploadProtectedOriginalResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *UploadProtectedOriginalResponseBodyData) GetEnabled() *bool {
	return s.Enabled
}

func (s *UploadProtectedOriginalResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *UploadProtectedOriginalResponseBodyData) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *UploadProtectedOriginalResponseBodyData) GetLastError() *UploadProtectedOriginalResponseBodyDataLastError {
	return s.LastError
}

func (s *UploadProtectedOriginalResponseBodyData) GetMetadata() []*UploadProtectedOriginalResponseBodyDataMetadata {
	return s.Metadata
}

func (s *UploadProtectedOriginalResponseBodyData) GetName() *string {
	return s.Name
}

func (s *UploadProtectedOriginalResponseBodyData) GetPublishedResultAvailable() *bool {
	return s.PublishedResultAvailable
}

func (s *UploadProtectedOriginalResponseBodyData) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *UploadProtectedOriginalResponseBodyData) GetSourceModifiedTime() *int64 {
	return s.SourceModifiedTime
}

func (s *UploadProtectedOriginalResponseBodyData) GetSourceType() *string {
	return s.SourceType
}

func (s *UploadProtectedOriginalResponseBodyData) GetSourceUri() *string {
	return s.SourceUri
}

func (s *UploadProtectedOriginalResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *UploadProtectedOriginalResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *UploadProtectedOriginalResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *UploadProtectedOriginalResponseBodyData) SetAssetId(v string) *UploadProtectedOriginalResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetChunkConfiguration(v *UploadProtectedOriginalResponseBodyDataChunkConfiguration) *UploadProtectedOriginalResponseBodyData {
	s.ChunkConfiguration = v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetChunkCount(v int32) *UploadProtectedOriginalResponseBodyData {
	s.ChunkCount = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetContentType(v string) *UploadProtectedOriginalResponseBodyData {
	s.ContentType = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetCreatedAt(v string) *UploadProtectedOriginalResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetEnabled(v bool) *UploadProtectedOriginalResponseBodyData {
	s.Enabled = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetFileName(v string) *UploadProtectedOriginalResponseBodyData {
	s.FileName = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetKnowledgeBaseId(v string) *UploadProtectedOriginalResponseBodyData {
	s.KnowledgeBaseId = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetLastError(v *UploadProtectedOriginalResponseBodyDataLastError) *UploadProtectedOriginalResponseBodyData {
	s.LastError = v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetMetadata(v []*UploadProtectedOriginalResponseBodyDataMetadata) *UploadProtectedOriginalResponseBodyData {
	s.Metadata = v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetName(v string) *UploadProtectedOriginalResponseBodyData {
	s.Name = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetPublishedResultAvailable(v bool) *UploadProtectedOriginalResponseBodyData {
	s.PublishedResultAvailable = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetSizeBytes(v int64) *UploadProtectedOriginalResponseBodyData {
	s.SizeBytes = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetSourceModifiedTime(v int64) *UploadProtectedOriginalResponseBodyData {
	s.SourceModifiedTime = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetSourceType(v string) *UploadProtectedOriginalResponseBodyData {
	s.SourceType = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetSourceUri(v string) *UploadProtectedOriginalResponseBodyData {
	s.SourceUri = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetStatus(v string) *UploadProtectedOriginalResponseBodyData {
	s.Status = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetUpdatedAt(v string) *UploadProtectedOriginalResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) SetWorkspaceId(v string) *UploadProtectedOriginalResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyData) Validate() error {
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

type UploadProtectedOriginalResponseBodyDataChunkConfiguration struct {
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
	PreprocessRules *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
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

func (s UploadProtectedOriginalResponseBodyDataChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalResponseBodyDataChunkConfiguration) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) GetPreprocessRules() *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) SetHeadingLevel(v int32) *UploadProtectedOriginalResponseBodyDataChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) SetMaxChunkSize(v int32) *UploadProtectedOriginalResponseBodyDataChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) SetOverlapSize(v int32) *UploadProtectedOriginalResponseBodyDataChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) SetPreprocessRules(v *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) *UploadProtectedOriginalResponseBodyDataChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) SetSeparator(v string) *UploadProtectedOriginalResponseBodyDataChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) SetStrategy(v string) *UploadProtectedOriginalResponseBodyDataChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules struct {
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

func (s UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type UploadProtectedOriginalResponseBodyDataLastError struct {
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

func (s UploadProtectedOriginalResponseBodyDataLastError) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalResponseBodyDataLastError) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalResponseBodyDataLastError) GetCode() *string {
	return s.Code
}

func (s *UploadProtectedOriginalResponseBodyDataLastError) GetMessage() *string {
	return s.Message
}

func (s *UploadProtectedOriginalResponseBodyDataLastError) SetCode(v string) *UploadProtectedOriginalResponseBodyDataLastError {
	s.Code = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataLastError) SetMessage(v string) *UploadProtectedOriginalResponseBodyDataLastError {
	s.Message = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataLastError) Validate() error {
	return dara.Validate(s)
}

type UploadProtectedOriginalResponseBodyDataMetadata struct {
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

func (s UploadProtectedOriginalResponseBodyDataMetadata) String() string {
	return dara.Prettify(s)
}

func (s UploadProtectedOriginalResponseBodyDataMetadata) GoString() string {
	return s.String()
}

func (s *UploadProtectedOriginalResponseBodyDataMetadata) GetKey() *string {
	return s.Key
}

func (s *UploadProtectedOriginalResponseBodyDataMetadata) GetValue() *string {
	return s.Value
}

func (s *UploadProtectedOriginalResponseBodyDataMetadata) SetKey(v string) *UploadProtectedOriginalResponseBodyDataMetadata {
	s.Key = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataMetadata) SetValue(v string) *UploadProtectedOriginalResponseBodyDataMetadata {
	s.Value = &v
	return s
}

func (s *UploadProtectedOriginalResponseBodyDataMetadata) Validate() error {
	return dara.Validate(s)
}
