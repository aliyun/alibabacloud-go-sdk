// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateKnowledgeBaseRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAdministrators(v string) *UpdateKnowledgeBaseRequest
	GetAdministrators() *string
	SetDescription(v string) *UpdateKnowledgeBaseRequest
	GetDescription() *string
	SetInheritSpaceStrategy(v bool) *UpdateKnowledgeBaseRequest
	GetInheritSpaceStrategy() *bool
	SetKnowledgeBaseId(v string) *UpdateKnowledgeBaseRequest
	GetKnowledgeBaseId() *string
	SetName(v string) *UpdateKnowledgeBaseRequest
	GetName() *string
	SetRegionId(v string) *UpdateKnowledgeBaseRequest
	GetRegionId() *string
	SetSearchMode(v string) *UpdateKnowledgeBaseRequest
	GetSearchMode() *string
	SetShardingStrategyConfig(v *UpdateKnowledgeBaseRequestShardingStrategyConfig) *UpdateKnowledgeBaseRequest
	GetShardingStrategyConfig() *UpdateKnowledgeBaseRequestShardingStrategyConfig
	SetSourceDeleteSyncEnabled(v bool) *UpdateKnowledgeBaseRequest
	GetSourceDeleteSyncEnabled() *bool
	SetStagingEnabled(v bool) *UpdateKnowledgeBaseRequest
	GetStagingEnabled() *bool
}

type UpdateKnowledgeBaseRequest struct {
	// The JSON string array of PAS administrator account external IDs. The entire list is replaced when this parameter is provided, and the original list is retained when this parameter is omitted. An empty array [] clears explicit administrators without changing the owner of the personal knowledge base. Requires PolarRAG 1.0.13 or later.
	//
	// example:
	//
	// ["alice"]
	Administrators *string `json:"Administrators,omitempty" xml:"Administrators,omitempty"`
	// The description of the knowledge base.
	//
	// example:
	//
	// test desc
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether to inherit the space chunking strategy. Set this parameter to true to resume inheriting the space chunking strategy. In this case, you cannot specify ShardingStrategyConfig at the same time. If you explicitly set this parameter to false, you must specify ShardingStrategyConfig at the same time. Requires PolarRAG 1.0.16 or later.
	//
	// example:
	//
	// true
	InheritSpaceStrategy *bool `json:"InheritSpaceStrategy,omitempty" xml:"InheritSpaceStrategy,omitempty"`
	// The ID of the knowledge base to update. You can obtain the ID from the response of the CreateKnowledgeBase operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// pkb-xxxxx
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
	// The name of the knowledge base.
	//
	// example:
	//
	// testName
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The search mode. Valid values:
	//
	// 	- balanced: Balanced mode. This is the default value.
	//
	// 	- precise: Precise mode.
	//
	// 	- semantic: Semantic mode.
	//
	// 	- knn: KNN mode.
	//
	// 	- rrf: RRF fusion.
	//
	// example:
	//
	// balanced
	SearchMode *string `json:"SearchMode,omitempty" xml:"SearchMode,omitempty"`
	// The default chunking strategy configuration for the knowledge base. If this parameter and InheritSpaceStrategy are omitted, the existing chunking strategy is retained. Simple strategies and composite strategies that match by content type are supported. Requires PolarRAG 1.0.16 or later.
	//
	// example:
	//
	// {"DefaultStrategy":{"Type":"hybrid"}}
	ShardingStrategyConfig *UpdateKnowledgeBaseRequestShardingStrategyConfig `json:"ShardingStrategyConfig,omitempty" xml:"ShardingStrategyConfig,omitempty" type:"Struct"`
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

func (s UpdateKnowledgeBaseRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequest) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequest) GetAdministrators() *string {
	return s.Administrators
}

func (s *UpdateKnowledgeBaseRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateKnowledgeBaseRequest) GetInheritSpaceStrategy() *bool {
	return s.InheritSpaceStrategy
}

func (s *UpdateKnowledgeBaseRequest) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *UpdateKnowledgeBaseRequest) GetName() *string {
	return s.Name
}

func (s *UpdateKnowledgeBaseRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *UpdateKnowledgeBaseRequest) GetSearchMode() *string {
	return s.SearchMode
}

