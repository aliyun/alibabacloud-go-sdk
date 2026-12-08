// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDocumentCollectionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlgorithm(v string) *CreateDocumentCollectionRequest
	GetAlgorithm() *string
	SetCollection(v string) *CreateDocumentCollectionRequest
	GetCollection() *string
	SetDBInstanceId(v string) *CreateDocumentCollectionRequest
	GetDBInstanceId() *string
	SetDimension(v int32) *CreateDocumentCollectionRequest
	GetDimension() *int32
	SetEmbeddingModel(v string) *CreateDocumentCollectionRequest
	GetEmbeddingModel() *string
	SetEnableGraph(v bool) *CreateDocumentCollectionRequest
	GetEnableGraph() *bool
	SetEntityTypes(v []*string) *CreateDocumentCollectionRequest
	GetEntityTypes() []*string
	SetExternalStorage(v int32) *CreateDocumentCollectionRequest
	GetExternalStorage() *int32
	SetFullTextRetrievalFields(v string) *CreateDocumentCollectionRequest
	GetFullTextRetrievalFields() *string
	SetHnswEfConstruction(v string) *CreateDocumentCollectionRequest
	GetHnswEfConstruction() *string
	SetHnswM(v int32) *CreateDocumentCollectionRequest
	GetHnswM() *int32
	SetLLMModel(v string) *CreateDocumentCollectionRequest
	GetLLMModel() *string
	SetLanguage(v string) *CreateDocumentCollectionRequest
	GetLanguage() *string
	SetManagerAccount(v string) *CreateDocumentCollectionRequest
	GetManagerAccount() *string
	SetManagerAccountPassword(v string) *CreateDocumentCollectionRequest
	GetManagerAccountPassword() *string
	SetMetadata(v string) *CreateDocumentCollectionRequest
	GetMetadata() *string
	SetMetadataIndices(v string) *CreateDocumentCollectionRequest
	GetMetadataIndices() *string
	SetMetrics(v string) *CreateDocumentCollectionRequest
	GetMetrics() *string
	SetNamespace(v string) *CreateDocumentCollectionRequest
	GetNamespace() *string
	SetOwnerId(v int64) *CreateDocumentCollectionRequest
	GetOwnerId() *int64
	SetParser(v string) *CreateDocumentCollectionRequest
	GetParser() *string
	SetPqEnable(v int32) *CreateDocumentCollectionRequest
	GetPqEnable() *int32
	SetRegionId(v string) *CreateDocumentCollectionRequest
	GetRegionId() *string
	SetRelationshipTypes(v []*string) *CreateDocumentCollectionRequest
	GetRelationshipTypes() []*string
	SetSparseRetrievalFields(v string) *CreateDocumentCollectionRequest
	GetSparseRetrievalFields() *string
	SetSparseVectorIndexConfig(v *CreateDocumentCollectionRequestSparseVectorIndexConfig) *CreateDocumentCollectionRequest
	GetSparseVectorIndexConfig() *CreateDocumentCollectionRequestSparseVectorIndexConfig
	SetSupportSparse(v bool) *CreateDocumentCollectionRequest
	GetSupportSparse() *bool
	SetVectorIndexConfig(v *CreateDocumentCollectionRequestVectorIndexConfig) *CreateDocumentCollectionRequest
	GetVectorIndexConfig() *CreateDocumentCollectionRequestVectorIndexConfig
}

