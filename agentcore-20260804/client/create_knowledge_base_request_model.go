// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateKnowledgeBaseRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *CreateKnowledgeBaseRequestBody) *CreateKnowledgeBaseRequest
	GetBody() *CreateKnowledgeBaseRequestBody
	SetClientToken(v string) *CreateKnowledgeBaseRequest
	GetClientToken() *string
}

type CreateKnowledgeBaseRequest struct {
	// The request parameters for creating a knowledge base.
	//
	// This parameter is required.
	Body *CreateKnowledgeBaseRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// The optional idempotency token for the creation request. If provided, it must be a non-blank string with a maximum length of 128 characters. Within the same workspace, the same token and identical request return the original result, while a different request returns IdempotencyConflict. If not provided, each call is processed as a new request, and idempotency across request retries is not guaranteed. Creation with the same name is still subject to the name uniqueness constraint.
	//
	// example:
	//
	// kb-create-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s CreateKnowledgeBaseRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequest) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequest) GetBody() *CreateKnowledgeBaseRequestBody {
	return s.Body
}

func (s *CreateKnowledgeBaseRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateKnowledgeBaseRequest) SetBody(v *CreateKnowledgeBaseRequestBody) *CreateKnowledgeBaseRequest {
	s.Body = v
	return s
}

func (s *CreateKnowledgeBaseRequest) SetClientToken(v string) *CreateKnowledgeBaseRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateKnowledgeBaseRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeBaseRequestBody struct {
	// Deprecated
	//
	// The valid configuration with parsed default values. This configuration affects only subsequently newly uploaded or explicitly reprocessed assets.
	ChunkConfiguration *CreateKnowledgeBaseRequestBodyChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// Specifies the configuration mode of the knowledge base. Valid values:
	//
	// - AUTO: The system selects the model, dimensions, chunking, and retrieval strategies. You can specify the multimodal switch, upload type, metadata, and number of returned results.
	//
	// - CUSTOM: You can configure each parameter individually.
	//
	// If omitted, CUSTOM is used. The mode cannot be changed after creation.
	//
	// example:
	//
	// AUTO
	ConfigurationMode *string `json:"configurationMode,omitempty" xml:"configurationMode,omitempty"`
	// The description of the knowledge base.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// Product documentation knowledge base
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Deprecated
	//
	// If omitted, the default model dimension of 1024 is used. text-embedding-v3 supports 64, 128, 256, 512, 768, and 1024. text-embedding-v4 supports 64, 128, 256, 512, 768, 1024, 1536, and 2048. qwen3.7-text-embedding supports 256, 512, 768, 1024, 1536, 2048, and 2560. qwen3.7-text-embedding-flash supports 256, 512, 768, and 1024. The dimension cannot be modified after creation.
	//
	// example:
	//
	// 1024
	EmbeddingDimension *int32 `json:"embeddingDimension,omitempty" xml:"embeddingDimension,omitempty"`
	// Deprecated
	//
	// Only the listed Model Studio Qwen series models are supported. If omitted, the default value is text-embedding-v4. The model cannot be modified after creation. To change the model, you must rebuild the knowledge base.
	//
	// example:
	//
	// text-embedding-v4
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
	// The data encryption configuration. When creating a knowledge base, you can choose no encryption, platform-managed encryption, or customer-managed keys. If the encryption parameter is omitted, the default value is NONE, which means KMS encryption is not enabled for the knowledge base. The customer-managed key must belong to the same account and region as the workspace.
	Encryption *CreateKnowledgeBaseRequestBodyEncryption `json:"encryption,omitempty" xml:"encryption,omitempty" type:"Struct"`
	// Declares the metadata fields that can be used by assets. The fields cannot be modified after creation. If omitted, user metadata is not used.
	MetadataSchema []*CreateKnowledgeBaseRequestBodyMetadataSchema `json:"metadataSchema,omitempty" xml:"metadataSchema,omitempty" type:"Repeated"`
	// The multimodal configuration. If multimodal is omitted or enabled is set to false, only document uploads and text queries are supported, and images in documents are ignored. Images, audio, and video can be configured only when enabled is explicitly set to true. When enabled, images in documents are extracted by default, and you can upload documents, images, audio, and video. If assetTypes is omitted or an empty array is passed, all four types are supported. TEXT, IMAGE, AUDIO, and VIDEO queries are not restricted by assetTypes. In intelligent mode, only enabled and assetTypes can be set. In custom mode, you can configure each content type separately by using text, image, audio, and video. The switch, upload types, embedding model, and dimensions cannot be modified after creation.
	Multimodal *CreateKnowledgeBaseRequestBodyMultimodal `json:"multimodal,omitempty" xml:"multimodal,omitempty" type:"Struct"`
	// The name of the knowledge base within the workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// product-docs
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The default search configuration at the knowledge base level. It takes effect when the corresponding parameters are not specified in the search request and can be modified by calling UpdateKnowledgeBase.
	SearchConfiguration *CreateKnowledgeBaseRequestBodySearchConfiguration `json:"searchConfiguration,omitempty" xml:"searchConfiguration,omitempty" type:"Struct"`
}

