// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateKnowledgeBaseRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *UpdateKnowledgeBaseRequestBody) *UpdateKnowledgeBaseRequest
	GetBody() *UpdateKnowledgeBaseRequestBody
	SetClientToken(v string) *UpdateKnowledgeBaseRequest
	GetClientToken() *string
}

type UpdateKnowledgeBaseRequest struct {
	// The request body for updating a knowledge base. You must provide at least one field to update. Fields that are not provided remain unchanged. You can pass an empty string for the description field to clear the description. If the description field is omitted, it is not modified.
	//
	// This parameter is required.
	Body *UpdateKnowledgeBaseRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// Optional. The client token for idempotency. If a retry is performed on the same knowledge base with the same client token and the same update content, the accepted result is returned without further modifications. If the content is different, an IdempotencyConflict error is returned.
	//
	// example:
	//
	// kb-update-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s UpdateKnowledgeBaseRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequest) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequest) GetBody() *UpdateKnowledgeBaseRequestBody {
	return s.Body
}

func (s *UpdateKnowledgeBaseRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateKnowledgeBaseRequest) SetBody(v *UpdateKnowledgeBaseRequestBody) *UpdateKnowledgeBaseRequest {
	s.Body = v
	return s
}

func (s *UpdateKnowledgeBaseRequest) SetClientToken(v string) *UpdateKnowledgeBaseRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateKnowledgeBaseRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateKnowledgeBaseRequestBody struct {
	// The valid configuration with resolved default values. This configuration affects only subsequently uploaded or explicitly reprocessed assets.
	ChunkConfiguration *UpdateKnowledgeBaseRequestBodyChunkConfiguration `json:"chunkConfiguration,omitempty" xml:"chunkConfiguration,omitempty" type:"Struct"`
	// The description of the knowledge base.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// Product documentation knowledge base
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The updated name of the knowledge base.
	//
	// example:
	//
	// product-docs-v2
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The default search configuration at the knowledge base level. Updates take effect immediately for subsequent search requests. If this parameter is omitted, the configuration is not modified.
	SearchConfiguration *UpdateKnowledgeBaseRequestBodySearchConfiguration `json:"searchConfiguration,omitempty" xml:"searchConfiguration,omitempty" type:"Struct"`
}

func (s UpdateKnowledgeBaseRequestBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestBody) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestBody) GetChunkConfiguration() *UpdateKnowledgeBaseRequestBodyChunkConfiguration {
	return s.ChunkConfiguration
}

func (s *UpdateKnowledgeBaseRequestBody) GetDescription() *string {
	return s.Description
}

func (s *UpdateKnowledgeBaseRequestBody) GetName() *string {
	return s.Name
}

func (s *UpdateKnowledgeBaseRequestBody) GetSearchConfiguration() *UpdateKnowledgeBaseRequestBodySearchConfiguration {
	return s.SearchConfiguration
}

func (s *UpdateKnowledgeBaseRequestBody) SetChunkConfiguration(v *UpdateKnowledgeBaseRequestBodyChunkConfiguration) *UpdateKnowledgeBaseRequestBody {
	s.ChunkConfiguration = v
	return s
}

func (s *UpdateKnowledgeBaseRequestBody) SetDescription(v string) *UpdateKnowledgeBaseRequestBody {
	s.Description = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBody) SetName(v string) *UpdateKnowledgeBaseRequestBody {
	s.Name = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBody) SetSearchConfiguration(v *UpdateKnowledgeBaseRequestBodySearchConfiguration) *UpdateKnowledgeBaseRequestBody {
	s.SearchConfiguration = v
	return s
}

