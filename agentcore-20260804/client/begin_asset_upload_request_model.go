// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBeginAssetUploadRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *BeginAssetUploadRequestBody) *BeginAssetUploadRequest
	GetBody() *BeginAssetUploadRequestBody
	SetClientToken(v string) *BeginAssetUploadRequest
	GetClientToken() *string
}

type BeginAssetUploadRequest struct {
	// 登记新资产，或为指定资产创建、复用上传会话。覆盖授权、最近 token 幂等检查、来源版本去重与加工代次分配由管控层原子完成。
	//
	// This parameter is required.
	Body *BeginAssetUploadRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// 可选。提供时须为非空白字符串，最长 128 个字符；仅对该资产最近一次 Begin 保存的 token 幂等，后续 Begin（包括省略 clientToken 的请求）会替换最近请求标识。命中时必须使用相同规范化请求，包括 sourceETag，否则返回幂等冲突。未提供时按新的上传意图处理，不保证跨请求重试幂等；同时未指定 assetId 时每次请求创建新资产。与来源版本去重独立：被后续 Begin 替换的旧 token 再次到来时按新意图处理；覆盖已有资产仍须 overwrite=true，并可在指定稳定 assetId 时按 sourceETag 规则复用当前会话。
	//
	// example:
	//
	// asset-upload-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s BeginAssetUploadRequest) String() string {
	return dara.Prettify(s)
}

func (s BeginAssetUploadRequest) GoString() string {
	return s.String()
}

func (s *BeginAssetUploadRequest) GetBody() *BeginAssetUploadRequestBody {
	return s.Body
}

func (s *BeginAssetUploadRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *BeginAssetUploadRequest) SetBody(v *BeginAssetUploadRequestBody) *BeginAssetUploadRequest {
	s.Body = v
	return s
}

func (s *BeginAssetUploadRequest) SetClientToken(v string) *BeginAssetUploadRequest {
	s.ClientToken = &v
	return s
}