func (s *UpdateKnowledgeBaseRequest) GetShardingStrategyConfig() *UpdateKnowledgeBaseRequestShardingStrategyConfig {
	return s.ShardingStrategyConfig
}

func (s *UpdateKnowledgeBaseRequest) GetSourceDeleteSyncEnabled() *bool {
	return s.SourceDeleteSyncEnabled
}

func (s *UpdateKnowledgeBaseRequest) GetStagingEnabled() *bool {
	return s.StagingEnabled
}

func (s *UpdateKnowledgeBaseRequest) SetAdministrators(v string) *UpdateKnowledgeBaseRequest {
	s.Administrators = &v
	return s
}

func (s *UpdateKnowledgeBaseRequest) SetDescription(v string) *UpdateKnowledgeBaseRequest {
	s.Description = &v
	return s
}

func (s *UpdateKnowledgeBaseRequest) SetInheritSpaceStrategy(v bool) *UpdateKnowledgeBaseRequest {
	s.InheritSpaceStrategy = &v
	return s
}

func (s *UpdateKnowledgeBaseRequest) SetKnowledgeBaseId(v string) *UpdateKnowledgeBaseRequest {
	s.KnowledgeBaseId = &v
	return s
}

func (s *UpdateKnowledgeBaseRequest) SetName(v string) *UpdateKnowledgeBaseRequest {
	s.Name = &v
	return s
}

func (s *UpdateKnowledgeBaseRequest) SetRegionId(v string) *UpdateKnowledgeBaseRequest {
	s.RegionId = &v
	return s
}

func (s *UpdateKnowledgeBaseRequest) SetSearchMode(v string) *UpdateKnowledgeBaseRequest {
	s.SearchMode = &v
	return s
}

func (s *UpdateKnowledgeBaseRequest) SetShardingStrategyConfig(v *UpdateKnowledgeBaseRequestShardingStrategyConfig) *UpdateKnowledgeBaseRequest {
	s.ShardingStrategyConfig = v
	return s
}

func (s *UpdateKnowledgeBaseRequest) SetSourceDeleteSyncEnabled(v bool) *UpdateKnowledgeBaseRequest {
	s.SourceDeleteSyncEnabled = &v
	return s
}

func (s *UpdateKnowledgeBaseRequest) SetStagingEnabled(v bool) *UpdateKnowledgeBaseRequest {
	s.StagingEnabled = &v
	return s
}