func (s *UpdateKnowledgeBaseRequestBody) Validate() error {
	if s.ChunkConfiguration != nil {
		if err := s.ChunkConfiguration.Validate(); err != nil {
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

type UpdateKnowledgeBaseRequestBodyChunkConfiguration struct {
	// The heading level for chunking. This parameter is required when the strategy is set to BY_HEADING. Valid values: 1 to 6. Headings at or above this level are used as boundaries. Deeper headings are retained in the body text. Overlong sections fall back to paragraph or sentence chunking. Documents without headings fall back to intelligent chunking. This parameter is ignored for other strategies and is validated by the backend based on the strategy.
	//
	// example:
	//
	// 2
	HeadingLevel *int32 `json:"headingLevel,omitempty" xml:"headingLevel,omitempty"`
	// The maximum chunk size. Valid values: 1 to 6000 characters. This value is measured by character length, not by the number of tokens. If this parameter is omitted, the server-side default value is used.
	//
	// example:
	//
	// 512
	MaxChunkSize *int32 `json:"maxChunkSize,omitempty" xml:"maxChunkSize,omitempty"`
	// The overlap size. This parameter takes effect only when the strategy is set to BY_LENGTH. The unit is characters, and the default value is 0. The valid value must be greater than or equal to 0 and less than the valid maxChunkSize. The chunk size after overlapping must not exceed the maximum chunk size. This parameter is ignored for other strategies and is validated by the backend based on the strategy.
	//
	// example:
	//
	// 40
	OverlapSize *int32 `json:"overlapSize,omitempty" xml:"overlapSize,omitempty"`
	// The text preprocessing rules applied before chunking.
	PreprocessRules *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules `json:"preprocessRules,omitempty" xml:"preprocessRules,omitempty" type:"Struct"`
	// The separator. This parameter is required and cannot be empty when the strategy is set to BY_SEPARATOR. The separator is matched as a whole literal string without using regular expressions. This parameter is ignored for other strategies.
	//
	// example:
	//
	// \n\n
	Separator *string `json:"separator,omitempty" xml:"separator,omitempty"`
	// The chunking strategy. AUTO indicates automatic chunking, and BY_SEPARATOR indicates chunking by separator. BY_LENGTH and BY_HEADING are returned only for backward compatibility with historical configurations. Only AUTO and BY_SEPARATOR are accepted when you create or update a configuration.
	//
	// This parameter is required.
	//
	// example:
	//
	// AUTO
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s UpdateKnowledgeBaseRequestBodyChunkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestBodyChunkConfiguration) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) GetHeadingLevel() *int32 {
	return s.HeadingLevel
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) GetMaxChunkSize() *int32 {
	return s.MaxChunkSize
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) GetOverlapSize() *int32 {
	return s.OverlapSize
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) GetPreprocessRules() *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules {
	return s.PreprocessRules
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) GetSeparator() *string {
	return s.Separator
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) GetStrategy() *string {
	return s.Strategy
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) SetHeadingLevel(v int32) *UpdateKnowledgeBaseRequestBodyChunkConfiguration {
	s.HeadingLevel = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) SetMaxChunkSize(v int32) *UpdateKnowledgeBaseRequestBodyChunkConfiguration {
	s.MaxChunkSize = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) SetOverlapSize(v int32) *UpdateKnowledgeBaseRequestBodyChunkConfiguration {
	s.OverlapSize = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) SetPreprocessRules(v *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) *UpdateKnowledgeBaseRequestBodyChunkConfiguration {
	s.PreprocessRules = v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) SetSeparator(v string) *UpdateKnowledgeBaseRequestBodyChunkConfiguration {
	s.Separator = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) SetStrategy(v string) *UpdateKnowledgeBaseRequestBodyChunkConfiguration {
	s.Strategy = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfiguration) Validate() error {
	if s.PreprocessRules != nil {
		if err := s.PreprocessRules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules struct {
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

func (s UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) GetRemoveUrlsAndEmails() *bool {
	return s.RemoveUrlsAndEmails
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) GetReplaceConsecutiveWhitespace() *bool {
	return s.ReplaceConsecutiveWhitespace
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) SetRemoveUrlsAndEmails(v bool) *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules {
	s.RemoveUrlsAndEmails = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) SetReplaceConsecutiveWhitespace(v bool) *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules {
	s.ReplaceConsecutiveWhitespace = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodyChunkConfigurationPreprocessRules) Validate() error {
	return dara.Validate(s)
}

type UpdateKnowledgeBaseRequestBodySearchConfiguration struct {
	// The retrieval mode. KEYWORD indicates keyword retrieval, VECTOR indicates vector retrieval, and HYBRID indicates hybrid retrieval. The retrieval mode specified in the request takes precedence over the knowledge base configuration. If neither is configured, HYBRID is used.
	//
	// example:
	//
	// HYBRID
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The fusion algorithm. RRF indicates reciprocal rank fusion, and WEIGHTED indicates weighted normalization fusion. This parameter takes effect only when the search mode is set to HYBRID. The default value is RRF.
	//
	// example:
	//
	// RRF
	RankAlgorithm *string `json:"rankAlgorithm,omitempty" xml:"rankAlgorithm,omitempty"`
	// Specifies whether to enable reranking by default. This parameter applies to all three search modes. The value explicitly specified in the request overrides this configuration. If neither is configured, the default value is false.
	//
	// example:
	//
	// false
	RerankEnabled *bool `json:"rerankEnabled,omitempty" xml:"rerankEnabled,omitempty"`
	// The reranking model. Supported models include qwen3-rerank, qwen3.7-text-rerank, gte-rerank-v2, and qwen3-vl-rerank. The model specified in the request takes precedence over this configuration. If neither is configured, qwen3-rerank is used.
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
	// The default number of results to return. Maximum value: 100. The value specified in the request takes precedence over the knowledge base configuration. If neither is configured, 10 is used. The actual number of returned results may be less than this value after permission and release version filtering.
	//
	// example:
	//
	// 20
	TopK *int32 `json:"topK,omitempty" xml:"topK,omitempty"`
	// The weight for the vector search path when the WEIGHTED algorithm is used. The default value is 0.7. The weight for the keyword search path is 1 minus this value.
	//
	// example:
	//
	// 0.7
	VectorWeight *float64 `json:"vectorWeight,omitempty" xml:"vectorWeight,omitempty"`
}

func (s UpdateKnowledgeBaseRequestBodySearchConfiguration) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestBodySearchConfiguration) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) GetMode() *string {
	return s.Mode
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) GetRankAlgorithm() *string {
	return s.RankAlgorithm
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) GetRerankEnabled() *bool {
	return s.RerankEnabled
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) GetRerankModel() *string {
	return s.RerankModel
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) GetRrfK() *int32 {
	return s.RrfK
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) GetTopK() *int32 {
	return s.TopK
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) GetVectorWeight() *float64 {
	return s.VectorWeight
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) SetMode(v string) *UpdateKnowledgeBaseRequestBodySearchConfiguration {
	s.Mode = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) SetRankAlgorithm(v string) *UpdateKnowledgeBaseRequestBodySearchConfiguration {
	s.RankAlgorithm = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) SetRerankEnabled(v bool) *UpdateKnowledgeBaseRequestBodySearchConfiguration {
	s.RerankEnabled = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) SetRerankModel(v string) *UpdateKnowledgeBaseRequestBodySearchConfiguration {
	s.RerankModel = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) SetRrfK(v int32) *UpdateKnowledgeBaseRequestBodySearchConfiguration {
	s.RrfK = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) SetTopK(v int32) *UpdateKnowledgeBaseRequestBodySearchConfiguration {
	s.TopK = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) SetVectorWeight(v float64) *UpdateKnowledgeBaseRequestBodySearchConfiguration {
	s.VectorWeight = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestBodySearchConfiguration) Validate() error {
	return dara.Validate(s)
}
