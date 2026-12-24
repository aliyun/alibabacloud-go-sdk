// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateKnowledgeBaseRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAdministrators(v string) *CreateKnowledgeBaseRequest
	GetAdministrators() *string
	SetDescription(v string) *CreateKnowledgeBaseRequest
	GetDescription() *string
	SetEmbeddingDimension(v int32) *CreateKnowledgeBaseRequest
	GetEmbeddingDimension() *int32
	SetEmbeddingModel(v string) *CreateKnowledgeBaseRequest
	GetEmbeddingModel() *string
	SetIndexMode(v string) *CreateKnowledgeBaseRequest
	GetIndexMode() *string
	SetKnowledgeBaseType(v string) *CreateKnowledgeBaseRequest
	GetKnowledgeBaseType() *string
	SetKnowledgeSpaceId(v string) *CreateKnowledgeBaseRequest
	GetKnowledgeSpaceId() *string
	SetName(v string) *CreateKnowledgeBaseRequest
	GetName() *string
	SetRegionId(v string) *CreateKnowledgeBaseRequest
	GetRegionId() *string
	SetRerankModel(v string) *CreateKnowledgeBaseRequest
	GetRerankModel() *string
	SetSearchMode(v string) *CreateKnowledgeBaseRequest
	GetSearchMode() *string
	SetShardingStrategyConfig(v *CreateKnowledgeBaseRequestShardingStrategyConfig) *CreateKnowledgeBaseRequest
	GetShardingStrategyConfig() *CreateKnowledgeBaseRequestShardingStrategyConfig
	SetSourceDeleteSyncEnabled(v bool) *CreateKnowledgeBaseRequest
	GetSourceDeleteSyncEnabled() *bool
	SetStagingEnabled(v bool) *CreateKnowledgeBaseRequest
	GetStagingEnabled() *bool
}

type CreateKnowledgeBaseRequest struct {
	// The JSON string array of the external_id of PAS administrator accounts. A public knowledge base supports up to 100 administrators, and a personal knowledge base supports up to 1 administrator who becomes the owner. This parameter is required when staging is enabled. Requires PolarRAG 1.0.15 or later.
	//
	// example:
	//
	// ["alice"]
	Administrators *string `json:"Administrators,omitempty" xml:"Administrators,omitempty"`
	// The description of the knowledge base.
	//
	// example:
	//
	// testkbDesc
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The vector dimensions of the dedicated knowledge base. The value must be a dimension supported by the selected embedding model.
	//
	// example:
	//
	// 1024
	EmbeddingDimension *int32 `json:"EmbeddingDimension,omitempty" xml:"EmbeddingDimension,omitempty"`
	// The embedding model used by the dedicated knowledge base. If this parameter is omitted, the configuration of the knowledge space is inherited.
	//
	// example:
	//
	// qwen3.7-text-embedding
	EmbeddingModel *string `json:"EmbeddingModel,omitempty" xml:"EmbeddingModel,omitempty"`
	// The index mode. Valid values: shared and dedicated. The shared value indicates a shared index, and the dedicated value indicates a dedicated index. Default value: shared. A dedicated index requires PolarRAG 1.0.16 or later.
	//
	// example:
	//
	// dedicated
	IndexMode *string `json:"IndexMode,omitempty" xml:"IndexMode,omitempty"`
	// The type of the knowledge base. Valid values: PERSONAL and PUBLIC.
	//
	// example:
	//
	// PUBLIC
	KnowledgeBaseType *string `json:"KnowledgeBaseType,omitempty" xml:"KnowledgeBaseType,omitempty"`
	// The unique identifier of the knowledge space.
	//
	// This parameter is required.
	//
	// example:
	//
	// pks-xxxxxx
	KnowledgeSpaceId *string `json:"KnowledgeSpaceId,omitempty" xml:"KnowledgeSpaceId,omitempty"`
	// The name of the knowledge base.
	//
	// This parameter is required.
	//
	// example:
	//
	// testkb
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The rerank model used by the dedicated knowledge base. If this parameter is omitted, the configuration of the knowledge space is used.
	//
	// example:
	//
	// qwen3-vl-rerank
	RerankModel *string `json:"RerankModel,omitempty" xml:"RerankModel,omitempty"`
	// The search mode. Valid values:
	//
	// 	- balanced: Uses the balanced mode. This is the default value.
	//
	// 	- precise: Uses the precise mode.
	//
	// 	- semantic: Uses the semantic mode.
	//
	// 	- knn: Uses the KNN mode.
	//
	// 	- rrf: Uses the RRF fusion mode.
	//
	// example:
	//
	// balanced
	SearchMode *string `json:"SearchMode,omitempty" xml:"SearchMode,omitempty"`
	// The default chunking strategy configuration of the knowledge base. If this parameter is omitted, the strategy of the knowledge space is inherited. Simple strategies and composite strategies matched by content type are supported. Requires PolarRAG 1.0.16 or later.
	//
	// example:
	//
	// {"DefaultStrategy":{"Type":"hybrid"}}
	ShardingStrategyConfig *CreateKnowledgeBaseRequestShardingStrategyConfig `json:"ShardingStrategyConfig,omitempty" xml:"ShardingStrategyConfig,omitempty" type:"Struct"`
	// Specifies whether to enable source deletion synchronization.
	//
	// example:
	//
	// false
	SourceDeleteSyncEnabled *bool `json:"SourceDeleteSyncEnabled,omitempty" xml:"SourceDeleteSyncEnabled,omitempty"`
	// Specifies whether to enable staging review. After this feature is enabled, newly uploaded and synchronized documents can be retrieved only after they are reviewed and published. An administrator is required. Requires PolarRAG 1.0.15 or later.
	//
	// example:
	//
	// false
	StagingEnabled *bool `json:"StagingEnabled,omitempty" xml:"StagingEnabled,omitempty"`
}

func (s CreateKnowledgeBaseRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequest) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequest) GetAdministrators() *string {
	return s.Administrators
}

func (s *CreateKnowledgeBaseRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateKnowledgeBaseRequest) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *CreateKnowledgeBaseRequest) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *CreateKnowledgeBaseRequest) GetIndexMode() *string {
	return s.IndexMode
}

func (s *CreateKnowledgeBaseRequest) GetKnowledgeBaseType() *string {
	return s.KnowledgeBaseType
}

func (s *CreateKnowledgeBaseRequest) GetKnowledgeSpaceId() *string {
	return s.KnowledgeSpaceId
}

func (s *CreateKnowledgeBaseRequest) GetName() *string {
	return s.Name
}

func (s *CreateKnowledgeBaseRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateKnowledgeBaseRequest) GetRerankModel() *string {
	return s.RerankModel
}

func (s *CreateKnowledgeBaseRequest) GetSearchMode() *string {
	return s.SearchMode
}

func (s *CreateKnowledgeBaseRequest) GetShardingStrategyConfig() *CreateKnowledgeBaseRequestShardingStrategyConfig {
	return s.ShardingStrategyConfig
}

func (s *CreateKnowledgeBaseRequest) GetSourceDeleteSyncEnabled() *bool {
	return s.SourceDeleteSyncEnabled
}

func (s *CreateKnowledgeBaseRequest) GetStagingEnabled() *bool {
	return s.StagingEnabled
}

func (s *CreateKnowledgeBaseRequest) SetAdministrators(v string) *CreateKnowledgeBaseRequest {
	s.Administrators = &v
	return s
}

func (s *CreateKnowledgeBaseRequest) SetDescription(v string) *CreateKnowledgeBaseRequest {
	s.Description = &v
	return s
}

func (s *CreateKnowledgeBaseRequest) SetEmbeddingDimension(v int32) *CreateKnowledgeBaseRequest {
	s.EmbeddingDimension = &v
	return s
}

func (s *CreateKnowledgeBaseRequest) SetEmbeddingModel(v string) *CreateKnowledgeBaseRequest {
	s.EmbeddingModel = &v
	return s
}

func (s *CreateKnowledgeBaseRequest) SetIndexMode(v string) *CreateKnowledgeBaseRequest {
	s.IndexMode = &v
	return s
}

func (s *CreateKnowledgeBaseRequest) SetKnowledgeBaseType(v string) *CreateKnowledgeBaseRequest {
	s.KnowledgeBaseType = &v
	return s
}