func (s CreateKnowledgeBaseRequestBody) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestBody) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestBody) GetChunkConfiguration() *CreateKnowledgeBaseRequestBodyChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *CreateKnowledgeBaseRequestBody) GetConfigurationMode() *string {
	return s.ConfigurationMode
}

func (s *CreateKnowledgeBaseRequestBody) GetDescription() *string {
	return s.Description
}

func (s *CreateKnowledgeBaseRequestBody) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *CreateKnowledgeBaseRequestBody) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *CreateKnowledgeBaseRequestBody) GetEncryption() *CreateKnowledgeBaseRequestBodyEncryption {
	return s.Encryption
}

func (s *CreateKnowledgeBaseRequestBody) GetMetadataSchema() []*CreateKnowledgeBaseRequestBodyMetadataSchema {
	return s.MetadataSchema
}

func (s *CreateKnowledgeBaseRequestBody) GetMultimodal() *CreateKnowledgeBaseRequestBodyMultimodal {
	return s.Multimodal
}

func (s *CreateKnowledgeBaseRequestBody) GetName() *string {
	return s.Name
}

func (s *CreateKnowledgeBaseRequestBody) GetSearchConfiguration() *CreateKnowledgeBaseRequestBodySearchConfiguration {
	return s.SearchConfiguration
}

func (s *CreateKnowledgeBaseRequestBody) SetChunkConfiguration(v *CreateKnowledgeBaseRequestBodyChunkConfiguration) *CreateKnowledgeBaseRequestBody {
	s.ChunkConfiguration = v
	return s
}

func (s *CreateKnowledgeBaseRequestBody) SetConfigurationMode(v string) *CreateKnowledgeBaseRequestBody {
	s.ConfigurationMode = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBody) SetDescription(v string) *CreateKnowledgeBaseRequestBody {
	s.Description = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBody) SetEmbeddingDimension(v int32) *CreateKnowledgeBaseRequestBody {
	s.EmbeddingDimension = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBody) SetEmbeddingModel(v string) *CreateKnowledgeBaseRequestBody {
	s.EmbeddingModel = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBody) SetEncryption(v *CreateKnowledgeBaseRequestBodyEncryption) *CreateKnowledgeBaseRequestBody {
	s.Encryption = v
	return s
}

func (s *CreateKnowledgeBaseRequestBody) SetMetadataSchema(v []*CreateKnowledgeBaseRequestBodyMetadataSchema) *CreateKnowledgeBaseRequestBody {
	s.MetadataSchema = v
	return s
}

func (s *CreateKnowledgeBaseRequestBody) SetMultimodal(v *CreateKnowledgeBaseRequestBodyMultimodal) *CreateKnowledgeBaseRequestBody {
	s.Multimodal = v
	return s
}

func (s *CreateKnowledgeBaseRequestBody) SetName(v string) *CreateKnowledgeBaseRequestBody {
	s.Name = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBody) SetSearchConfiguration(v *CreateKnowledgeBaseRequestBodySearchConfiguration) *CreateKnowledgeBaseRequestBody {
	s.SearchConfiguration = v
	return s
}

