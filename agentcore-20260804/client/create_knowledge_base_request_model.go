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
	// The optional idempotency token for the creation request. If provided, it must be a non-blank string with a maximum length of 128 characters. Within the same workspace, the same token and identical request return the original result, while a different request returns IdempotencyConflict. If not provided, each request is processed as a new request, and idempotency across request retries is not guaranteed. Creation with the same name is still subject to the name uniqueness constraint.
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
	// The valid configuration with parsed default values. This only affects subsequently newly uploaded or explicitly reprocessed assets.
	ChunkConfiguration *CreateKnowledgeBaseRequestBodyChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The description of the knowledge base.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// Product documentation knowledge base
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The embedding vector dimensions. If omitted, the default model dimension of 1024 is used. text-embedding-v3 supports 64, 128, 256, 512, 768, and 1024. text-embedding-v4 supports 64, 128, 256, 512, 768, 1024, 1536, and 2048. qwen3.7-text-embedding supports 256, 512, 768, 1024, 1536, 2048, and 2560. qwen3.7-text-embedding-flash supports 256, 512, 768, and 1024. This cannot be modified after creation.
	//
	// example:
	//
	// 1024
	EmbeddingDimension *int32 `json:"embeddingDimension,omitempty" xml:"embeddingDimension,omitempty"`
	// The embedding model. Only the listed Model Studio Qwen models are supported. If omitted, the default value is text-embedding-v4. This cannot be modified after creation. To change the model, you must rebuild the knowledge base.
	//
	// example:
	//
	// text-embedding-v4
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
	// The data encryption configuration. When creating a knowledge base, you can choose no encryption, platform-managed encryption, or customer-managed keys. If the encryption parameter is omitted, the default value is NONE, which means KMS encryption is not enabled for the knowledge base. The customer-managed key must belong to the same account and region as the workspace.
	Encryption *CreateKnowledgeBaseRequestBodyEncryption `json:"encryption,omitempty" xml:"encryption,omitempty" type:"Struct"`
	// Declares the metadata fields that can be used by assets. This cannot be modified after creation. If omitted, user metadata is not used.
	MetadataSchema []*CreateKnowledgeBaseRequestBodyMetadataSchema `json:"metadataSchema,omitempty" xml:"metadataSchema,omitempty" type:"Repeated"`
	// The name of the knowledge base within the workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// product-docs
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The default search configuration at the knowledge base level. This configuration takes effect when the corresponding parameters are not specified in the search request. You can modify it by calling UpdateKnowledgeBase.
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
	if s.SearchConfiguration != nil {
		if err := s.SearchConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeBaseRequestBodyChunkConfiguration struct {
	// The heading level. This parameter is required when the strategy is BY_HEADING, and the valid values range from 1 to 6. Headings at or above this level are used as boundaries. Deeper headings are retained in the body text. Overlong sections fall back to paragraph or sentence splitting. Documents without headings fall back to intelligent chunking. This parameter is ignored for other strategies and is verified by the backend according to the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The maximum chunk size. Valid values: 1 to 6000 characters. This uses the character length metric of EB, not the token count. If omitted, the server-side default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// The overlap size. This parameter takes effect only when the strategy is BY_LENGTH. The unit is characters, and the default value is 0. The valid value must be greater than or equal to 0 and less than the valid maxChunkSize. The total length after overlapping must not exceed the maximum chunk size. This parameter is ignored for other strategies and is verified by the backend according to the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules before chunking.
	PreprocessRules *CreateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// The separator. This parameter is required and cannot be empty when the strategy is BY_SEPARATOR. It matches the literal string as a whole and does not use regular expressions. This parameter is ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// The chunking strategy. AUTO indicates automatic chunking, and BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for compatibility with historical configurations. When creating or updating a configuration, only AUTO and BY_SEPARATOR are accepted in the first phase.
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
	// The KMS instance ID. Provide this parameter only when the KMS instance to which the bound key belongs needs to be explicitly located.
	//
	// example:
	//
	// kst-example
	KmsInstanceRef *string `json:"kmsInstanceRef,omitempty" xml:"kmsInstanceRef,omitempty"`
	// The customer key ID. This parameter is required when you select a customer-managed key. The value must be the ID or ARN of an immutable KMS key in the same account and region.
	//
	// example:
	//
	// key-example
	KmsKeyId *string `json:"kmsKeyId,omitempty" xml:"kmsKeyId,omitempty"`
	// NONE indicates that resource-level KMS encryption is not enabled, and the default configurations of the shared OSS bucket are used. PLATFORM_MANAGED indicates platform-managed encryption. CUSTOMER_MANAGED indicates customer-managed keys. You can pass the key parameter only in the customer-managed mode.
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
	// The name of the metadata field for the knowledge base within the workspace. It must be unique within the same schema and cannot occupy system control fields.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The field type. Valid values: STRING, LONG, DOUBLE, BOOLEAN, or DATETIME. Uploaded and updated string values are parsed by the backend according to this type. Nested objects are not accepted.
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
	// The value mode. CONSTANT indicates a constant value. If the value is not empty, the system uses a fixed value. If you do not configure a value, the system assigns it during upload. SYSTEM_VARIABLE indicates a system-generated value that you cannot overwrite. You cannot modify the schema after creation.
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

type CreateKnowledgeBaseRequestBodySearchConfiguration struct {
	// KEYWORD indicates keyword retrieval, VECTOR indicates vector retrieval, and HYBRID indicates hybrid retrieval. The value specified in the request takes precedence over the knowledge base configuration. If neither is specified, HYBRID is used.
	//
	// example:
	//
	// HYBRID
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The fusion algorithm. RRF indicates reciprocal rank fusion, and WEIGHTED indicates weighted normalization fusion. This parameter takes effect only when the search mode is HYBRID. The default value is RRF.
	//
	// example:
	//
	// RRF
	RankAlgorithm *string `json:"rankAlgorithm,omitempty" xml:"rankAlgorithm,omitempty"`
	// Specifies whether to enable reranking by default. This parameter applies to all three search modes. The value specified in the request overrides this configuration. If neither is specified, the default value is false.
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
	// The vector path weight for WEIGHTED. The default value is 0.7. The keyword path weight is 1 minus this value.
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