func (s *CreateKnowledgeBaseRequest) SetKnowledgeSpaceId(v string) *CreateKnowledgeBaseRequest {
	s.KnowledgeSpaceId = &v
	return s
}

func (s *CreateKnowledgeBaseRequest) SetName(v string) *CreateKnowledgeBaseRequest {
	s.Name = &v
	return s
}

func (s *CreateKnowledgeBaseRequest) SetRegionId(v string) *CreateKnowledgeBaseRequest {
	s.RegionId = &v
	return s
}

func (s *CreateKnowledgeBaseRequest) SetRerankModel(v string) *CreateKnowledgeBaseRequest {
	s.RerankModel = &v
	return s
}

func (s *CreateKnowledgeBaseRequest) SetSearchMode(v string) *CreateKnowledgeBaseRequest {
	s.SearchMode = &v
	return s
}

func (s *CreateKnowledgeBaseRequest) SetShardingStrategyConfig(v *CreateKnowledgeBaseRequestShardingStrategyConfig) *CreateKnowledgeBaseRequest {
	s.ShardingStrategyConfig = v
	return s
}

func (s *CreateKnowledgeBaseRequest) SetSourceDeleteSyncEnabled(v bool) *CreateKnowledgeBaseRequest {
	s.SourceDeleteSyncEnabled = &v
	return s
}

func (s *CreateKnowledgeBaseRequest) SetStagingEnabled(v bool) *CreateKnowledgeBaseRequest {
	s.StagingEnabled = &v
	return s
}

