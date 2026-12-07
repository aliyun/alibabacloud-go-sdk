// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSearchKnowledgeBaseRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *SearchKnowledgeBaseRequestBody) *SearchKnowledgeBaseRequest
	GetBody() *SearchKnowledgeBaseRequestBody
}

type SearchKnowledgeBaseRequest struct {
	// The search text and the search configuration overrides for the current request. If the mode, count, fusion, and reranking parameters are omitted, the knowledge base configuration is used. If the knowledge base is not configured, the system default values specified in each field description are used. If metadataFilter is omitted, no metadata filtering is applied.
	//
	// This parameter is required.
	Body *SearchKnowledgeBaseRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s SearchKnowledgeBaseRequest) String() string {
	return dara.Prettify(s)
}

func (s SearchKnowledgeBaseRequest) GoString() string {
	return s.String()
}

func (s *SearchKnowledgeBaseRequest) GetBody() *SearchKnowledgeBaseRequestBody {
	return s.Body
}

func (s *SearchKnowledgeBaseRequest) SetBody(v *SearchKnowledgeBaseRequestBody) *SearchKnowledgeBaseRequest {
	s.Body = v
	return s
}

func (s *SearchKnowledgeBaseRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SearchKnowledgeBaseRequestBody struct {
	// The JSON expression tree used to filter search results by document metadata. The maximum length is 8,192 characters. Logical nodes include {"AndAll":[child nodes...]} (all conditions met), {"OrAll":[child nodes...]} (any condition met), and {"NotAll":[child nodes...]} (no conditions met). Nesting is supported. Leaf nodes are formatted as {"Key":field name,"Operator":operator,"Value":value}. For In and NotIn operators, use "Values":[values...]. Valid operators include Equals, NotEquals, In, NotIn, GreaterThan, GreaterThanOrEqual, LessThan, LessThanOrEqual, StartsWith, and StringContains. Range operators apply only to LONG, DOUBLE, and DATETIME types. String operators apply only to the STRING type. Fields must be declared in the metadataSchema of the knowledge base. The nesting depth cannot exceed 5, and the total number of leaf conditions cannot exceed 20. DATETIME values accept ISO-8601 format with time zones, yyyy-MM-dd HH:mm:ss, or yyyy-MM-dd. OTS DSL, system fields, and tenant control fields are not accepted.
	//
	// example:
	//
	// {"AndAll":[{"Key":"env","Operator":"In","Values":["prod","staging"]},{"Key":"score","Operator":"GreaterThan","Value":"0.8"}]}
	MetadataFilter *string `json:"metadataFilter,omitempty" xml:"metadataFilter,omitempty"`
	// The retrieve mode. Valid values:
	//
	// - KEYWORD: Keyword retrieve.
	//
	// - VECTOR: Vector retrieve.
	//
	// - HYBRID: Hybrid retrieve.
	//
	// If this parameter is omitted, the knowledge base configuration is used. If the knowledge base is not configured, the default value is HYBRID.
	//
	// example:
	//
	// HYBRID
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The text used for both keyword retrieve and vector retrieve. The maximum length is 4,096 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// Product documentation
	Query *string `json:"query,omitempty" xml:"query,omitempty"`
	// The fusion algorithm. Valid values:
	//
	// - RRF: Reciprocal rank fusion.
	//
	// - WEIGHTED: Weighted normalization fusion.
	//
	// This parameter takes effect only in HYBRID mode. If WEIGHTED is explicitly passed in a non-HYBRID mode, an InvalidParameter error is returned. If this parameter is omitted, the knowledge base configuration is used. If the knowledge base is not configured, the default value is RRF.
	//
	// example:
	//
	// RRF
	RankAlgorithm *string `json:"rankAlgorithm,omitempty" xml:"rankAlgorithm,omitempty"`
	// Specifies whether to rerank the results. This parameter applies to the KEYWORD, VECTOR, and HYBRID modes. An explicit value overrides the knowledge base configuration. If this parameter is omitted, the knowledge base configuration is used. If the knowledge base is not configured, the default value is false.
	Rerank *bool `json:"rerank,omitempty" xml:"rerank,omitempty"`
	// The reranking model. This parameter takes effect in all search modes when reranking is enabled. Valid values: qwen3-rerank, qwen3.7-text-rerank, gte-rerank-v2, and qwen3-vl-rerank. If this parameter is omitted, the knowledge base configuration is used. If the knowledge base is not configured, the default value is qwen3-rerank. Score distributions across different models are not comparable. Use a fixed model for each knowledge base.
	//
	// example:
	//
	// qwen3-rerank
	RerankModel *string `json:"rerankModel,omitempty" xml:"rerankModel,omitempty"`
	// The RRF fusion parameter k that overrides the knowledge base configuration for the current request. This parameter takes effect only in HYBRID mode and must be greater than 0. If this parameter is omitted, the knowledge base configuration is used. If the knowledge base is not configured, the default value is 60.
	//
	// example:
	//
	// 60
	RrfK *int32 `json:"rrfK,omitempty" xml:"rrfK,omitempty"`
	// The expected number of results. Valid values: 1 to 100. If this parameter is omitted, the knowledge base configuration is used. If the knowledge base is not configured, the default value is 10. The actual number of results may be smaller after permission and filtering verification.
	//
	// example:
	//
	// 10
	TopK *int32 `json:"topK,omitempty" xml:"topK,omitempty"`
	// The vector path weight for WEIGHTED fusion. Valid values: 0 to 1. The keyword path weight is 1 minus this value. If this parameter is omitted, the knowledge base configuration is used. If the knowledge base is not configured, the default value is 0.7.
	//
	// example:
	//
	// 0.7
	VectorWeight *float64 `json:"vectorWeight,omitempty" xml:"vectorWeight,omitempty"`
}

func (s SearchKnowledgeBaseRequestBody) String() string {
	return dara.Prettify(s)
}

func (s SearchKnowledgeBaseRequestBody) GoString() string {
	return s.String()
}

func (s *SearchKnowledgeBaseRequestBody) GetMetadataFilter() *string {
	return s.MetadataFilter
}

func (s *SearchKnowledgeBaseRequestBody) GetMode() *string {
	return s.Mode
}

func (s *SearchKnowledgeBaseRequestBody) GetQuery() *string {
	return s.Query
}

func (s *SearchKnowledgeBaseRequestBody) GetRankAlgorithm() *string {
	return s.RankAlgorithm
}

func (s *SearchKnowledgeBaseRequestBody) GetRerank() *bool {
	return s.Rerank
}

func (s *SearchKnowledgeBaseRequestBody) GetRerankModel() *string {
	return s.RerankModel
}

func (s *SearchKnowledgeBaseRequestBody) GetRrfK() *int32 {
	return s.RrfK
}

func (s *SearchKnowledgeBaseRequestBody) GetTopK() *int32 {
	return s.TopK
}

func (s *SearchKnowledgeBaseRequestBody) GetVectorWeight() *float64 {
	return s.VectorWeight
}

func (s *SearchKnowledgeBaseRequestBody) SetMetadataFilter(v string) *SearchKnowledgeBaseRequestBody {
	s.MetadataFilter = &v
	return s
}

func (s *SearchKnowledgeBaseRequestBody) SetMode(v string) *SearchKnowledgeBaseRequestBody {
	s.Mode = &v
	return s
}

func (s *SearchKnowledgeBaseRequestBody) SetQuery(v string) *SearchKnowledgeBaseRequestBody {
	s.Query = &v
	return s
}

func (s *SearchKnowledgeBaseRequestBody) SetRankAlgorithm(v string) *SearchKnowledgeBaseRequestBody {
	s.RankAlgorithm = &v
	return s
}

func (s *SearchKnowledgeBaseRequestBody) SetRerank(v bool) *SearchKnowledgeBaseRequestBody {
	s.Rerank = &v
	return s
}

func (s *SearchKnowledgeBaseRequestBody) SetRerankModel(v string) *SearchKnowledgeBaseRequestBody {
	s.RerankModel = &v
	return s
}

func (s *SearchKnowledgeBaseRequestBody) SetRrfK(v int32) *SearchKnowledgeBaseRequestBody {
	s.RrfK = &v
	return s
}

func (s *SearchKnowledgeBaseRequestBody) SetTopK(v int32) *SearchKnowledgeBaseRequestBody {
	s.TopK = &v
	return s
}

func (s *SearchKnowledgeBaseRequestBody) SetVectorWeight(v float64) *SearchKnowledgeBaseRequestBody {
	s.VectorWeight = &v
	return s
}

func (s *SearchKnowledgeBaseRequestBody) Validate() error {
	return dara.Validate(s)
}