func (s *BeginAssetUploadRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BeginAssetUploadRequestBody struct {
	// 可选的稳定资产标识，限定在当前租户、工作空间和知识库内。未指定 assetId 但提供 clientToken 时，按完整资源范围和 clientToken 稳定派生；两者均未提供时，每次请求创建新资产。指定已有资产且开始新会话时必须设置 overwrite=true；来源版本去重也要求指定稳定 assetId 和 overwrite=true。
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// 仅对本次资产内容生效的分块策略快照；省略时使用知识库默认配置。maxChunkSize 以字符计，范围 1 至 6000，一期仅支持 AUTO 和 BY_SEPARATOR，其他限制见 KnowledgeBaseChunkConfigurationInput。
	//
	// example:
	//
	// {"strategy":"AUTO","maxChunkSize":1000}
	ChunkConfiguration *BeginAssetUploadRequestBodyChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// 可选的原件 MIME 类型；省略时平台根据 fileName 推导。有效类型通过响应 contentType 和签名 headers 返回，上传时必须原样携带 Content-Type；CompleteAssetUpload 再与 OSS 对象核验。
	//
	// example:
	//
	// application/pdf
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// 原件文件名，最长 255 个字符；不得包含由客户端控制的 OSS 路径。
	//
	// This parameter is required.
	//
	// example:
	//
	// guide.pdf
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// 资产级元数据键值对，仅允许 metadataSchema 声明的字段，value 使用字符串表示并按字段类型校验。value 省略、为 null 或空字符串时视为未提供，按 schema 中的固定值或系统变量自动填充；客户端显式覆盖固定值或系统变量字段时由后端拒绝。
	//
	// example:
	//
	// [{"key":"category","value":"manual"}]
	Metadata []*BeginAssetUploadRequestBodyMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Repeated"`
	// 默认 false。true 授权覆盖同一 assetId，但不强制重新导入；满足 sourceETag 去重条件时复用当前会话，否则创建新的上传会话和加工代次。旧发布结果在新结果处理成功前保持可用，不会原地覆盖旧会话的 OSS 对象。
	//
	// example:
	//
	// false
	Overwrite *bool `json:"overwrite,omitempty" xml:"overwrite,omitempty"`
	// 可选的上游来源不透明版本标记，最长 1024 个字符；非 null 时不得为空字符串或仅包含空白，由后端校验。OSS 来源使用源对象 ETag，飞书来源可使用毫秒更新时间字符串。仅用于来源版本相等判断，不与目标 OSS 对象 ETag 比较，也不用于版本排序。指定稳定 assetId、overwrite=true 且来源身份及版本、导入参数和有效处理配置均未变化时可复用当前会话，是否提供 clientToken 不影响此规则；显式提供且命中最近 clientToken 时仍要求完整规范化请求相同。未提供 sourceETag 时不启用来源版本去重。
	//
	// example:
	//
	// source-etag-v1
	SourceETag *string `json:"sourceETag,omitempty" xml:"sourceETag,omitempty"`
	// 可选的上游源系统最后修改时间，epoch 毫秒，由客户声明、系统不核实；用于 SOURCE_MODIFIED_TIME 系统变量，不传时该变量为空，事件流导入时由系统维护。
	//
	// example:
	//
	// 1788000000000
	SourceModifiedTime *int64 `json:"sourceModifiedTime,omitempty" xml:"sourceModifiedTime,omitempty"`
	// 可选的上游原件出处，最长 1024 个字符，由客户声明、系统不核实；用于 SOURCE_URI 系统变量，不传时该变量为空，事件流导入时由系统维护。
	//
	// example:
	//
	// oss://my-bucket/docs/guide.pdf
	SourceUri *string `json:"sourceUri,omitempty" xml:"sourceUri,omitempty"`
}

func (s BeginAssetUploadRequestBody) String() string {
	return dara.Prettify(s)
}

func (s BeginAssetUploadRequestBody) GoString() string {
	return s.String()
}

func (s *BeginAssetUploadRequestBody) GetAssetId() *string {
	return s.AssetId
}

func (s *BeginAssetUploadRequestBody) GetChunkConfiguration() *BeginAssetUploadRequestBodyChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *BeginAssetUploadRequestBody) GetContentType() *string {
	return s.ContentType
}

func (s *BeginAssetUploadRequestBody) GetFileName() *string {
	return s.FileName
}

func (s *BeginAssetUploadRequestBody) GetMetadata() []*BeginAssetUploadRequestBodyMetadata {
	return s.Metadata
}

func (s *BeginAssetUploadRequestBody) GetOverwrite() *bool {
	return s.Overwrite
}

func (s *BeginAssetUploadRequestBody) GetSourceETag() *string {
	return s.SourceETag
}

func (s *BeginAssetUploadRequestBody) GetSourceModifiedTime() *int64 {
	return s.SourceModifiedTime
}

func (s *BeginAssetUploadRequestBody) GetSourceUri() *string {
	return s.SourceUri
}

func (s *BeginAssetUploadRequestBody) SetAssetId(v string) *BeginAssetUploadRequestBody {
	s.AssetId = &v
	return s
}

func (s *BeginAssetUploadRequestBody) SetChunkConfiguration(v *BeginAssetUploadRequestBodyChunkConfiguration) *BeginAssetUploadRequestBody {
	s.ChunkConfiguration = v
	return s
}

func (s *BeginAssetUploadRequestBody) SetContentType(v string) *BeginAssetUploadRequestBody {
	s.ContentType = &v
	return s
}

func (s *BeginAssetUploadRequestBody) SetFileName(v string) *BeginAssetUploadRequestBody {
	s.FileName = &v
	return s
}

func (s *BeginAssetUploadRequestBody) SetMetadata(v []*BeginAssetUploadRequestBodyMetadata) *BeginAssetUploadRequestBody {
	s.Metadata = v
	return s
}

