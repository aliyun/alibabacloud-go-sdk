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
	// 新建资产或为已有资产申请上传地址。
	//
	// This parameter is required.
	Body *BeginAssetUploadRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// 可选的幂等标识，最长 128 个字符，不能仅包含空白。仅对该资产最近一次上传请求有效。以相同标识重试时，请保持所有参数一致，否则返回 409。再次发起上传会替换前一次标识。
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
	// 资产标识。省略时自动生成。如果同时省略 clientToken，每次请求都将创建新资产。覆盖上传时请指定已有资产的 ID。
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// 智能模式下请省略。自定义模式可设置本次上传的文档分块策略。支持 AUTO 和 BY_SEPARATOR。maxChunkSize 为 1 至 6000 个字符。省略时使用知识库默认配置。
	//
	// example:
	//
	// {"strategy":"AUTO","maxChunkSize":1000}
	ChunkConfiguration *BeginAssetUploadRequestBodyChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// 原件 MIME 类型，省略时根据 fileName 推断。PUT 请求须原样携带响应 headers 中的 Content-Type。
	//
	// example:
	//
	// application/pdf
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// 原件文件名，最长 255 个字符，不得携带路径。新增和覆盖时，文件类型必须在知识库允许的上传范围内。多模态库的允许类型可通过 GetKnowledgeBase 返回的 multimodal.assetTypes 查看。图片支持 png、jpg、jpeg，音频支持 mp3、wav、m4a，视频支持 mp4、mov、webm。文档内嵌图片不受独立图片上传限制。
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
	// 是否允许覆盖同一 assetId 的资产，默认为 false。设置为 true 时，若满足 sourceETag 的复用条件，则复用上传会话。
	//
	// example:
	//
	// false
	Overwrite *bool `json:"overwrite,omitempty" xml:"overwrite,omitempty"`
	// 来源文件的版本标识，如源对象的 ETag，最长 1024 个字符，不能为空或仅包含空白。指定 assetId 和 overwrite=true 时，如果来源、版本、导入参数及处理配置均未改变，可复用当前有效会话。省略该字段则不按来源版本去重。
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
	// 当前资产的标签，最多 64 个，每个为 1 至 128 个字符。重复标签会去重。覆盖上传时省略则保留已发布的标签。
	//
	// example:
	//
	// ["设备维护"]
	Tags []*string `json:"tags,omitempty" xml:"tags,omitempty" type:"Repeated"`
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

func (s *BeginAssetUploadRequestBody) GetTags() []*string {
	return s.Tags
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

func (s *BeginAssetUploadRequestBody) SetTags(v []*string) *BeginAssetUploadRequestBody {
	s.Tags = v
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
	// 仅 BY_HEADING 生效。标题层级为 1 至 6，层级数字小于或等于该值的标题作为分块边界。
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// 分块的最大字符数，取值为 1 至 6000。
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// 仅 BY_LENGTH 生效。相邻分块的重叠字符数，取值大于等于 0 且小于 maxChunkSize，默认为 0。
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
	// 分块策略。AUTO 表示自动分块，BY_SEPARATOR 表示按分隔符分块。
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