type CreateDocumentCollectionRequest struct {
	// The vector index algorithm.
	//
	// Valid values:
	//
	// - hnswflat: HNSW index without quantization compression (default).
	//
	// - novam: Graph index without quantization compression, suitable for high-performance scenarios such as real-time recommendation.
	//
	// - novad: Partitioned index with RaBitQ quantization, suitable for large-scale, low-cost retrieval scenarios.
	//
	// example:
	//
	// hnswflat
	Algorithm *string `json:"Algorithm,omitempty" xml:"Algorithm,omitempty"`
	// The name of the document library to be created.
	//
	// > The name must comply with PostgreSQL object naming limits.
	//
	// This parameter is required.
	//
	// example:
	//
	// document
	Collection *string `json:"Collection,omitempty" xml:"Collection,omitempty"`
	// The instance ID.
	//
	// > You can call the [DescribeDBInstances](https://help.aliyun.com/document_detail/86911.html) operation to query the details of all AnalyticDB for PostgreSQL instances in a specific region, including the instance IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// gp-xxxxxxxxx
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The vector dimensions. The default value is the dimension supported by the vectorization algorithm.
	//
	// example:
	//
	// 1024
	Dimension *int32 `json:"Dimension,omitempty" xml:"Dimension,omitempty"`
	// The vectorization algorithm. Default value: text-embedding-v3.
	//
	// > Supported algorithms:
	//
	// > - text-embedding-v3 (recommended, default): 1024, 768, or 512 dimensions.
	//
	// > - multimodal-embedding-v1 (recommended): 1024 dimensions, multimodal embedding algorithm.
	//
	// > - text-embedding-v1: 1536 dimensions.
	//
	// > - text-embedding-v2: 1536 dimensions.
	//
	// > - text2vec (not recommended): 1024 dimensions.
	//
	// > - m3e-base (not recommended): 768 dimensions.
	//
	// > - m3e-small (not recommended): 512 dimensions.
	//
	// > - clip-vit-b-32 (not recommended): CLIP ViT-B/32 model, 512 dimensions, image vectorization algorithm.
	//
	// > - clip-vit-b-16 (not recommended): CLIP ViT-B/16 model, 512 dimensions, image vectorization algorithm.
	//
	// > - clip-vit-l-14 (not recommended): CLIP ViT-L/14 model, 768 dimensions, image vectorization algorithm.
	//
	// > - clip-vit-l-14-336px (not recommended): CLIP ViT-L/14@336px model, 768 dimensions, image vectorization algorithm.
	//
	// > - clip-rn50 (not recommended): CLIP RN50 model, 1024 dimensions, image vectorization algorithm.
	//
	// > - clip-rn101 (not recommended): CLIP RN101 model, 512 dimensions, image vectorization algorithm.
	//
	// > - clip-rn50x4 (not recommended): CLIP RN50x4 model, 640 dimensions, image vectorization algorithm.
	//
	// > - clip-rn50x16 (not recommended): CLIP RN50x16 model, 768 dimensions, image vectorization algorithm.
	//
	// > - clip-rn50x64 (not recommended): CLIP RN50x64 model, 1024 dimensions, image vectorization algorithm.
	//
	// example:
	//
	// text-embedding-v1
	EmbeddingModel *string `json:"EmbeddingModel,omitempty" xml:"EmbeddingModel,omitempty"`
	// Specifies whether to enable knowledge graph construction. Default value: false.
	//
	// > Before you use this parameter, the instance must be upgraded to a version that supports the graph engine. (During the public preview, submit a ticket to upgrade the version.)
	//
	// example:
	//
	// true
	EnableGraph *bool `json:"EnableGraph,omitempty" xml:"EnableGraph,omitempty"`
	// The list of entity types.
	//
	// > This parameter is required when knowledge graph construction is enabled.
	EntityTypes []*string `json:"EntityTypes,omitempty" xml:"EntityTypes,omitempty" type:"Repeated"`
	// Specifies whether to use mmap to build the HNSW index. Default value: 0. If data deletion is not required and high data upload speed is required, we recommend that you set this parameter to 1.
	//
	// Valid values:
	//
	// - 0: Uses segment-page storage to build the index by default. This mode can use shared_buffer in PostgreSQL for caching and supports operations such as deletion and updates.
	//
	// - 1: Uses mmap to build the index. This mode does not support operations such as deletion and updates.
	//
	// 	Notice: The ExternalStorage parameter is supported only in V6.0. It is not supported in V7.0.</notice>
	//
	// example:
	//
	// 0
	ExternalStorage *int32 `json:"ExternalStorage,omitempty" xml:"ExternalStorage,omitempty"`
	// The fields used for full-text retrieval. Separate multiple fields with commas (,). The fields must be keys defined in Metadata.
	//
	// example:
	//
	// title,page
	FullTextRetrievalFields *string `json:"FullTextRetrievalFields,omitempty" xml:"FullTextRetrievalFields,omitempty"`
	// The size of the candidate set when the HNSW algorithm builds the index. The value must be greater than or equal to 2*HNSW_M.
	//
	// > Valid values:
	//
	// > - AnalyticDB for PostgreSQL V6.0 instances: 40 to 4000.
	//
	// > - AnalyticDB for PostgreSQL V7.0 instances: 4 to 1000. Default value: 64.
	//
	// example:
	//
	// 128
	HnswEfConstruction *string `json:"HnswEfConstruction,omitempty" xml:"HnswEfConstruction,omitempty"`
	// The maximum number of neighbors in the HNSW algorithm. The operation automatically sets this value based on the vector dimensions. Manual configuration is generally not required.
	//
	// > Valid values:
	//
	// > - AnalyticDB for PostgreSQL V6.0 instances: 1 to 1000.
	//
	// > - AnalyticDB for PostgreSQL V7.0 instances: 2 to 100. Default value: 16.
	//
	// > Recommended settings based on vector dimensions:
	//
	// > - Less than or equal to 384: 16.
	//
	// > - Greater than 384 and less than or equal to 768: 32.
	//
	// > - Greater than 768 and less than or equal to 1024: 64.
	//
	// > - Greater than 1024: 128.
	//
	// example:
	//
	// 64
	HnswM *int32 `json:"HnswM,omitempty" xml:"HnswM,omitempty"`
	// The name of the LLM model. Valid values:
	//
	// - knowledge-extract-standard: Default value.
	//
	// - knowledge-extract-mini
	//
	// > This parameter takes effect only when knowledge graph construction is enabled.
	//
	// example:
	//
	// knowledge-extract-standard
	LLMModel *string `json:"LLMModel,omitempty" xml:"LLMModel,omitempty"`
	// The language used to construct the knowledge graph. Valid values:
	//
	// - Simplified Chinese: Simplified Chinese. Default value.
	//
	// - English: English.
	//
	// > This parameter takes effect only when knowledge graph construction is enabled.
	//
	// example:
	//
	// Simplified Chinese
	Language *string `json:"Language,omitempty" xml:"Language,omitempty"`
	// The name of the administrator account that has the rds_superuser permission.
	//
	// > You can create an account in the console by navigating to Account Management, or call the [CreateAccount](https://help.aliyun.com/document_detail/2361789.html) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// testaccount
	ManagerAccount *string `json:"ManagerAccount,omitempty" xml:"ManagerAccount,omitempty"`
	// The password of the administrator account.
	//
	// This parameter is required.
	//
	// example:
	//
	// testpassword
	ManagerAccountPassword *string `json:"ManagerAccountPassword,omitempty" xml:"ManagerAccountPassword,omitempty"`
	// The metadata of the vector data, which is a JSON string in MAP format. The key represents the field name, and the value represents the data type.
	//
	// > Supported data types:
	//
	// > - For the list of data types, see [Data types](https://help.aliyun.com/document_detail/424383.html).
	//
	// > - The money type is not supported.
	//
	// 	Warning: The id, vector, doc_name, content, loader_metadata, source, and to_tsvector fields are reserved and cannot be used.</warning>
	//
	// example:
	//
	// {"title":"text","page":"int"}
	Metadata *string `json:"Metadata,omitempty" xml:"Metadata,omitempty"`
	// The scalar index fields. Separate multiple fields with commas (,). The fields must be keys defined in Metadata.
	//
	// example:
	//
	// title
	MetadataIndices *string `json:"MetadataIndices,omitempty" xml:"MetadataIndices,omitempty"`
	// The method used to build the vector index.
	//
	// Valid values:
	//
	// - **l2**: Euclidean distance.
	//
	// - **ip**: Dot product (inner product) distance.
	//
	// - **cosine*	- (default): Cosine similarity.
	//
	// example:
	//
	// cosine
	Metrics *string `json:"Metrics,omitempty" xml:"Metrics,omitempty"`
	// The namespace. Default value: public.
	//
	// > You can call the [CreateNamespace](https://help.aliyun.com/document_detail/2401495.html) operation to create a namespace, or call the [ListNamespaces](https://help.aliyun.com/document_detail/2401502.html) operation to view the namespace list.
	//
	// example:
	//
	// mynamespace
	Namespace *string `json:"Namespace,omitempty" xml:"Namespace,omitempty"`
	OwnerId   *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The tokenizer used for full-text retrieval. Default value: zh_cn.
	//
	// example:
	//
	// zh_cn
	Parser *string `json:"Parser,omitempty" xml:"Parser,omitempty"`
	// Specifies whether to enable the Product Quantization (PQ) algorithm to accelerate the index. We recommend that you enable this feature when the data volume exceeds 500,000. Valid values:
	//
	// - 0: Disabled.
	//
	// - 1: Enabled (default).
	//
	// example:
	//
	// 1
	PqEnable *int32 `json:"PqEnable,omitempty" xml:"PqEnable,omitempty"`
	// The region ID of the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The list of relationship edge types.
	//
	// > This parameter is required when knowledge graph construction is enabled.
	RelationshipTypes []*string `json:"RelationshipTypes,omitempty" xml:"RelationshipTypes,omitempty" type:"Repeated"`
	// The metadata fields used to construct sparse vectors. Separate multiple fields with commas (,). The fields must be keys defined in Metadata.
	//
	// example:
	//
	// title,abstract
	SparseRetrievalFields *string `json:"SparseRetrievalFields,omitempty" xml:"SparseRetrievalFields,omitempty"`
	// The sparse vector index configuration. If this parameter is passed, a sparse vector index is created.
	SparseVectorIndexConfig *CreateDocumentCollectionRequestSparseVectorIndexConfig `json:"SparseVectorIndexConfig,omitempty" xml:"SparseVectorIndexConfig,omitempty" type:"Struct"`
	// Specifies whether to support sparse vectors. Default value: false.
	//
	// example:
	//
	// true
	SupportSparse *bool `json:"SupportSparse,omitempty" xml:"SupportSparse,omitempty"`
	// The dense vector index configuration.
	VectorIndexConfig *CreateDocumentCollectionRequestVectorIndexConfig `json:"VectorIndexConfig,omitempty" xml:"VectorIndexConfig,omitempty" type:"Struct"`
}

