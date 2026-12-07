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
	// The optional idempotency token for the creation request. If provided, it must be a non-blank string with a maximum length of 128 characters. Within the same workspace, the same token and the same request return the original result, while different requests return IdempotencyConflict. If not provided, each request is processed as a new request, and idempotency across request retries is not guaranteed. Creation with the same name is still subject to the name uniqueness constraint.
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
	// The valid configuration with parsed default values. It only affects subsequently newly uploaded or explicitly reprocessed assets.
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
	// If omitted, the default model dimension of 1024 is used. text-embedding-v3 supports 64, 128, 256, 512, 768, and 1024. text-embedding-v4 supports 64, 128, 256, 512, 768, 1024, 1536, and 2048. qwen3.7-text-embedding supports 256, 512, 768, 1024, 1536, 2048, and 2560. qwen3.7-text-embedding-flash supports 256, 512, 768, and 1024. This cannot be modified after creation.
	//
	// example:
	//
	// 1024
	EmbeddingDimension *int32 `json:"embeddingDimension,omitempty" xml:"embeddingDimension,omitempty"`
	// Only the listed Model Studio Qwen series models are supported. If omitted, the default is text-embedding-v4. This cannot be modified after creation. To change the model, you must rebuild the knowledge base.
	//
	// example:
	//
	// text-embedding-v4
	EmbeddingModel *string `json:"embeddingModel,omitempty" xml:"embeddingModel,omitempty"`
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
	// The default search configuration at the knowledge base level. It takes effect when the corresponding parameters are not specified in the search request. You can modify it by calling UpdateKnowledgeBase.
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
	// Required under BY_HEADING, with a range of 1 to 6. Headings less than or equal to this level are used as boundaries. Deeper headings are retained in the body text. Overlong sections fall back to paragraphs or sentences. Documents without headings fall back to intelligent chunking. Ignored for other strategies and verified by the backend according to the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// 1 to 6000 characters. It follows the character length metric of EB and is not the number of tokens. If omitted, the server-side default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// Takes effect only for BY_LENGTH. The unit is characters, and the default value is 0. The valid value must be greater than or equal to 0 and less than the valid maxChunkSize. The length after overlapping still does not exceed the maximum chunk size. Ignored for other strategies and verified by the backend according to the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules before chunking.
	PreprocessRules *CreateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// Required and non-empty under BY_SEPARATOR. It matches the literal string as a whole and does not use regular expressions. Ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// Returns the saved chunking strategy. AUTO indicates automatic chunking, and BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for historical configuration compatibility. When creating or updating a configuration, only AUTO and BY_SEPARATOR are accepted in the first phase.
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

type CreateKnowledgeBaseRequestBodyMetadataSchema struct {
	// The metadata field name of the knowledge base within the workspace. It must be unique within the same schema and cannot occupy system control fields.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// STRING, LONG, DOUBLE, BOOLEAN, or DATETIME. Uploaded and updated string values are parsed by the backend according to this type. Nested objects are not accepted.
	//
	// This parameter is required.
	//
	// example:
	//
	// STRING
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The fixed value or system variable name. Retains DOCUMENT_NAME, FILE_TYPE, FILE_SIZE, DOCUMENT_UPLOAD_TIME, SOURCE_TYPE, SOURCE_URI, and SOURCE_MODIFIED_TIME. DOCUMENT_	- refers to the original asset in this operation, and the variable names retain EB compatibility.
	//
	// example:
	//
	// engineering
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
	// CONSTANT indicates a constant. If the value is not empty, a fixed value is used. If no value is configured, the value is assigned during upload. SYSTEM_VARIABLE indicates that the value is generated by the system and cannot be overwritten by users. You cannot modify the schema after creation.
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
	// The retrieve mode. Valid values: KEYWORD for keyword retrieve, VECTOR for AISearch retrieve, and HYBRID for hybrid retrieve. The request parameter takes precedence over the knowledge base configuration. If neither is specified, HYBRID is used.
	//
	// example:
	//
	// HYBRID
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The fusion algorithm. Valid values: RRF for reciprocal rank fusion and WEIGHTED for weighted normalization fusion. This parameter takes effect only when the search mode is HYBRID. The default value is RRF.
	//
	// example:
	//
	// RRF
	RankAlgorithm *string `json:"rankAlgorithm,omitempty" xml:"rankAlgorithm,omitempty"`
	// Specifies whether to enable reranking by default. This parameter applies to all three search modes. If explicitly specified in the request, the request parameter overrides this configuration. If neither is specified, the default value is false.
	//
	// example:
	//
	// false
	RerankEnabled *bool `json:"rerankEnabled,omitempty" xml:"rerankEnabled,omitempty"`
	// The reranking model. Valid values: qwen3-rerank, qwen3.7-text-rerank, gte-rerank-v2, and qwen3-vl-rerank. The request parameter takes precedence over this configuration. If neither is specified, qwen3-rerank is used.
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
	// The default number of results to return. A maximum of 100 results can be returned. The request parameter takes precedence over the knowledge base configuration. If neither is specified, 10 is used. The actual number of returned results may be less than this value after permission and published version filtering.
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
