// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeKnowledgeBaseAttributeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAdministrators(v []*string) *DescribeKnowledgeBaseAttributeResponseBody
	GetAdministrators() []*string
	SetBindingAppCount(v int32) *DescribeKnowledgeBaseAttributeResponseBody
	GetBindingAppCount() *int32
	SetCreationTime(v string) *DescribeKnowledgeBaseAttributeResponseBody
	GetCreationTime() *string
	SetDescription(v string) *DescribeKnowledgeBaseAttributeResponseBody
	GetDescription() *string
	SetEmbeddingDimension(v int32) *DescribeKnowledgeBaseAttributeResponseBody
	GetEmbeddingDimension() *int32
	SetEmbeddingModel(v string) *DescribeKnowledgeBaseAttributeResponseBody
	GetEmbeddingModel() *string
	SetIndexMode(v string) *DescribeKnowledgeBaseAttributeResponseBody
	GetIndexMode() *string
	SetInheritSpaceStrategy(v bool) *DescribeKnowledgeBaseAttributeResponseBody
	GetInheritSpaceStrategy() *bool
	SetKnowledgeBaseId(v string) *DescribeKnowledgeBaseAttributeResponseBody
	GetKnowledgeBaseId() *string
	SetKnowledgeBaseType(v string) *DescribeKnowledgeBaseAttributeResponseBody
	GetKnowledgeBaseType() *string
	SetKnowledgeSpaceId(v string) *DescribeKnowledgeBaseAttributeResponseBody
	GetKnowledgeSpaceId() *string
	SetName(v string) *DescribeKnowledgeBaseAttributeResponseBody
	GetName() *string
	SetRequestId(v string) *DescribeKnowledgeBaseAttributeResponseBody
	GetRequestId() *string
	SetRerankModel(v string) *DescribeKnowledgeBaseAttributeResponseBody
	GetRerankModel() *string
	SetSearchMode(v string) *DescribeKnowledgeBaseAttributeResponseBody
	GetSearchMode() *string
	SetShardCount(v int32) *DescribeKnowledgeBaseAttributeResponseBody
	GetShardCount() *int32
	SetShardingStrategyConfig(v *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfig) *DescribeKnowledgeBaseAttributeResponseBody
	GetShardingStrategyConfig() *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfig
	SetSourceDeleteSyncEnabled(v bool) *DescribeKnowledgeBaseAttributeResponseBody
	GetSourceDeleteSyncEnabled() *bool
	SetStagingEnabled(v bool) *DescribeKnowledgeBaseAttributeResponseBody
	GetStagingEnabled() *bool
	SetStatus(v string) *DescribeKnowledgeBaseAttributeResponseBody
	GetStatus() *string
	SetTotalDocs(v int32) *DescribeKnowledgeBaseAttributeResponseBody
	GetTotalDocs() *int32
	SetTotalSizeBytes(v int64) *DescribeKnowledgeBaseAttributeResponseBody
	GetTotalSizeBytes() *int64
}