func (s *CreateKnowledgeBaseRequestBody) Validate() error {
	if s.ChunkConfiguration != nil {
		if err := s.ChunkConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.Encryption != nil {
		if err := s.Encryption.Validate(); err != nil {
			return err
		}
	}
	if s.MetadataSchema != nil {
		for _, item := range s.MetadataSchema {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Multimodal != nil {
		if err := s.Multimodal.Validate(); err != nil {
			return err
		}
	}
	if s.SearchConfiguration != nil {
		if err := s.SearchConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeBaseRequestBodyChunkConfiguration struct {
	// The heading level. This parameter is required when the strategy is BY_HEADING. Valid values: 1 to 6. Headings with a level less than or equal to this value are used as boundaries. Deeper headings are retained in the body text. Overlong sections fall back to paragraph or sentence chunking. Documents without headings fall back to intelligent chunking. This parameter is ignored for other strategies and is validated by the backend based on the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The maximum chunk size. Valid values: 1 to 6000 characters. This parameter uses the character length metric of EB, not the token count. If omitted, the server-side default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// The overlap size in characters. This parameter takes effect only when the strategy is BY_LENGTH. Default value: 0. The valid value must be greater than or equal to 0 and less than the valid maxChunkSize, ensuring that the chunk size does not exceed the maximum limit after overlapping. This parameter is ignored for other strategies and is validated by the backend based on the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules applied before chunking.
	PreprocessRules *CreateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// The separator. This parameter is required and cannot be empty when the strategy is BY_SEPARATOR. It matches the literal string as a whole without using regular expressions. This parameter is ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// The saved chunking strategy. AUTO indicates automatic chunking, and BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for backward compatibility with historical configurations. Only AUTO and BY_SEPARATOR are accepted when creating or updating configurations in the current phase.
	//
	// This parameter is required.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s CreateKnowledgeBaseRequestBodyChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestBodyChunkConfiguration) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfiguration) GetPreprocessRules() *CreateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfiguration) SetHeadingLevel(v int32) *CreateKnowledgeBaseRequestBodyChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfiguration) SetMaxChunkSize(v int32) *CreateKnowledgeBaseRequestBodyChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfiguration) SetOverlapSize(v int32) *CreateKnowledgeBaseRequestBodyChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfiguration) SetPreprocessRules(v *CreateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) *CreateKnowledgeBaseRequestBodyChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfiguration) SetSeparator(v string) *CreateKnowledgeBaseRequestBodyChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfiguration) SetStrategy(v string) *CreateKnowledgeBaseRequestBodyChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules struct {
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

func (s CreateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *CreateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *CreateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type CreateKnowledgeBaseRequestBodyEncryption struct {
	// The ID of the KMS instance. Provide this parameter only when the KMS instance to which the bound key belongs needs to be explicitly located.
	//
	// example:
	//
	// kst-example
	KmsInstanceRef *string `json:"kmsInstanceRef,omitempty" xml:"kmsInstanceRef,omitempty"`
	// Key ID of the customer-managed key. This parameter is required when you select a customer-managed key. The value must be key ID or ARN of an immutable KMS key in the same account and region.
	//
	// example:
	//
	// key-example
	KmsKeyId *string `json:"kmsKeyId,omitempty" xml:"kmsKeyId,omitempty"`
	// The encryption pattern. NONE indicates that resource-level KMS encryption is not enabled and the default configurations of the shared OSS bucket are used. PLATFORM_MANAGED indicates platform-managed encryption. CUSTOMER_MANAGED indicates customer-managed keys. You can pass the key parameter only in the CUSTOMER_MANAGED pattern.
	//
	// example:
	//
	// NONE
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
}

func (s CreateKnowledgeBaseRequestBodyEncryption) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestBodyEncryption) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestBodyEncryption) GetKmsInstanceRef() *string {
	return s.KmsInstanceRef
}

func (s *CreateKnowledgeBaseRequestBodyEncryption) GetKmsKeyId() *string {
	return s.KmsKeyId
}

func (s *CreateKnowledgeBaseRequestBodyEncryption) GetMode() *string {
	return s.Mode
}

func (s *CreateKnowledgeBaseRequestBodyEncryption) SetKmsInstanceRef(v string) *CreateKnowledgeBaseRequestBodyEncryption {
	s.KmsInstanceRef = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyEncryption) SetKmsKeyId(v string) *CreateKnowledgeBaseRequestBodyEncryption {
	s.KmsKeyId = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyEncryption) SetMode(v string) *CreateKnowledgeBaseRequestBodyEncryption {
	s.Mode = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyEncryption) Validate() error {
	return dara.Validate(s)
}

type CreateKnowledgeBaseRequestBodyMetadataSchema struct {
	// The name of the metadata field for the knowledge base within the workspace. It must be unique within the same schema and cannot occupy system-controlled fields.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The type of the field. Valid values: STRING, LONG, DOUBLE, BOOLEAN, or DATETIME. Uploaded and updated string values are parsed by the backend according to this type. Nested objects are not accepted.
	//
	// This parameter is required.
	//
	// example:
	//
	// STRING
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The fixed value or system variable name. The following variables are retained: DOCUMENT_NAME, FILE_TYPE, FILE_SIZE, DOCUMENT_UPLOAD_TIME, SOURCE_TYPE, SOURCE_URI, and SOURCE_MODIFIED_TIME. DOCUMENT_	- refers to the original asset in this operation, and the variable names are retained for EB compatibility.
	//
	// example:
	//
	// engineering
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
	// Specifies the value mode. Valid values:
	//
	// - CONSTANT: Indicates a constant. If the value is not empty, a fixed value is used. If no value is configured, the value is assigned during upload.
	//
	// - SYSTEM_VARIABLE: Indicates that the value is generated by the system and cannot be overwritten by the customer.
	//
	// The mode cannot be modified after the schema is created.
	//
	// This parameter is required.
	//
	// example:
	//
	// CONSTANT
	ValueMode *string `json:"valueMode,omitempty" xml:"valueMode,omitempty"`
}

func (s CreateKnowledgeBaseRequestBodyMetadataSchema) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestBodyMetadataSchema) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestBodyMetadataSchema) GetName() *string {
	return s.Name
}

func (s *CreateKnowledgeBaseRequestBodyMetadataSchema) GetType() *string {
	return s.Type
}

func (s *CreateKnowledgeBaseRequestBodyMetadataSchema) GetValue() *string {
	return s.Value
}

func (s *CreateKnowledgeBaseRequestBodyMetadataSchema) GetValueMode() *string {
	return s.ValueMode
}

func (s *CreateKnowledgeBaseRequestBodyMetadataSchema) SetName(v string) *CreateKnowledgeBaseRequestBodyMetadataSchema {
	s.Name = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMetadataSchema) SetType(v string) *CreateKnowledgeBaseRequestBodyMetadataSchema {
	s.Type = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMetadataSchema) SetValue(v string) *CreateKnowledgeBaseRequestBodyMetadataSchema {
	s.Value = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMetadataSchema) SetValueMode(v string) *CreateKnowledgeBaseRequestBodyMetadataSchema {
	s.ValueMode = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMetadataSchema) Validate() error {
	return dara.Validate(s)
}

type CreateKnowledgeBaseRequestBodyMultimodal struct {
	// The allowed file types for upload. When multimodal is disabled, only DOCUMENT is allowed. When multimodal is enabled and this parameter is omitted or an empty array is passed, all four types (DOCUMENT, IMAGE, AUDIO, and VIDEO) are supported by default. If a non-empty array is passed, only the listed types can be uploaded, and duplicates are not allowed. Pass ["DOCUMENT"] to allow only documents, or ["IMAGE"] to allow only standalone images. When multimodal is enabled and document uploads are allowed, omitting IMAGE does not affect the extraction and retrieval of embedded images in documents. This setting does not restrict query inputs. The response returns the actual allowed upload types.
	//
	// example:
	//
	// ["IMAGE","VIDEO"]
	AssetTypes []*string `json:"assetTypes,omitempty" xml:"assetTypes,omitempty" type:"Repeated"`
	// The audio processing configuration. Settings can be configured only when AUDIO uploads are allowed. After audio transcription, the text embedding model is used. Omit the audio parameter to use the default configurations.
	Audio *CreateKnowledgeBaseRequestBodyMultimodalAudio `json:"audio,omitempty" xml:"audio,omitempty" type:"Struct"`
	// Specifies whether multimodal is enabled. Default value: false. If set to false, only the document body is parsed, and images in the document are not extracted separately. If set to true, the processing and retrieval of document illustrations and standalone media are supported. This parameter cannot be modified after creation.
	//
	// example:
	//
	// false
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The image processing configuration. This configuration applies to both embedded images in documents and standalone images. Omit the image parameter to use the default configurations.
	Image *CreateKnowledgeBaseRequestBodyMultimodalImage `json:"image,omitempty" xml:"image,omitempty" type:"Struct"`
	// The text embedding model, dimensions, and chunking configuration in custom mode. This parameter can be omitted during creation. This field is not returned in intelligent mode.
	Text *CreateKnowledgeBaseRequestBodyMultimodalText `json:"text,omitempty" xml:"text,omitempty" type:"Struct"`
	// The video processing configuration. Settings can be configured only when VIDEO uploads are allowed. Omit the video parameter to use the default configurations.
	Video *CreateKnowledgeBaseRequestBodyMultimodalVideo `json:"video,omitempty" xml:"video,omitempty" type:"Struct"`
}

func (s CreateKnowledgeBaseRequestBodyMultimodal) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestBodyMultimodal) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestBodyMultimodal) GetAssetTypes() []*string {
	return s.AssetTypes
}

func (s *CreateKnowledgeBaseRequestBodyMultimodal) GetAudio() *CreateKnowledgeBaseRequestBodyMultimodalAudio {
	return s.Audio
}

func (s *CreateKnowledgeBaseRequestBodyMultimodal) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateKnowledgeBaseRequestBodyMultimodal) GetImage() *CreateKnowledgeBaseRequestBodyMultimodalImage {
	return s.Image
}

