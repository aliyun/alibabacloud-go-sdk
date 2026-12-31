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
	// Creates or reuses an asset upload session. The file cannot be empty. In a standard platform library, the maximum size of a document, including embedded images, is 150 MiB. The maximum size of a standalone uploaded image, audio, or video is 1 GiB.
	//
	// This parameter is required.
	Body *BeginAssetUploadRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// Optional. If provided, it must be a non-blank string with a maximum length of 128 characters. It is idempotent only for the token saved by the most recent Begin operation for this asset. Subsequent Begin operations, including requests that omit the clientToken, replace the most recent request token. When a match occurs, the same canonicalized request must be used, including the sourceETag. Otherwise, an idempotency conflict is returned. If not provided, it is processed as a new upload intent, and idempotency across request retries is not guaranteed. If the assetId is also not specified, a new asset is created for each request. This is independent of source version deduplication. When an old token replaced by a subsequent Begin operation arrives again, it is processed as a new intent. To overwrite an existing asset, overwrite must be set to true. The current session can be reused according to the sourceETag rules when a stable assetId is specified.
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
	// The optional stable asset identifier, restricted to the current tenant, workspace, and knowledge base. If the assetId is not specified but the clientToken is provided, it is stably derived based on the full resource scope and the clientToken. If neither is provided, a new asset is created for each request. When specifying an existing asset and starting a new session, overwrite must be set to true. Source version deduplication also requires a stable assetId and overwrite set to true.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The chunking policy snapshot that takes effect only for the current asset content. If omitted, the default configurations of the knowledge base are used. The maxChunkSize is measured in characters, ranging from 1 to 6,000. In the first phase, only AUTO and BY_SEPARATOR are supported. For other limits, see KnowledgeBaseChunkConfigurationInput.
	//
	// example:
	//
	// {"strategy":"AUTO","maxChunkSize":1000}
	ChunkConfiguration *BeginAssetUploadRequestBodyChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The optional MIME type of the original file. If omitted, the platform infers it based on the fileName. The valid type is returned through the response contentType and signed headers. The Content-Type must be carried as-is during upload. CompleteAssetUpload then verifies it against the OSS object.
	//
	// example:
	//
	// application/pdf
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// The file name of the original file, with a maximum length of 255 characters. It must not contain OSS paths controlled by the client.
	//
	// This parameter is required.
	//
	// example:
	//
	// guide.pdf
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The asset-level metadata key-value pairs. Only fields declared in the metadataSchema are allowed. The value is represented as a string and validated according to the field type. If the value is omitted, null, or an empty string, it is considered not provided and is automatically populated with fixed values or system variables in the schema. Explicit client overrides of fixed value or system variable fields are rejected by the backend.
	//
	// example:
	//
	// [{"key":"category","value":"manual"}]
	Metadata []*BeginAssetUploadRequestBodyMetadata `json:"metadata,omitempty" xml:"metadata,omitempty" type:"Repeated"`
	// Specifies whether to overwrite an existing asset. Default value: false. A value of true authorizes overwriting the same assetId but does not force re-importing. If the sourceETag deduplication conditions are met, the current session is reused. Otherwise, a new upload session and processing generation are created. The old published results remain available until the new results are successfully processed. The OSS objects of the old session are not overwritten in place.
	//
	// example:
	//
	// false
	Overwrite *bool `json:"overwrite,omitempty" xml:"overwrite,omitempty"`
	// The optional opaque version tag of the upstream source, with a maximum length of 1,024 characters. If not null, it must not be an empty string or contain only whitespace, which is validated by the backend. For OSS sources, use the source object ETag. For Lark sources, you can use the millisecond update time string. It is only used for source version equality checks, not compared with the target OSS object ETag, and not used for version sorting. The current session can be reused when a stable assetId is specified, overwrite is set to true, and the source identity, version, import parameters, and valid processing configurations remain unchanged. Providing the clientToken does not affect this rule. If explicitly provided and matching the most recent clientToken, the full canonicalized request must still be identical. Source version deduplication is not enabled when the sourceETag is not provided.
	//
	// example:
	//
	// source-etag-v1
	SourceETag *string `json:"sourceETag,omitempty" xml:"sourceETag,omitempty"`
	// The optional last modification time of the upstream source system in epoch milliseconds. It is declared by the client and not verified by the system. It is used for the SOURCE_MODIFIED_TIME system variable. If not provided, the variable is empty. It is maintained by the system during event stream import.
	//
	// example:
	//
	// 1788000000000
	SourceModifiedTime *int64 `json:"sourceModifiedTime,omitempty" xml:"sourceModifiedTime,omitempty"`
	// The optional upstream source of the original file, with a maximum length of 1,024 characters. It is declared by the client and not verified by the system. It is used for the SOURCE_URI system variable. If not provided, the variable is empty. It is maintained by the system during event stream import.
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
	// Required for BY_HEADING, with a range of 1 to 6. Headings at or below this level are used as boundaries. Deeper headings are kept in the body text. Overlong sections fall back to paragraphs or sentences. Documents without headings fall back to intelligent chunking. Ignored for other strategies and validated by the backend according to the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// Ranges from 1 to 6,000 characters. It follows the character length metric of EB and is not the token count. If omitted, the server default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// Takes effect only for BY_LENGTH. The unit is characters, and the default value is 0. The valid value must be greater than or equal to 0 and less than the valid maxChunkSize. The length after overlapping must not exceed the maximum chunk size. Ignored for other strategies and validated by the backend according to the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules before chunking.
	PreprocessRules *BeginAssetUploadRequestBodyChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// Required and non-empty for BY_SEPARATOR. It matches the literal string as a whole without using regular expressions. Ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// The saved chunking strategy. AUTO indicates automatic chunking, and BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for historical configuration compatibility. In the first phase, only AUTO and BY_SEPARATOR are accepted when creating or updating configurations.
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
	// Specifies whether to remove URLs and email addresses during parsing.
	//
	// example:
	//
	// false
	RemoveUrlsAndEmails *bool `json:"removeUrlsAndEmails,omitempty" xml:"removeUrlsAndEmails,omitempty"`
	// Specifies whether to replace consecutive spaces, line breaks, and tabs with a single space.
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
	// The field name declared in the metadataSchema. It must not be duplicated in the same request. Fixed value and system variable fields are generated by the server and do not accept client overrides.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The string parsed according to the schema type. If omitted or empty during upload, it indicates no value is assigned and is populated by the schema. In UpdateAsset, an omitted, null, or empty string indicates the deletion of the key, and unsubmitted keys remain unchanged. DATETIME accepts ISO 8601 with time zone, yyyy-MM-dd HH:mm:ss, or yyyy-MM-dd.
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