func (s CreateDocumentCollectionRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDocumentCollectionRequest) GoString() string {
	return s.String()
}

func (s *CreateDocumentCollectionRequest) GetAlgorithm() *string {
	return s.Algorithm
}

func (s *CreateDocumentCollectionRequest) GetCollection() *string {
	return s.Collection
}

func (s *CreateDocumentCollectionRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *CreateDocumentCollectionRequest) GetDimension() *int32 {
	return s.Dimension
}

func (s *CreateDocumentCollectionRequest) GetEmbeddingModel() *string {
	return s.EmbeddingModel
}

func (s *CreateDocumentCollectionRequest) GetEnableGraph() *bool {
	return s.EnableGraph
}

func (s *CreateDocumentCollectionRequest) GetEntityTypes() []*string {
	return s.EntityTypes
}

func (s *CreateDocumentCollectionRequest) GetExternalStorage() *int32 {
	return s.ExternalStorage
}

func (s *CreateDocumentCollectionRequest) GetFullTextRetrievalFields() *string {
	return s.FullTextRetrievalFields
}

func (s *CreateDocumentCollectionRequest) GetHnswEfConstruction() *string {
	return s.HnswEfConstruction
}

func (s *CreateDocumentCollectionRequest) GetHnswM() *int32 {
	return s.HnswM
}