func (s *CreateKnowledgeBaseRequestBodyMultimodal) GetText() *CreateKnowledgeBaseRequestBodyMultimodalText {
	return s.Text
}

func (s *CreateKnowledgeBaseRequestBodyMultimodal) GetVideo() *CreateKnowledgeBaseRequestBodyMultimodalVideo {
	return s.Video
}

func (s *CreateKnowledgeBaseRequestBodyMultimodal) SetAssetTypes(v []*string) *CreateKnowledgeBaseRequestBodyMultimodal {
	s.AssetTypes = v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodal) SetAudio(v *CreateKnowledgeBaseRequestBodyMultimodalAudio) *CreateKnowledgeBaseRequestBodyMultimodal {
	s.Audio = v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodal) SetEnabled(v bool) *CreateKnowledgeBaseRequestBodyMultimodal {
	s.Enabled = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodal) SetImage(v *CreateKnowledgeBaseRequestBodyMultimodalImage) *CreateKnowledgeBaseRequestBodyMultimodal {
	s.Image = v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodal) SetText(v *CreateKnowledgeBaseRequestBodyMultimodalText) *CreateKnowledgeBaseRequestBodyMultimodal {
	s.Text = v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodal) SetVideo(v *CreateKnowledgeBaseRequestBodyMultimodalVideo) *CreateKnowledgeBaseRequestBodyMultimodal {
	s.Video = v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodal) Validate() error {
	if s.Audio != nil {
		if err := s.Audio.Validate(); err != nil {
			return err
		}
	}
	if s.Image != nil {
		if err := s.Image.Validate(); err != nil {
			return err
		}
	}
	if s.Text != nil {
		if err := s.Text.Validate(); err != nil {
			return err
		}
	}
	if s.Video != nil {
		if err := s.Video.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeBaseRequestBodyMultimodalAudio struct {
	// The audio slicing strategy. AUTO indicates automatic slicing based on speech content. FIXED_DURATION indicates slicing by fixed duration. Default value: AUTO.
	//
	// example:
	//
	// FIXED_DURATION
	ChunkStrategy *string `json:"chunkStrategy,omitempty" xml:"chunkStrategy,omitempty"`
	// The duration of each audio slice in seconds. Valid values: integers from 1 to 600. This parameter is required only when chunkStrategy is set to FIXED_DURATION. Do not pass this parameter when automatic slicing is used.
	//
	// example:
	//
	// 6
	SegmentSeconds *int32 `json:"segmentSeconds,omitempty" xml:"segmentSeconds,omitempty"`
}

func (s CreateKnowledgeBaseRequestBodyMultimodalAudio) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestBodyMultimodalAudio) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalAudio) GetChunkStrategy() *string {
	return s.ChunkStrategy
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalAudio) GetSegmentSeconds() *int32 {
	return s.SegmentSeconds
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalAudio) SetChunkStrategy(v string) *CreateKnowledgeBaseRequestBodyMultimodalAudio {
	s.ChunkStrategy = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalAudio) SetSegmentSeconds(v int32) *CreateKnowledgeBaseRequestBodyMultimodalAudio {
	s.SegmentSeconds = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalAudio) Validate() error {
	return dara.Validate(s)
}