type DescribeKnowledgeBaseAttributeResponseBody struct {
	// The list of administrator accounts.
	Administrators []*string `json:"Administrators,omitempty" xml:"Administrators,omitempty" type:"Repeated"`
	// The number of associated AI applications.
	//
	// example:
	//
	// 2
	BindingAppCount *int32 `json:"BindingAppCount,omitempty" xml:"BindingAppCount,omitempty"`
	// The creation time. The time is displayed in ISO 8601 format in UTC (YYYY-MM-DDTHH:mm:ssZ).
	//
	// example:
	//
	// 2020-08-14T05:58:42Z
	CreationTime *string `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	// The description of the knowledge base.
	//
	// example:
	//
	// testDesc
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The vector dimensions.
	//
	// example:
	//
	// 1536
	EmbeddingDimension *int32 `json:"EmbeddingDimension,omitempty" xml:"EmbeddingDimension,omitempty"`
	// The name of the embedding model.
	//
	// example:
	//
	// text-embedding-v4
	EmbeddingModel *string `json:"EmbeddingModel,omitempty" xml:"EmbeddingModel,omitempty"`
	// The index mode. Valid values: shared (shared index) and dedicated (dedicated index).
	//
	// example:
	//
	// dedicated
	IndexMode *string `json:"IndexMode,omitempty" xml:"IndexMode,omitempty"`
	// Indicates whether the space chunking strategy is inherited.
	InheritSpaceStrategy *bool `json:"InheritSpaceStrategy,omitempty" xml:"InheritSpaceStrategy,omitempty"`
	// The unique identifier of the knowledge base.
	//
	// example:
	//
	// pkb-xxxxx
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
	// The type of the knowledge base. Valid values: PUBLIC and PERSONAL.
	//
	// example:
	//
	// PUBLIC
	KnowledgeBaseType *string `json:"KnowledgeBaseType,omitempty" xml:"KnowledgeBaseType,omitempty"`
	// The ID of the knowledge space.
	//
	// example:
	//
	// pks-xxxxxx
	KnowledgeSpaceId *string `json:"KnowledgeSpaceId,omitempty" xml:"KnowledgeSpaceId,omitempty"`
	// The name of the knowledge base.
	//
	// example:
	//
	// testName
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Id of the request
	//
	// example:
	//
	// E56531A4-E552-40BA-9C58-137B80******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The name of the reranking model.
	//
	// example:
	//
	// qwen3-vl-rerank
	RerankModel *string `json:"RerankModel,omitempty" xml:"RerankModel,omitempty"`
	// The search mode. Valid values:
	//
	// 	- balanced (default)
	//
	// 	- precise
	//
	// 	- semantic
	//
	// 	- knn
	//
	// 	- rrf
	//
	// example:
	//
	// balanced
	SearchMode *string `json:"SearchMode,omitempty" xml:"SearchMode,omitempty"`
	// The number of shards.
	//
	// example:
	//
	// 15
	ShardCount *int32 `json:"ShardCount,omitempty" xml:"ShardCount,omitempty"`
	// The default chunking strategy for the knowledge base. This parameter is empty when the space configuration is inherited.
	ShardingStrategyConfig *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfig `json:"ShardingStrategyConfig,omitempty" xml:"ShardingStrategyConfig,omitempty" type:"Struct"`
	// Specifies whether source deletion synchronization is enabled.
	//
	// example:
	//
	// false
	SourceDeleteSyncEnabled *bool `json:"SourceDeleteSyncEnabled,omitempty" xml:"SourceDeleteSyncEnabled,omitempty"`
	// Indicates whether staging audit is enabled.
	StagingEnabled *bool `json:"StagingEnabled,omitempty" xml:"StagingEnabled,omitempty"`
	// The status.
	//
	// example:
	//
	// Activation
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The total number of documents.
	//
	// example:
	//
	// 1
	TotalDocs *int32 `json:"TotalDocs,omitempty" xml:"TotalDocs,omitempty"`
	// The total size in bytes.
	//
	// example:
	//
	// 318881
	TotalSizeBytes *int64 `json:"TotalSizeBytes,omitempty" xml:"TotalSizeBytes,omitempty"`
}

func (s DescribeKnowledgeBaseAttributeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeKnowledgeBaseAttributeResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetAdministrators() []*string {
	return s.Administrators
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetBindingAppCount() *int32 {
	return s.BindingAppCount
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetCreationTime() *string {
	return s.CreationTime
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetDescription() *string {
	return s.Description
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetIndexMode() *string {
	return s.IndexMode
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetInheritSpaceStrategy() *bool {
	return s.InheritSpaceStrategy
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetKnowledgeBaseType() *string {
	return s.KnowledgeBaseType
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetKnowledgeSpaceId() *string {
	return s.KnowledgeSpaceId
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetName() *string {
	return s.Name
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetRerankModel() *string {
	return s.RerankModel
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetSearchMode() *string {
	return s.SearchMode
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetShardCount() *int32 {
	return s.ShardCount
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetShardingStrategyConfig() *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfig {
	return s.ShardingStrategyConfig
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetSourceDeleteSyncEnabled() *bool {
	return s.SourceDeleteSyncEnabled
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetStagingEnabled() *bool {
	return s.StagingEnabled
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetStatus() *string {
	return s.Status
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetTotalDocs() *int32 {
	return s.TotalDocs
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) GetTotalSizeBytes() *int64 {
	return s.TotalSizeBytes
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetAdministrators(v []*string) *DescribeKnowledgeBaseAttributeResponseBody {
	s.Administrators = v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetBindingAppCount(v int32) *DescribeKnowledgeBaseAttributeResponseBody {
	s.BindingAppCount = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetCreationTime(v string) *DescribeKnowledgeBaseAttributeResponseBody {
	s.CreationTime = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetDescription(v string) *DescribeKnowledgeBaseAttributeResponseBody {
	s.Description = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetEmbeddingDimension(v int32) *DescribeKnowledgeBaseAttributeResponseBody {
	s.EmbeddingDimension = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetEmbeddingModel(v string) *DescribeKnowledgeBaseAttributeResponseBody {
	s.EmbeddingModel = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetIndexMode(v string) *DescribeKnowledgeBaseAttributeResponseBody {
	s.IndexMode = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetInheritSpaceStrategy(v bool) *DescribeKnowledgeBaseAttributeResponseBody {
	s.InheritSpaceStrategy = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetKnowledgeBaseId(v string) *DescribeKnowledgeBaseAttributeResponseBody {
	s.KnowledgeBaseId = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetKnowledgeBaseType(v string) *DescribeKnowledgeBaseAttributeResponseBody {
	s.KnowledgeBaseType = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetKnowledgeSpaceId(v string) *DescribeKnowledgeBaseAttributeResponseBody {
	s.KnowledgeSpaceId = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetName(v string) *DescribeKnowledgeBaseAttributeResponseBody {
	s.Name = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetRequestId(v string) *DescribeKnowledgeBaseAttributeResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetRerankModel(v string) *DescribeKnowledgeBaseAttributeResponseBody {
	s.RerankModel = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetSearchMode(v string) *DescribeKnowledgeBaseAttributeResponseBody {
	s.SearchMode = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetShardCount(v int32) *DescribeKnowledgeBaseAttributeResponseBody {
	s.ShardCount = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetShardingStrategyConfig(v *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfig) *DescribeKnowledgeBaseAttributeResponseBody {
	s.ShardingStrategyConfig = v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetSourceDeleteSyncEnabled(v bool) *DescribeKnowledgeBaseAttributeResponseBody {
	s.SourceDeleteSyncEnabled = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetStagingEnabled(v bool) *DescribeKnowledgeBaseAttributeResponseBody {
	s.StagingEnabled = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetStatus(v string) *DescribeKnowledgeBaseAttributeResponseBody {
	s.Status = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetTotalDocs(v int32) *DescribeKnowledgeBaseAttributeResponseBody {
	s.TotalDocs = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) SetTotalSizeBytes(v int64) *DescribeKnowledgeBaseAttributeResponseBody {
	s.TotalSizeBytes = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBody) Validate() error {
	if s.ShardingStrategyConfig != nil {
		if err := s.ShardingStrategyConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfig struct {
	// The default chunking strategy. This strategy is used when no rules are matched.
	DefaultStrategy *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategy `json:"DefaultStrategy,omitempty" xml:"DefaultStrategy,omitempty" type:"Struct"`
	// The list of override rules matched in sequence.
	Rules []*DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRules `json:"Rules,omitempty" xml:"Rules,omitempty" type:"Repeated"`
}

func (s DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfig) String() string {
	return dara.Prettify(s)
}

func (s DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfig) GoString() string {
	return s.String()
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfig) GetDefaultStrategy() *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategy {
	return s.DefaultStrategy
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfig) GetRules() []*DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRules {
	return s.Rules
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfig) SetDefaultStrategy(v *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategy) *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfig {
	s.DefaultStrategy = v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfig) SetRules(v []*DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRules) *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfig {
	s.Rules = v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfig) Validate() error {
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

type DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategy struct {
	// The parameters of the default chunking strategy.
	Parameters *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategyParameters `json:"Parameters,omitempty" xml:"Parameters,omitempty" type:"Struct"`
	// The type of the default chunking strategy. Valid values: hybrid and hierarchical.
	//
	// example:
	//
	// hybrid
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategy) String() string {
	return dara.Prettify(s)
}

func (s DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategy) GoString() string {
	return s.String()
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategy) GetParameters() *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategyParameters {
	return s.Parameters
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategy) GetType() *string {
	return s.Type
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategy) SetParameters(v *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategyParameters) *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategy {
	s.Parameters = v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategy) SetType(v string) *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategy {
	s.Type = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategy) Validate() error {
	if s.Parameters != nil {
		if err := s.Parameters.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategyParameters struct {
	// The maximum number of tokens in a single chunk.
	//
	// example:
	//
	// 512
	MaxTokens *int32 `json:"MaxTokens,omitempty" xml:"MaxTokens,omitempty"`
	// Indicates whether to merge adjacent small chunks under the same heading.
	//
	// example:
	//
	// true
	MergePeers *bool `json:"MergePeers,omitempty" xml:"MergePeers,omitempty"`
}

func (s DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategyParameters) String() string {
	return dara.Prettify(s)
}

func (s DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategyParameters) GoString() string {
	return s.String()
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategyParameters) GetMaxTokens() *int32 {
	return s.MaxTokens
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategyParameters) GetMergePeers() *bool {
	return s.MergePeers
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategyParameters) SetMaxTokens(v int32) *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategyParameters {
	s.MaxTokens = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategyParameters) SetMergePeers(v bool) *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategyParameters {
	s.MergePeers = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigDefaultStrategyParameters) Validate() error {
	return dara.Validate(s)
}

type DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRules struct {
	// The match conditions for the override rule.
	Match *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesMatch `json:"Match,omitempty" xml:"Match,omitempty" type:"Struct"`
	// The chunking strategy used when a match is successful.
	Strategy *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategy `json:"Strategy,omitempty" xml:"Strategy,omitempty" type:"Struct"`
}

func (s DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRules) String() string {
	return dara.Prettify(s)
}

func (s DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRules) GoString() string {
	return s.String()
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRules) GetMatch() *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesMatch {
	return s.Match
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRules) GetStrategy() *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategy {
	return s.Strategy
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRules) SetMatch(v *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesMatch) *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRules {
	s.Match = v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRules) SetStrategy(v *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategy) *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRules {
	s.Strategy = v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRules) Validate() error {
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

type DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesMatch struct {
	// The content type. Currently, only table is supported.
	//
	// example:
	//
	// table
	ContentType *string `json:"ContentType,omitempty" xml:"ContentType,omitempty"`
}

func (s DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesMatch) String() string {
	return dara.Prettify(s)
}

func (s DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesMatch) GoString() string {
	return s.String()
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesMatch) GetContentType() *string {
	return s.ContentType
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesMatch) SetContentType(v string) *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesMatch {
	s.ContentType = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesMatch) Validate() error {
	return dara.Validate(s)
}

type DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategy struct {
	// The chunking strategy parameters used for the override rule.
	Parameters *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategyParameters `json:"Parameters,omitempty" xml:"Parameters,omitempty" type:"Struct"`
	// The type of the chunking strategy used after a rule is matched.
	//
	// example:
	//
	// hierarchical
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategy) String() string {
	return dara.Prettify(s)
}

func (s DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategy) GoString() string {
	return s.String()
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategy) GetParameters() *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategyParameters {
	return s.Parameters
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategy) GetType() *string {
	return s.Type
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategy) SetParameters(v *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategyParameters) *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategy {
	s.Parameters = v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategy) SetType(v string) *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategy {
	s.Type = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategy) Validate() error {
	if s.Parameters != nil {
		if err := s.Parameters.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategyParameters struct {
	// The Markdown table processing mode. Valid values: auto, on, and off.
	//
	// example:
	//
	// auto
	MarkdownTables *string `json:"MarkdownTables,omitempty" xml:"MarkdownTables,omitempty"`
	// The maximum number of tokens in a single chunk for the matched content.
	//
	// example:
	//
	// 512
	MaxTokens *int32 `json:"MaxTokens,omitempty" xml:"MaxTokens,omitempty"`
}

func (s DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategyParameters) String() string {
	return dara.Prettify(s)
}

func (s DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategyParameters) GoString() string {
	return s.String()
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategyParameters) GetMarkdownTables() *string {
	return s.MarkdownTables
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategyParameters) GetMaxTokens() *int32 {
	return s.MaxTokens
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategyParameters) SetMarkdownTables(v string) *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategyParameters {
	s.MarkdownTables = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategyParameters) SetMaxTokens(v int32) *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategyParameters {
	s.MaxTokens = &v
	return s
}

func (s *DescribeKnowledgeBaseAttributeResponseBodyShardingStrategyConfigRulesStrategyParameters) Validate() error {
	return dara.Validate(s)
}
