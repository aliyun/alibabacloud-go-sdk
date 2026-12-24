// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateKnowledgeBaseShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAdministrators(v string) *UpdateKnowledgeBaseShrinkRequest
	GetAdministrators() *string
	SetDescription(v string) *UpdateKnowledgeBaseShrinkRequest
	GetDescription() *string
	SetInheritSpaceStrategy(v bool) *UpdateKnowledgeBaseShrinkRequest
	GetInheritSpaceStrategy() *bool
	SetKnowledgeBaseId(v string) *UpdateKnowledgeBaseShrinkRequest
	GetKnowledgeBaseId() *string
	SetName(v string) *UpdateKnowledgeBaseShrinkRequest
	GetName() *string
	SetRegionId(v string) *UpdateKnowledgeBaseShrinkRequest
	GetRegionId() *string
	SetSearchMode(v string) *UpdateKnowledgeBaseShrinkRequest
	GetSearchMode() *string
	SetShardingStrategyConfigShrink(v string) *UpdateKnowledgeBaseShrinkRequest
	GetShardingStrategyConfigShrink() *string
	SetSourceDeleteSyncEnabled(v bool) *UpdateKnowledgeBaseShrinkRequest
	GetSourceDeleteSyncEnabled() *bool
	SetStagingEnabled(v bool) *UpdateKnowledgeBaseShrinkRequest
	GetStagingEnabled() *bool
}

type UpdateKnowledgeBaseShrinkRequest struct {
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
	ShardingStrategyConfigShrink *string `json:"ShardingStrategyConfig,omitempty" xml:"ShardingStrategyConfig,omitempty"`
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

func (s UpdateKnowledgeBaseShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateKnowledgeBaseShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateKnowledgeBaseShrinkRequest) GetAdministrators() *string {
	return s.Administrators
}

func (s *UpdateKnowledgeBaseShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateKnowledgeBaseShrinkRequest) GetInheritSpaceStrategy() *bool {
	return s.InheritSpaceStrategy
}

func (s *UpdateKnowledgeBaseShrinkRequest) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *UpdateKnowledgeBaseShrinkRequest) GetName() *string {
	return s.Name
}

func (s *UpdateKnowledgeBaseShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *UpdateKnowledgeBaseShrinkRequest) GetSearchMode() *string {
	return s.SearchMode
}

func (s *UpdateKnowledgeBaseShrinkRequest) GetShardingStrategyConfigShrink() *string {
	return s.ShardingStrategyConfigShrink
}

func (s *UpdateKnowledgeBaseShrinkRequest) GetSourceDeleteSyncEnabled() *bool {
	return s.SourceDeleteSyncEnabled
}

func (s *UpdateKnowledgeBaseShrinkRequest) GetStagingEnabled() *bool {
	return s.StagingEnabled
}

func (s *UpdateKnowledgeBaseShrinkRequest) SetAdministrators(v string) *UpdateKnowledgeBaseShrinkRequest {
	s.Administrators = &v
	return s
}

func (s *UpdateKnowledgeBaseShrinkRequest) SetDescription(v string) *UpdateKnowledgeBaseShrinkRequest {
	s.Description = &v
	return s
}

func (s *UpdateKnowledgeBaseShrinkRequest) SetInheritSpaceStrategy(v bool) *UpdateKnowledgeBaseShrinkRequest {
	s.InheritSpaceStrategy = &v
	return s
}

func (s *UpdateKnowledgeBaseShrinkRequest) SetKnowledgeBaseId(v string) *UpdateKnowledgeBaseShrinkRequest {
	s.KnowledgeBaseId = &v
	return s
}

func (s *UpdateKnowledgeBaseShrinkRequest) SetName(v string) *UpdateKnowledgeBaseShrinkRequest {
	s.Name = &v
	return s
}

func (s *UpdateKnowledgeBaseShrinkRequest) SetRegionId(v string) *UpdateKnowledgeBaseShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *UpdateKnowledgeBaseShrinkRequest) SetSearchMode(v string) *UpdateKnowledgeBaseShrinkRequest {
	s.SearchMode = &v
	return s
}

func (s *UpdateKnowledgeBaseShrinkRequest) SetShardingStrategyConfigShrink(v string) *UpdateKnowledgeBaseShrinkRequest {
	s.ShardingStrategyConfigShrink = &v
	return s
}

func (s *UpdateKnowledgeBaseShrinkRequest) SetSourceDeleteSyncEnabled(v bool) *UpdateKnowledgeBaseShrinkRequest {
	s.SourceDeleteSyncEnabled = &v
	return s
}

func (s *UpdateKnowledgeBaseShrinkRequest) SetStagingEnabled(v bool) *UpdateKnowledgeBaseShrinkRequest {
	s.StagingEnabled = &v
	return s
}

func (s *UpdateKnowledgeBaseShrinkRequest) Validate() error {
	return dara.Validate(s)
}