type CreateKnowledgeBaseRequestBodyMultimodalImage struct {
	// The image slicing strategy. AUTO indicates automatic slicing by the system. SINGLE_IMAGE indicates one slice per image. Default value in intelligent mode: AUTO. Default value in custom mode: SINGLE_IMAGE.
	//
	// example:
	//
	// SINGLE_IMAGE
	ChunkStrategy *string `json:"chunkStrategy,omitempty" xml:"chunkStrategy,omitempty"`
	// The image embedding dimension. If omitted, the value is selected by the system. Current default value: 1024. qwen3-vl-embedding supports 256, 512, 768, 1024, 1536, 2048, and 2560. qwen2.5-vl-embedding supports 512, 768, 1024, and 2048. tongyi-embedding-vision-plus supports 64, 128, 256, 512, 1024, and 1152.
	//
	// example:
	//
	// 1024
	EmbeddingDimension *int32 `json:"embeddingDimension,omitempty" xml:"embeddingDimension,omitempty"`
	// The embedding model shared by embedded images in documents and standalone images. If omitted, the model is selected based on the region of the knowledge base. Select a model available in the current region.
	//
	// example:
	//
	// qwen3-vl-embedding
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
}

func (s CreateKnowledgeBaseRequestBodyMultimodalImage) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestBodyMultimodalImage) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalImage) GetChunkStrategy() *string {
	return s.ChunkStrategy
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalImage) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalImage) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalImage) SetChunkStrategy(v string) *CreateKnowledgeBaseRequestBodyMultimodalImage {
	s.ChunkStrategy = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalImage) SetEmbeddingDimension(v int32) *CreateKnowledgeBaseRequestBodyMultimodalImage {
	s.EmbeddingDimension = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalImage) SetEmbeddingModel(v string) *CreateKnowledgeBaseRequestBodyMultimodalImage {
	s.EmbeddingModel = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalImage) Validate() error {
	return dara.Validate(s)
}