func (s *CreateKnowledgeBaseRequest) Validate() error {
	if s.ShardingStrategyConfig != nil {
		if err := s.ShardingStrategyConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeBaseRequestShardingStrategyConfig struct {
	// This parameter is required when ShardingStrategyConfig is passed. This strategy is used when no rules are hit.
	DefaultStrategy *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy `json:"DefaultStrategy,omitempty" xml:"DefaultStrategy,omitempty" type:"Struct"`
	// The list of optional override rules. Currently, up to one rule is supported. Each rule must specify both Match and Strategy.
	Rules []*CreateKnowledgeBaseRequestShardingStrategyConfigRules `json:"Rules,omitempty" xml:"Rules,omitempty" type:"Repeated"`
}

func (s CreateKnowledgeBaseRequestShardingStrategyConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestShardingStrategyConfig) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfig) GetDefaultStrategy() *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy {
	return s.DefaultStrategy
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfig) GetRules() []*CreateKnowledgeBaseRequestShardingStrategyConfigRules {
	return s.Rules
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfig) SetDefaultStrategy(v *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy) *CreateKnowledgeBaseRequestShardingStrategyConfig {
	s.DefaultStrategy = v
	return s
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfig) SetRules(v []*CreateKnowledgeBaseRequestShardingStrategyConfigRules) *CreateKnowledgeBaseRequestShardingStrategyConfig {
	s.Rules = v
	return s
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfig) Validate() error {
	if s.DefaultStrategy != nil {
		if err := s.DefaultStrategy.Validate(); err != nil {
			return err
		}
	}
	if s.Rules != nil {
		for _, item := range s.Rules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy struct {
	// The parameters of the default chunking strategy. MaxTokens and MergePeers can be specified only when Type is set to hybrid.
	Parameters *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters `json:"Parameters,omitempty" xml:"Parameters,omitempty" type:"Struct"`
	// This parameter is required when DefaultStrategy is passed. Valid values: hybrid and hierarchical.
	//
	// example:
	//
	// hybrid
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy) GetParameters() *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters {
	return s.Parameters
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy) GetType() *string {
	return s.Type
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy) SetParameters(v *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters) *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy {
	s.Parameters = v
	return s
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy) SetType(v string) *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy {
	s.Type = &v
	return s
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy) Validate() error {
	if s.Parameters != nil {
		if err := s.Parameters.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters struct {
	// The maximum number of tokens in a single chunk. The value must be a positive integer.
	//
	// example:
	//
	// 512
	MaxTokens *int32 `json:"MaxTokens,omitempty" xml:"MaxTokens,omitempty"`
	// Specifies whether to merge adjacent small chunks under the same heading.
	//
	// example:
	//
	// true
	MergePeers *bool `json:"MergePeers,omitempty" xml:"MergePeers,omitempty"`
}

func (s CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters) GetMaxTokens() *int32 {
	return s.MaxTokens
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters) GetMergePeers() *bool {
	return s.MergePeers
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters) SetMaxTokens(v int32) *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters {
	s.MaxTokens = &v
	return s
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters) SetMergePeers(v bool) *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters {
	s.MergePeers = &v
	return s
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters) Validate() error {
	return dara.Validate(s)
}

type CreateKnowledgeBaseRequestShardingStrategyConfigRules struct {
	// This parameter is required when a rule is passed. Matches table content by content type equivalence.
	Match *CreateKnowledgeBaseRequestShardingStrategyConfigRulesMatch `json:"Match,omitempty" xml:"Match,omitempty" type:"Struct"`
	// This parameter is required when a rule is passed. This strategy is used after a successful match.
	Strategy *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy `json:"Strategy,omitempty" xml:"Strategy,omitempty" type:"Struct"`
}

func (s CreateKnowledgeBaseRequestShardingStrategyConfigRules) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestShardingStrategyConfigRules) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRules) GetMatch() *CreateKnowledgeBaseRequestShardingStrategyConfigRulesMatch {
	return s.Match
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRules) GetStrategy() *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy {
	return s.Strategy
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRules) SetMatch(v *CreateKnowledgeBaseRequestShardingStrategyConfigRulesMatch) *CreateKnowledgeBaseRequestShardingStrategyConfigRules {
	s.Match = v
	return s
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRules) SetStrategy(v *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy) *CreateKnowledgeBaseRequestShardingStrategyConfigRules {
	s.Strategy = v
	return s
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRules) Validate() error {
	if s.Match != nil {
		if err := s.Match.Validate(); err != nil {
			return err
		}
	}
	if s.Strategy != nil {
		if err := s.Strategy.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeBaseRequestShardingStrategyConfigRulesMatch struct {
	// This parameter is required when Match is passed. Currently, only table is supported.
	//
	// example:
	//
	// table
	ContentType *string `json:"ContentType,omitempty" xml:"ContentType,omitempty"`
}

func (s CreateKnowledgeBaseRequestShardingStrategyConfigRulesMatch) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestShardingStrategyConfigRulesMatch) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRulesMatch) GetContentType() *string {
	return s.ContentType
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRulesMatch) SetContentType(v string) *CreateKnowledgeBaseRequestShardingStrategyConfigRulesMatch {
	s.ContentType = &v
	return s
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRulesMatch) Validate() error {
	return dara.Validate(s)
}

type CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy struct {
	// The chunking strategy parameters of the override rule. MaxTokens can be specified only when Type is set to hybrid. MarkdownTables supports auto, on, or off.
	Parameters *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters `json:"Parameters,omitempty" xml:"Parameters,omitempty" type:"Struct"`
	// This parameter is required when Strategy is passed. Valid values: hybrid and hierarchical.
	//
	// example:
	//
	// hierarchical
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy) GetParameters() *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters {
	return s.Parameters
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy) GetType() *string {
	return s.Type
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy) SetParameters(v *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters) *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy {
	s.Parameters = v
	return s
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy) SetType(v string) *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy {
	s.Type = &v
	return s
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy) Validate() error {
	if s.Parameters != nil {
		if err := s.Parameters.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters struct {
	// The Markdown table processing mode. Valid values: auto, on, and off.
	//
	// example:
	//
	// auto
	MarkdownTables *string `json:"MarkdownTables,omitempty" xml:"MarkdownTables,omitempty"`
	// The maximum number of tokens in a single chunk of the matched content. The value must be a positive integer.
	//
	// example:
	//
	// 512
	MaxTokens *int32 `json:"MaxTokens,omitempty" xml:"MaxTokens,omitempty"`
}

func (s CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters) GetMarkdownTables() *string {
	return s.MarkdownTables
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters) GetMaxTokens() *int32 {
	return s.MaxTokens
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters) SetMarkdownTables(v string) *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters {
	s.MarkdownTables = &v
	return s
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters) SetMaxTokens(v int32) *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters {
	s.MaxTokens = &v
	return s
}

func (s *CreateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters) Validate() error {
	return dara.Validate(s)
}