func (s *CreateDocumentCollectionRequest) GetLLMModel() *string {
	return s.LLMModel
}

func (s *CreateDocumentCollectionRequest) GetLanguage() *string {
	return s.Language
}

func (s *CreateDocumentCollectionRequest) GetManagerAccount() *string {
	return s.ManagerAccount
}

func (s *CreateDocumentCollectionRequest) GetManagerAccountPassword() *string {
	return s.ManagerAccountPassword
}

func (s *CreateDocumentCollectionRequest) GetMetadata() *string {
	return s.Metadata
}

func (s *CreateDocumentCollectionRequest) GetMetadataIndices() *string {
	return s.MetadataIndices
}

func (s *CreateDocumentCollectionRequest) GetMetrics() *string {
	return s.Metrics
}

func (s *CreateDocumentCollectionRequest) GetNamespace() *string {
	return s.Namespace
}

func (s *CreateDocumentCollectionRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *CreateDocumentCollectionRequest) GetParser() *string {
	return s.Parser
}

func (s *CreateDocumentCollectionRequest) GetPqEnable() *int32 {
	return s.PqEnable
}

func (s *CreateDocumentCollectionRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateDocumentCollectionRequest) GetRelationshipTypes() []*string {
	return s.RelationshipTypes
}

func (s *CreateDocumentCollectionRequest) GetSparseRetrievalFields() *string {
	return s.SparseRetrievalFields
}