type CreateKnowledgeBaseRequestBodyMultimodalText struct {
	// The text chunking configuration. By default, automatic chunking is used. Modifications apply to newly uploaded or reprocessed documents.
	ChunkConfiguration *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The text embedding dimension. Default value: 1024. text-embedding-v3 supports 64, 128, 256, 512, 768, and 1024. text-embedding-v4 supports 64, 128, 256, 512, 768, 1024, 1536, and 2048. qwen3.7-text-embedding supports 256, 512, 768, 1024, 1536, 2048, and 2560. qwen3.7-text-embedding-flash supports 256, 512, 768, and 1024. This parameter cannot be modified after creation.
	//
	// example:
	//
	// 1024
	EmbeddingDimension *int32 `json:"embeddingDimension,omitempty" xml:"embeddingDimension,omitempty"`
	// The text embedding model. This parameter is optional in custom mode. If omitted, the default value is text-embedding-v4. Omit this parameter in intelligent mode. This parameter cannot be modified after creation.
	//
	// example:
	//
	// text-embedding-v4
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
}

func (s CreateKnowledgeBaseRequestBodyMultimodalText) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestBodyMultimodalText) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalText) GetChunkConfiguration() *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalText) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalText) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalText) SetChunkConfiguration(v *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) *CreateKnowledgeBaseRequestBodyMultimodalText {
	s.ChunkConfiguration = v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalText) SetEmbeddingDimension(v int32) *CreateKnowledgeBaseRequestBodyMultimodalText {
	s.EmbeddingDimension = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalText) SetEmbeddingModel(v string) *CreateKnowledgeBaseRequestBodyMultimodalText {
	s.EmbeddingModel = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalText) Validate() error {
	if s.ChunkConfiguration != nil {
		if err := s.ChunkConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration struct {
	// The heading level for chunking. This parameter takes effect only when the strategy is BY_HEADING. Valid values: 1 to 6. Headings with a level less than or equal to this value are used as chunk boundaries.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The maximum number of characters per chunk. Valid values: 1 to 6000. Default value: 512.
	//
	// example:
	//
	// 1024
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// The number of overlapping characters between adjacent chunks. This parameter takes effect only when the strategy is BY_LENGTH. The value must be greater than or equal to 0 and less than maxChunkSize. Default value: 0.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules applied before chunking.
	PreprocessRules *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// The separator. This parameter is required and cannot be empty when the strategy is BY_SEPARATOR. It matches the literal string as a whole without using regular expressions. This parameter is ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// The chunking strategy. If omitted, the default value is AUTO, which chunks content automatically. BY_SEPARATOR indicates chunking by separator.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) GetPreprocessRules() *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) SetHeadingLevel(v int32) *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) SetMaxChunkSize(v int32) *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) SetOverlapSize(v int32) *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) SetPreprocessRules(v *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules) *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) SetSeparator(v string) *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) SetStrategy(v string) *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules struct {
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

func (s CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalTextChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type CreateKnowledgeBaseRequestBodyMultimodalVideo struct {
	// The video slicing strategy. Default value: AUTO, which slices video content automatically. When explicitly set to FIXED_DURATION, the video is sliced by fixed duration, and the last slice retains the remaining duration.
	//
	// example:
	//
	// AUTO
	ChunkStrategy *string `json:"chunkStrategy,omitempty" xml:"chunkStrategy,omitempty"`
	// The image embedding dimension. If omitted, the value is selected by the system. Current default value: 1024. qwen3-vl-embedding supports 256, 512, 768, 1024, 1536, 2048, and 2560. qwen2.5-vl-embedding supports 512, 768, 1024, and 2048. tongyi-embedding-vision-plus supports 64, 128, 256, 512, 1024, and 1152.
	//
	// example:
	//
	// 1024
	EmbeddingDimension *int32 `json:"embeddingDimension,omitempty" xml:"embeddingDimension,omitempty"`
	// The embedding model used for video slice frames. If omitted, the model is selected based on the region of the knowledge base. Select a model available in the current region.
	//
	// example:
	//
	// qwen3-vl-embedding
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
	// The duration of each video slice in seconds. This parameter is required only when chunkStrategy is set to FIXED_DURATION. Valid values: integers from 1 to 600. Do not pass this parameter when automatic slicing is used.
	//
	// example:
	//
	// 6
	SegmentSeconds *int32 `json:"segmentSeconds,omitempty" xml:"segmentSeconds,omitempty"`
}

func (s CreateKnowledgeBaseRequestBodyMultimodalVideo) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestBodyMultimodalVideo) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalVideo) GetChunkStrategy() *string {
	return s.ChunkStrategy
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalVideo) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalVideo) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalVideo) GetSegmentSeconds() *int32 {
	return s.SegmentSeconds
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalVideo) SetChunkStrategy(v string) *CreateKnowledgeBaseRequestBodyMultimodalVideo {
	s.ChunkStrategy = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalVideo) SetEmbeddingDimension(v int32) *CreateKnowledgeBaseRequestBodyMultimodalVideo {
	s.EmbeddingDimension = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalVideo) SetEmbeddingModel(v string) *CreateKnowledgeBaseRequestBodyMultimodalVideo {
	s.EmbeddingModel = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalVideo) SetSegmentSeconds(v int32) *CreateKnowledgeBaseRequestBodyMultimodalVideo {
	s.SegmentSeconds = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodyMultimodalVideo) Validate() error {
	return dara.Validate(s)
}