func (s *BeginAssetUploadRequestBody) SetOverwrite(v bool) *BeginAssetUploadRequestBody {
	s.Overwrite = &v
	return s
}

func (s *BeginAssetUploadRequestBody) SetSourceETag(v string) *BeginAssetUploadRequestBody {
	s.SourceETag = &v
	return s
}

func (s *BeginAssetUploadRequestBody) SetSourceModifiedTime(v int64) *BeginAssetUploadRequestBody {
	s.SourceModifiedTime = &v
	return s
}

func (s *BeginAssetUploadRequestBody) SetSourceUri(v string) *BeginAssetUploadRequestBody {
	s.SourceUri = &v
	return s
}

func (s *BeginAssetUploadRequestBody) Validate() error {
	if s.ChunkConfiguration != nil {
		if err := s.ChunkConfiguration.Validate(); err != nil {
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

type BeginAssetUploadRequestBodyChunkConfiguration struct {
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
	PreprocessRules *BeginAssetUploadRequestBodyChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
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

func (s BeginAssetUploadRequestBodyChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s BeginAssetUploadRequestBodyChunkConfiguration) GoString() string {
	return s.String()
}

func (s *BeginAssetUploadRequestBodyChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *BeginAssetUploadRequestBodyChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *BeginAssetUploadRequestBodyChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *BeginAssetUploadRequestBodyChunkConfiguration) GetPreprocessRules() *BeginAssetUploadRequestBodyChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *BeginAssetUploadRequestBodyChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *BeginAssetUploadRequestBodyChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *BeginAssetUploadRequestBodyChunkConfiguration) SetHeadingLevel(v int32) *BeginAssetUploadRequestBodyChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *BeginAssetUploadRequestBodyChunkConfiguration) SetMaxChunkSize(v int32) *BeginAssetUploadRequestBodyChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *BeginAssetUploadRequestBodyChunkConfiguration) SetOverlapSize(v int32) *BeginAssetUploadRequestBodyChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *BeginAssetUploadRequestBodyChunkConfiguration) SetPreprocessRules(v *BeginAssetUploadRequestBodyChunkConfigurationPreprocessRules) *BeginAssetUploadRequestBodyChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *BeginAssetUploadRequestBodyChunkConfiguration) SetSeparator(v string) *BeginAssetUploadRequestBodyChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *BeginAssetUploadRequestBodyChunkConfiguration) SetStrategy(v string) *BeginAssetUploadRequestBodyChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *BeginAssetUploadRequestBodyChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BeginAssetUploadRequestBodyChunkConfigurationPreprocessRules struct {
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

func (s BeginAssetUploadRequestBodyChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s BeginAssetUploadRequestBodyChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *BeginAssetUploadRequestBodyChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *BeginAssetUploadRequestBodyChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *BeginAssetUploadRequestBodyChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *BeginAssetUploadRequestBodyChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *BeginAssetUploadRequestBodyChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *BeginAssetUploadRequestBodyChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *BeginAssetUploadRequestBodyChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type BeginAssetUploadRequestBodyMetadata struct {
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

func (s BeginAssetUploadRequestBodyMetadata) String() string {
	return dara.Prettify(s)
}

func (s BeginAssetUploadRequestBodyMetadata) GoString() string {
	return s.String()
}

func (s *BeginAssetUploadRequestBodyMetadata) GetKey() *string {
	return s.Key
}

func (s *BeginAssetUploadRequestBodyMetadata) GetValue() *string {
	return s.Value
}

func (s *BeginAssetUploadRequestBodyMetadata) SetKey(v string) *BeginAssetUploadRequestBodyMetadata {
	s.Key = &v
	return s
}

func (s *BeginAssetUploadRequestBodyMetadata) SetValue(v string) *BeginAssetUploadRequestBodyMetadata {
	s.Value = &v
	return s
}

func (s *BeginAssetUploadRequestBodyMetadata) Validate() error {
	return dara.Validate(s)
}