func (s *CreateDocumentCollectionRequest) GetSparseVectorIndexConfig() *CreateDocumentCollectionRequestSparseVectorIndexConfig {
	return s.SparseVectorIndexConfig
}

func (s *CreateDocumentCollectionRequest) GetSupportSparse() *bool {
	return s.SupportSparse
}

func (s *CreateDocumentCollectionRequest) GetVectorIndexConfig() *CreateDocumentCollectionRequestVectorIndexConfig {
	return s.VectorIndexConfig
}

func (s *CreateDocumentCollectionRequest) SetAlgorithm(v string) *CreateDocumentCollectionRequest {
	s.Algorithm = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetCollection(v string) *CreateDocumentCollectionRequest {
	s.Collection = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetDBInstanceId(v string) *CreateDocumentCollectionRequest {
	s.DBInstanceId = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetDimension(v int32) *CreateDocumentCollectionRequest {
	s.Dimension = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetEmbeddingModel(v string) *CreateDocumentCollectionRequest {
	s.EmbeddingModel = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetEnableGraph(v bool) *CreateDocumentCollectionRequest {
	s.EnableGraph = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetEntityTypes(v []*string) *CreateDocumentCollectionRequest {
	s.EntityTypes = v
	return s
}

func (s *CreateDocumentCollectionRequest) SetExternalStorage(v int32) *CreateDocumentCollectionRequest {
	s.ExternalStorage = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetFullTextRetrievalFields(v string) *CreateDocumentCollectionRequest {
	s.FullTextRetrievalFields = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetHnswEfConstruction(v string) *CreateDocumentCollectionRequest {
	s.HnswEfConstruction = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetHnswM(v int32) *CreateDocumentCollectionRequest {
	s.HnswM = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetLLMModel(v string) *CreateDocumentCollectionRequest {
	s.LLMModel = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetLanguage(v string) *CreateDocumentCollectionRequest {
	s.Language = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetManagerAccount(v string) *CreateDocumentCollectionRequest {
	s.ManagerAccount = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetManagerAccountPassword(v string) *CreateDocumentCollectionRequest {
	s.ManagerAccountPassword = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetMetadata(v string) *CreateDocumentCollectionRequest {
	s.Metadata = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetMetadataIndices(v string) *CreateDocumentCollectionRequest {
	s.MetadataIndices = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetMetrics(v string) *CreateDocumentCollectionRequest {
	s.Metrics = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetNamespace(v string) *CreateDocumentCollectionRequest {
	s.Namespace = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetOwnerId(v int64) *CreateDocumentCollectionRequest {
	s.OwnerId = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetParser(v string) *CreateDocumentCollectionRequest {
	s.Parser = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetPqEnable(v int32) *CreateDocumentCollectionRequest {
	s.PqEnable = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetRegionId(v string) *CreateDocumentCollectionRequest {
	s.RegionId = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetRelationshipTypes(v []*string) *CreateDocumentCollectionRequest {
	s.RelationshipTypes = v
	return s
}

func (s *CreateDocumentCollectionRequest) SetSparseRetrievalFields(v string) *CreateDocumentCollectionRequest {
	s.SparseRetrievalFields = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetSparseVectorIndexConfig(v *CreateDocumentCollectionRequestSparseVectorIndexConfig) *CreateDocumentCollectionRequest {
	s.SparseVectorIndexConfig = v
	return s
}

func (s *CreateDocumentCollectionRequest) SetSupportSparse(v bool) *CreateDocumentCollectionRequest {
	s.SupportSparse = &v
	return s
}

func (s *CreateDocumentCollectionRequest) SetVectorIndexConfig(v *CreateDocumentCollectionRequestVectorIndexConfig) *CreateDocumentCollectionRequest {
	s.VectorIndexConfig = v
	return s
}

func (s *CreateDocumentCollectionRequest) Validate() error {
	if s.SparseVectorIndexConfig != nil {
		if err := s.SparseVectorIndexConfig.Validate(); err != nil {
			return err
		}
	}
	if s.VectorIndexConfig != nil {
		if err := s.VectorIndexConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateDocumentCollectionRequestSparseVectorIndexConfig struct {
	// The vector index algorithm.
	//
	// Valid values:
	//
	// - hnswflat: HNSW index without quantization compression (default).
	//
	// - novam: Graph index without quantization compression, suitable for high-performance scenarios such as real-time recommendation.
	//
	// example:
	//
	// hnswflat
	Algorithm *string `json:"Algorithm,omitempty" xml:"Algorithm,omitempty"`
	// The size of the candidate set when the HNSW algorithm builds the index. Valid values: 4 to 1000. Default value: 64.
	//
	// > This value is required only for AnalyticDB for PostgreSQL V7.0 instances, and the value must be greater than or equal to 2*HNSW_M.
	//
	// example:
	//
	// 128
	HnswEfConstruction *int32 `json:"HnswEfConstruction,omitempty" xml:"HnswEfConstruction,omitempty"`
	// The maximum number of neighbors in the HNSW algorithm. The operation automatically sets this value based on the vector dimensions. Manual configuration is generally not required.
	//
	// > Valid values:
	//
	// > - AnalyticDB for PostgreSQL V6.0 instances: 1 to 1000.
	//
	// > - AnalyticDB for PostgreSQL V7.0 instances: 2 to 100. Default value: 16.
	//
	// > Recommended settings based on vector dimensions:
	//
	// > - Less than or equal to 384: 16.
	//
	// > - Greater than 384 and less than or equal to 768: 32.
	//
	// > - Greater than 768 and less than or equal to 1024: 64.
	//
	// > - Greater than 1024: 128.
	//
	// example:
	//
	// 64
	HnswM *int32 `json:"HnswM,omitempty" xml:"HnswM,omitempty"`
}

func (s CreateDocumentCollectionRequestSparseVectorIndexConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateDocumentCollectionRequestSparseVectorIndexConfig) GoString() string {
	return s.String()
}

func (s *CreateDocumentCollectionRequestSparseVectorIndexConfig) GetAlgorithm() *string {
	return s.Algorithm
}

func (s *CreateDocumentCollectionRequestSparseVectorIndexConfig) GetHnswEfConstruction() *int32 {
	return s.HnswEfConstruction
}

func (s *CreateDocumentCollectionRequestSparseVectorIndexConfig) GetHnswM() *int32 {
	return s.HnswM
}

func (s *CreateDocumentCollectionRequestSparseVectorIndexConfig) SetAlgorithm(v string) *CreateDocumentCollectionRequestSparseVectorIndexConfig {
	s.Algorithm = &v
	return s
}

func (s *CreateDocumentCollectionRequestSparseVectorIndexConfig) SetHnswEfConstruction(v int32) *CreateDocumentCollectionRequestSparseVectorIndexConfig {
	s.HnswEfConstruction = &v
	return s
}

func (s *CreateDocumentCollectionRequestSparseVectorIndexConfig) SetHnswM(v int32) *CreateDocumentCollectionRequestSparseVectorIndexConfig {
	s.HnswM = &v
	return s
}

func (s *CreateDocumentCollectionRequestSparseVectorIndexConfig) Validate() error {
	return dara.Validate(s)
}

type CreateDocumentCollectionRequestVectorIndexConfig struct {
	// The number of Novad lists (partitions). Valid values: [2, 1073741824]. Default value: 256.
	//
	// example:
	//
	// 256
	Nlist *int32 `json:"Nlist,omitempty" xml:"Nlist,omitempty"`
	// The number of RaBitQ compression bits. Valid values: [1, 8]. Default value: 3.
	//
	// example:
	//
	// 3
	RabitqBits *int32 `json:"RabitqBits,omitempty" xml:"RabitqBits,omitempty"`
}

func (s CreateDocumentCollectionRequestVectorIndexConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateDocumentCollectionRequestVectorIndexConfig) GoString() string {
	return s.String()
}

func (s *CreateDocumentCollectionRequestVectorIndexConfig) GetNlist() *int32 {
	return s.Nlist
}

func (s *CreateDocumentCollectionRequestVectorIndexConfig) GetRabitqBits() *int32 {
	return s.RabitqBits
}

func (s *CreateDocumentCollectionRequestVectorIndexConfig) SetNlist(v int32) *CreateDocumentCollectionRequestVectorIndexConfig {
	s.Nlist = &v
	return s
}

func (s *CreateDocumentCollectionRequestVectorIndexConfig) SetRabitqBits(v int32) *CreateDocumentCollectionRequestVectorIndexConfig {
	s.RabitqBits = &v
	return s
}

func (s *CreateDocumentCollectionRequestVectorIndexConfig) Validate() error {
	return dara.Validate(s)
}