type CreateKnowledgeBaseRequestBodySearchConfiguration struct {
	// The search mode. KEYWORD indicates keyword retrieval, VECTOR indicates vector retrieval, and HYBRID indicates hybrid retrieval. The value specified in the request takes precedence over the knowledge base configuration. If neither is specified, HYBRID is used.
	//
	// example:
	//
	// HYBRID
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The rank fusion algorithm. RRF indicates reciprocal rank fusion, and WEIGHTED indicates weighted normalized fusion. This parameter takes effect only when the search mode is HYBRID. The default value is RRF.
	//
	// example:
	//
	// RRF
	RankAlgorithm *string `json:"rankAlgorithm,omitempty" xml:"rankAlgorithm,omitempty"`
	// Specifies whether to enable reranking by default. This parameter applies to all three search modes. The value explicitly specified in the request overrides this configuration. If neither is specified, the default value is false.
	//
	// example:
	//
	// false
	RerankEnabled *bool `json:"rerankEnabled,omitempty" xml:"rerankEnabled,omitempty"`
	// The reranking model. Supported models include qwen3-rerank, qwen3.7-text-rerank, gte-rerank-v2, and qwen3-vl-rerank. The value specified in the request takes precedence over this configuration. If neither is specified, qwen3-rerank is used.
	//
	// example:
	//
	// qwen3-rerank
	RerankModel *string `json:"rerankModel,omitempty" xml:"rerankModel,omitempty"`
	// The k parameter for RRF. The default value is 60. The value must be greater than 0.
	//
	// example:
	//
	// 60
	RrfK *int32 `json:"rrfK,omitempty" xml:"rrfK,omitempty"`
	// The default number of results to return. A maximum of 100 results can be returned. The value specified in the request takes precedence over the knowledge base configuration. If neither is specified, 10 is used. The actual number of returned results may be less than this value after permission and published version filtering.
	//
	// example:
	//
	// 20
	TopK *int32 `json:"topK,omitempty" xml:"topK,omitempty"`
	// The vector weight for the WEIGHTED algorithm. The default value is 0.7. The keyword weight is 1 minus this value.
	//
	// example:
	//
	// 0.7
	VectorWeight *float64 `json:"vectorWeight,omitempty" xml:"vectorWeight,omitempty"`
}