func (s *UpdateKnowledgeBaseRequest) Validate() error {
	if s.ShardingStrategyConfig != nil {
		if err := s.ShardingStrategyConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateKnowledgeBaseRequestShardingStrategyConfig struct {
	// Required when ShardingStrategyConfig is provided. This strategy is used when no rules are matched.
	DefaultStrategy *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy `json:"DefaultStrategy,omitempty" xml:"DefaultStrategy,omitempty" type:"Struct"`
	// The optional list of override rules. Currently, a maximum of one rule is supported. Each rule must specify both Match and Strategy.
	Rules []*UpdateKnowledgeBaseRequestShardingStrategyConfigRules `json:"Rules,omitempty" xml:"Rules,omitempty" type:"Repeated"`
}

func (s UpdateKnowledgeBaseRequestShardingStrategyConfig) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestShardingStrategyConfig) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfig) GetDefaultStrategy() *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy {
	return s.DefaultStrategy
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfig) GetRules() []*UpdateKnowledgeBaseRequestShardingStrategyConfigRules {
	return s.Rules
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfig) SetDefaultStrategy(v *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy) *UpdateKnowledgeBaseRequestShardingStrategyConfig {
	s.DefaultStrategy = v
	return s
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfig) SetRules(v []*UpdateKnowledgeBaseRequestShardingStrategyConfigRules) *UpdateKnowledgeBaseRequestShardingStrategyConfig {
	s.Rules = v
	return s
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfig) Validate() error {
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

type UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy struct {
	// The default chunking strategy parameters. You can specify MaxTokens and MergePeers only when Type is set to hybrid.
	Parameters *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters `json:"Parameters,omitempty" xml:"Parameters,omitempty" type:"Struct"`
	// Required when DefaultStrategy is provided. Valid values: hybrid and hierarchical.
	//
	// example:
	//
	// hybrid
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy) GetParameters() *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters {
	return s.Parameters
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy) GetType() *string {
	return s.Type
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy) SetParameters(v *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters) *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy {
	s.Parameters = v
	return s
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy) SetType(v string) *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy {
	s.Type = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategy) Validate() error {
	if s.Parameters != nil {
		if err := s.Parameters.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters struct {
	// The maximum number of tokens per chunk. The value must be a positive integer.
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

func (s UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters) GetMaxTokens() *int32 {
	return s.MaxTokens
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters) GetMergePeers() *bool {
	return s.MergePeers
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters) SetMaxTokens(v int32) *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters {
	s.MaxTokens = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters) SetMergePeers(v bool) *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters {
	s.MergePeers = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigDefaultStrategyParameters) Validate() error {
	return dara.Validate(s)
}

type UpdateKnowledgeBaseRequestShardingStrategyConfigRules struct {
	// Required when a rule is provided. Matches table content based on exact match of the content type.
	Match *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesMatch `json:"Match,omitempty" xml:"Match,omitempty" type:"Struct"`
	// Required when a rule is provided. This strategy is used after a successful match.
	Strategy *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy `json:"Strategy,omitempty" xml:"Strategy,omitempty" type:"Struct"`
}

func (s UpdateKnowledgeBaseRequestShardingStrategyConfigRules) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestShardingStrategyConfigRules) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRules) GetMatch() *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesMatch {
	return s.Match
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRules) GetStrategy() *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy {
	return s.Strategy
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRules) SetMatch(v *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesMatch) *UpdateKnowledgeBaseRequestShardingStrategyConfigRules {
	s.Match = v
	return s
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRules) SetStrategy(v *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy) *UpdateKnowledgeBaseRequestShardingStrategyConfigRules {
	s.Strategy = v
	return s
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRules) Validate() error {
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

type UpdateKnowledgeBaseRequestShardingStrategyConfigRulesMatch struct {
	// Required when Match is provided. Currently, only table is supported.
	//
	// example:
	//
	// table
	ContentType *string `json:"ContentType,omitempty" xml:"ContentType,omitempty"`
}

func (s UpdateKnowledgeBaseRequestShardingStrategyConfigRulesMatch) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestShardingStrategyConfigRulesMatch) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesMatch) GetContentType() *string {
	return s.ContentType
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesMatch) SetContentType(v string) *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesMatch {
	s.ContentType = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesMatch) Validate() error {
	return dara.Validate(s)
}

type UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy struct {
	// The chunking strategy parameters for the override rule. You can specify MaxTokens only when Type is set to hybrid. Valid values for MarkdownTables: auto, on, and off.
	Parameters *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters `json:"Parameters,omitempty" xml:"Parameters,omitempty" type:"Struct"`
	// Required when Strategy is provided. Valid values: hybrid and hierarchical.
	//
	// example:
	//
	// hierarchical
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy) GetParameters() *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters {
	return s.Parameters
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy) GetType() *string {
	return s.Type
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy) SetParameters(v *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters) *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy {
	s.Parameters = v
	return s
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy) SetType(v string) *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy {
	s.Type = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategy) Validate() error {
	if s.Parameters != nil {
		if err := s.Parameters.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters struct {
	// The Markdown table processing mode. Valid values: auto, on, and off.
	//
	// example:
	//
	// auto
	MarkdownTables *string `json:"MarkdownTables,omitempty" xml:"MarkdownTables,omitempty"`
	// The maximum number of tokens per chunk for matched content. The value must be a positive integer.
	//
	// example:
	//
	// 512
	MaxTokens *int32 `json:"MaxTokens,omitempty" xml:"MaxTokens,omitempty"`
}

func (s UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters) GetMarkdownTables() *string {
	return s.MarkdownTables
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters) GetMaxTokens() *int32 {
	return s.MaxTokens
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters) SetMarkdownTables(v string) *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters {
	s.MarkdownTables = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters) SetMaxTokens(v int32) *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters {
	s.MaxTokens = &v
	return s
}

func (s *UpdateKnowledgeBaseRequestShardingStrategyConfigRulesStrategyParameters) Validate() error {
	return dara.Validate(s)
}
