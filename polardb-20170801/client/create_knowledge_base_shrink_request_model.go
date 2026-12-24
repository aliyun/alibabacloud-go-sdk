// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateKnowledgeBaseShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAdministrators(v string) *CreateKnowledgeBaseShrinkRequest
	GetAdministrators() *string
	SetDescription(v string) *CreateKnowledgeBaseShrinkRequest
	GetDescription() *string
	SetEmbeddingDimension(v int32) *CreateKnowledgeBaseShrinkRequest
	GetEmbeddingDimension() *int32
	SetEmbeddingModel(v string) *CreateKnowledgeBaseShrinkRequest
	GetEmbeddingModel() *string
	SetIndexMode(v string) *CreateKnowledgeBaseShrinkRequest
	GetIndexMode() *string
	SetKnowledgeBaseType(v string) *CreateKnowledgeBaseShrinkRequest
	GetKnowledgeBaseType() *string
	SetKnowledgeSpaceId(v string) *CreateKnowledgeBaseShrinkRequest
	GetKnowledgeSpaceId() *string
	SetName(v string) *CreateKnowledgeBaseShrinkRequest
	GetName() *string
	SetRegionId(v string) *CreateKnowledgeBaseShrinkRequest
	GetRegionId() *string
	SetRerankModel(v string) *CreateKnowledgeBaseShrinkRequest
	GetRerankModel() *string
	SetSearchMode(v string) *CreateKnowledgeBaseShrinkRequest
	GetSearchMode() *string
	SetShardingStrategyConfigShrink(v string) *CreateKnowledgeBaseShrinkRequest
	GetShardingStrategyConfigShrink() *string
	SetSourceDeleteSyncEnabled(v bool) *CreateKnowledgeBaseShrinkRequest
	GetSourceDeleteSyncEnabled() *bool
	SetStagingEnabled(v bool) *CreateKnowledgeBaseShrinkRequest
	GetStagingEnabled() *bool
}

type CreateKnowledgeBaseShrinkRequest struct {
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

func (s CreateKnowledgeBaseShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateKnowledgeBaseShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateKnowledgeBaseShrinkRequest) GetAdministrators() *string {
	return s.Administrators
}

func (s *CreateKnowledgeBaseShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateKnowledgeBaseShrinkRequest) GetEmbeddingDimension() *int32 {
	return s.EmbeddingDimension
}

func (s *CreateKnowledgeBaseShrinkRequest) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *CreateKnowledgeBaseShrinkRequest) GetIndexMode() *string {
	return s.IndexMode
}

func (s *CreateKnowledgeBaseShrinkRequest) GetKnowledgeBaseType() *string {
	return s.KnowledgeBaseType
}

func (s *CreateKnowledgeBaseShrinkRequest) GetKnowledgeSpaceId() *string {
	return s.KnowledgeSpaceId
}

func (s *CreateKnowledgeBaseShrinkRequest) GetName() *string {
	return s.Name
}

func (s *CreateKnowledgeBaseShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateKnowledgeBaseShrinkRequest) GetRerankModel() *string {
	return s.RerankModel
}

func (s *CreateKnowledgeBaseShrinkRequest) GetSearchMode() *string {
	return s.SearchMode
}

func (s *CreateKnowledgeBaseShrinkRequest) GetShardingStrategyConfigShrink() *string {
	return s.ShardingStrategyConfigShrink
}

func (s *CreateKnowledgeBaseShrinkRequest) GetSourceDeleteSyncEnabled() *bool {
	return s.SourceDeleteSyncEnabled
}

func (s *CreateKnowledgeBaseShrinkRequest) GetStagingEnabled() *bool {
	return s.StagingEnabled
}

func (s *CreateKnowledgeBaseShrinkRequest) SetAdministrators(v string) *CreateKnowledgeBaseShrinkRequest {
	s.Administrators = &v
	return s
}

func (s *CreateKnowledgeBaseShrinkRequest) SetDescription(v string) *CreateKnowledgeBaseShrinkRequest {
	s.Description = &v
	return s
}

func (s *CreateKnowledgeBaseShrinkRequest) SetEmbeddingDimension(v int32) *CreateKnowledgeBaseShrinkRequest {
	s.EmbeddingDimension = &v
	return s
}

func (s *CreateKnowledgeBaseShrinkRequest) SetEmbeddingModel(v string) *CreateKnowledgeBaseShrinkRequest {
	s.EmbeddingModel = &v
	return s
}

func (s *CreateKnowledgeBaseShrinkRequest) SetIndexMode(v string) *CreateKnowledgeBaseShrinkRequest {
	s.IndexMode = &v
	return s
}

func (s *CreateKnowledgeBaseShrinkRequest) SetKnowledgeBaseType(v string) *CreateKnowledgeBaseShrinkRequest {
	s.KnowledgeBaseType = &v
	return s
}

func (s *CreateKnowledgeBaseShrinkRequest) SetKnowledgeSpaceId(v string) *CreateKnowledgeBaseShrinkRequest {
	s.KnowledgeSpaceId = &v
	return s
}

func (s *CreateKnowledgeBaseShrinkRequest) SetName(v string) *CreateKnowledgeBaseShrinkRequest {
	s.Name = &v
	return s
}

func (s *CreateKnowledgeBaseShrinkRequest) SetRegionId(v string) *CreateKnowledgeBaseShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *CreateKnowledgeBaseShrinkRequest) SetRerankModel(v string) *CreateKnowledgeBaseShrinkRequest {
	s.RerankModel = &v
	return s
}

func (s *CreateKnowledgeBaseShrinkRequest) SetSearchMode(v string) *CreateKnowledgeBaseShrinkRequest {
	s.SearchMode = &v
	return s
}

func (s *CreateKnowledgeBaseShrinkRequest) SetShardingStrategyConfigShrink(v string) *CreateKnowledgeBaseShrinkRequest {
	s.ShardingStrategyConfigShrink = &v
	return s
}

func (s *CreateKnowledgeBaseShrinkRequest) SetSourceDeleteSyncEnabled(v bool) *CreateKnowledgeBaseShrinkRequest {
	s.SourceDeleteSyncEnabled = &v
	return s
}

func (s *CreateKnowledgeBaseShrinkRequest) SetStagingEnabled(v bool) *CreateKnowledgeBaseShrinkRequest {
	s.StagingEnabled = &v
	return s
}

func (s *CreateKnowledgeBaseShrinkRequest) Validate() error {
	return dara.Validate(s)
}