func (s CreateKnowledgeBaseRequestBodySearchConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestBodySearchConfiguration) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestBodySearchConfiguration) GetMode() *string {
	return s.Mode
}

func (s *CreateKnowledgeBaseRequestBodySearchConfiguration) GetRankAlgorithm() *string {
	return s.RankAlgorithm
}

func (s *CreateKnowledgeBaseRequestBodySearchConfiguration) GetRerankEnabled() *bool {
	return s.RerankEnabled
}

func (s *CreateKnowledgeBaseRequestBodySearchConfiguration) GetRerankModel() *string {
	return s.RerankModel
}

func (s *CreateKnowledgeBaseRequestBodySearchConfiguration) GetRrfK() *int32 {
	return s.RrfK
}

func (s *CreateKnowledgeBaseRequestBodySearchConfiguration) GetTopK() *int32 {
	return s.TopK
}

func (s *CreateKnowledgeBaseRequestBodySearchConfiguration) GetVectorWeight() *float64 {
	return s.VectorWeight
}

func (s *CreateKnowledgeBaseRequestBodySearchConfiguration) SetMode(v string) *CreateKnowledgeBaseRequestBodySearchConfiguration {
	s.Mode = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodySearchConfiguration) SetRankAlgorithm(v string) *CreateKnowledgeBaseRequestBodySearchConfiguration {
	s.RankAlgorithm = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodySearchConfiguration) SetRerankEnabled(v bool) *CreateKnowledgeBaseRequestBodySearchConfiguration {
	s.RerankEnabled = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodySearchConfiguration) SetRerankModel(v string) *CreateKnowledgeBaseRequestBodySearchConfiguration {
	s.RerankModel = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodySearchConfiguration) SetRrfK(v int32) *CreateKnowledgeBaseRequestBodySearchConfiguration {
	s.RrfK = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodySearchConfiguration) SetTopK(v int32) *CreateKnowledgeBaseRequestBodySearchConfiguration {
	s.TopK = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodySearchConfiguration) SetVectorWeight(v float64) *CreateKnowledgeBaseRequestBodySearchConfiguration {
	s.VectorWeight = &v
	return s
}

func (s *CreateKnowledgeBaseRequestBodySearchConfiguration) Validate() error {
	return dara.Validate(s)
}
