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
	// 提供此项时，须同时提供 format 和纯 Base64 编码的 data。支持 mp3、wav、m4a，解码后不超过 3 MiB，最长 30 秒。
	Audios []*SearchKnowledgeBaseRequestBodyAudios `json:"audios,omitempty" xml:"audios,omitempty" type:"Repeated"`
	// 提供此项时，须同时提供 format 和纯 Base64 编码的 data。支持 png 和 jpeg，解码后不超过 5 MiB，像素总数不超过 2000 万。
	Images []*SearchKnowledgeBaseRequestBodyImages `json:"images,omitempty" xml:"images,omitempty" type:"Repeated"`
	// 默认 REFERENCE。已就绪的媒体结果返回 mediaToken，使用 mediaToken 通过 agentcore:GetChunkMediaUrl 换取媒体下载地址。URL 模式凭检索权限直接返回 mediaUrl、expiresAt 和 contentType。两种模式的令牌和签名地址有效期均为 15 分钟。
	//
	// example:
	//
	// REFERENCE
	MediaReturnMode *string `json:"mediaReturnMode,omitempty" xml:"mediaReturnMode,omitempty"`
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
	// 可组合指定 TEXT、IMAGE、AUDIO 或 VIDEO，不允许空数组或重复值。省略时检索知识库支持的全部切片类型，纯文本库仅检索 TEXT。使用图片、音频或视频查询时也可省略。仅检索正文时请指定 TEXT。
	//
	// example:
	//
	// ["IMAGE"]
	ResultTypes []*string `json:"resultTypes,omitempty" xml:"resultTypes,omitempty" type:"Repeated"`
	// The RRF fusion parameter k that overrides the knowledge base configuration for the current request. This parameter takes effect only in HYBRID mode and must be greater than 0. If this parameter is omitted, the knowledge base configuration is used. If the knowledge base is not configured, the default value is 60.
	//
	// example:
	//
	// 60
	RrfK *int32 `json:"rrfK,omitempty" xml:"rrfK,omitempty"`
	// 按文档标签筛选切片。省略时不按标签过滤。指定时只能填写 orAll 和 andAll 中的一项。每项支持 1 至 64 个标签，每个标签为 1 至 128 个字符，重复标签会去重。同时指定 metadataFilter 时，文档必须同时满足标签和元数据过滤条件。
	Tags *SearchKnowledgeBaseRequestBodyTags `json:"tags,omitempty" xml:"tags,omitempty" type:"Struct"`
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
	// 提供此项时，须同时提供 format 和纯 Base64 编码的 data。支持 mp4、mov、webm，解码后不超过 5 MiB，最长 60 秒。
	Videos []*SearchKnowledgeBaseRequestBodyVideos `json:"videos,omitempty" xml:"videos,omitempty" type:"Repeated"`
}

func (s SearchKnowledgeBaseRequestBody) String() string {
	return dara.Prettify(s)
}

func (s SearchKnowledgeBaseRequestBody) GoString() string {
	return s.String()
}

func (s *SearchKnowledgeBaseRequestBody) GetAudios() []*SearchKnowledgeBaseRequestBodyAudios {
	return s.Audios
}

func (s *SearchKnowledgeBaseRequestBody) GetImages() []*SearchKnowledgeBaseRequestBodyImages {
	return s.Images
}

func (s *SearchKnowledgeBaseRequestBody) GetMediaReturnMode() *string {
	return s.MediaReturnMode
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

func (s *SearchKnowledgeBaseRequestBody) GetResultTypes() []*string {
	return s.ResultTypes
}

func (s *SearchKnowledgeBaseRequestBody) GetRrfK() *int32 {
	return s.RrfK
}

func (s *SearchKnowledgeBaseRequestBody) GetTags() *SearchKnowledgeBaseRequestBodyTags {
	return s.Tags
}

func (s *SearchKnowledgeBaseRequestBody) GetTopK() *int32 {
	return s.TopK
}

func (s *SearchKnowledgeBaseRequestBody) GetVectorWeight() *float64 {
	return s.VectorWeight
}

func (s *SearchKnowledgeBaseRequestBody) GetVideos() []*SearchKnowledgeBaseRequestBodyVideos {
	return s.Videos
}

func (s *SearchKnowledgeBaseRequestBody) SetAudios(v []*SearchKnowledgeBaseRequestBodyAudios) *SearchKnowledgeBaseRequestBody {
	s.Audios = v
	return s
}

func (s *SearchKnowledgeBaseRequestBody) SetImages(v []*SearchKnowledgeBaseRequestBodyImages) *SearchKnowledgeBaseRequestBody {
	s.Images = v
	return s
}

func (s *SearchKnowledgeBaseRequestBody) SetMediaReturnMode(v string) *SearchKnowledgeBaseRequestBody {
	s.MediaReturnMode = &v
	return s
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

func (s *SearchKnowledgeBaseRequestBody) SetResultTypes(v []*string) *SearchKnowledgeBaseRequestBody {
	s.ResultTypes = v
	return s
}

func (s *SearchKnowledgeBaseRequestBody) SetRrfK(v int32) *SearchKnowledgeBaseRequestBody {
	s.RrfK = &v
	return s
}

func (s *SearchKnowledgeBaseRequestBody) SetTags(v *SearchKnowledgeBaseRequestBodyTags) *SearchKnowledgeBaseRequestBody {
	s.Tags = v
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

func (s *SearchKnowledgeBaseRequestBody) SetVideos(v []*SearchKnowledgeBaseRequestBodyVideos) *SearchKnowledgeBaseRequestBody {
	s.Videos = v
	return s
}

func (s *SearchKnowledgeBaseRequestBody) Validate() error {
	if s.Audios != nil {
		for _, item := range s.Audios {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Images != nil {
		for _, item := range s.Images {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Tags != nil {
		if err := s.Tags.Validate(); err != nil {
			return err
		}
	}
	if s.Videos != nil {
		for _, item := range s.Videos {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SearchKnowledgeBaseRequestBodyAudios struct {
	// 纯 Base64 编码，解码后不超过 3 MiB。最长 30 秒。禁止传入 URL 或 data URI 前缀。
	//
	// example:
	//
	// AAAAHGZ0eXBpc29t
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// 支持 mp3、wav、m4a。
	//
	// example:
	//
	// mp3
	Format *string `json:"format,omitempty" xml:"format,omitempty"`
}

func (s SearchKnowledgeBaseRequestBodyAudios) String() string {
	return dara.Prettify(s)
}

func (s SearchKnowledgeBaseRequestBodyAudios) GoString() string {
	return s.String()
}

func (s *SearchKnowledgeBaseRequestBodyAudios) GetData() *string {
	return s.Data
}

func (s *SearchKnowledgeBaseRequestBodyAudios) GetFormat() *string {
	return s.Format
}

func (s *SearchKnowledgeBaseRequestBodyAudios) SetData(v string) *SearchKnowledgeBaseRequestBodyAudios {
	s.Data = &v
	return s
}

func (s *SearchKnowledgeBaseRequestBodyAudios) SetFormat(v string) *SearchKnowledgeBaseRequestBodyAudios {
	s.Format = &v
	return s
}

func (s *SearchKnowledgeBaseRequestBodyAudios) Validate() error {
	return dara.Validate(s)
}

type SearchKnowledgeBaseRequestBodyImages struct {
	// 纯 Base64 编码，解码后不超过 5 MiB，像素总数不超过 2000 万。禁止传入 URL 或 data URI 前缀。
	//
	// example:
	//
	// iVBORw0KGgo=
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// 支持 png 和 jpeg。
	//
	// example:
	//
	// png
	Format *string `json:"format,omitempty" xml:"format,omitempty"`
}

func (s SearchKnowledgeBaseRequestBodyImages) String() string {
	return dara.Prettify(s)
}

func (s SearchKnowledgeBaseRequestBodyImages) GoString() string {
	return s.String()
}

func (s *SearchKnowledgeBaseRequestBodyImages) GetData() *string {
	return s.Data
}

func (s *SearchKnowledgeBaseRequestBodyImages) GetFormat() *string {
	return s.Format
}

func (s *SearchKnowledgeBaseRequestBodyImages) SetData(v string) *SearchKnowledgeBaseRequestBodyImages {
	s.Data = &v
	return s
}

func (s *SearchKnowledgeBaseRequestBodyImages) SetFormat(v string) *SearchKnowledgeBaseRequestBodyImages {
	s.Format = &v
	return s
}

func (s *SearchKnowledgeBaseRequestBodyImages) Validate() error {
	return dara.Validate(s)
}

type SearchKnowledgeBaseRequestBodyTags struct {
	// 文档必须同时包含全部指定标签。
	//
	// example:
	//
	// ["设备维护","水泵"]
	AndAll []*string `json:"andAll,omitempty" xml:"andAll,omitempty" type:"Repeated"`
	// 文档包含任一指定标签即可。
	//
	// example:
	//
	// ["设备维护","水泵"]
	OrAll []*string `json:"orAll,omitempty" xml:"orAll,omitempty" type:"Repeated"`
}

func (s SearchKnowledgeBaseRequestBodyTags) String() string {
	return dara.Prettify(s)
}

func (s SearchKnowledgeBaseRequestBodyTags) GoString() string {
	return s.String()
}

func (s *SearchKnowledgeBaseRequestBodyTags) GetAndAll() []*string {
	return s.AndAll
}

func (s *SearchKnowledgeBaseRequestBodyTags) GetOrAll() []*string {
	return s.OrAll
}

func (s *SearchKnowledgeBaseRequestBodyTags) SetAndAll(v []*string) *SearchKnowledgeBaseRequestBodyTags {
	s.AndAll = v
	return s
}

func (s *SearchKnowledgeBaseRequestBodyTags) SetOrAll(v []*string) *SearchKnowledgeBaseRequestBodyTags {
	s.OrAll = v
	return s
}

func (s *SearchKnowledgeBaseRequestBodyTags) Validate() error {
	return dara.Validate(s)
}

type SearchKnowledgeBaseRequestBodyVideos struct {
	// 纯 Base64 编码，解码后不超过 5 MiB，最长 60 秒。禁止传入 URL 或 data URI 前缀。
	//
	// example:
	//
	// AAAAHGZ0eXBpc29t
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// 支持 mp4、mov、webm。
	//
	// example:
	//
	// mp4
	Format *string `json:"format,omitempty" xml:"format,omitempty"`
}

func (s SearchKnowledgeBaseRequestBodyVideos) String() string {
	return dara.Prettify(s)
}

func (s SearchKnowledgeBaseRequestBodyVideos) GoString() string {
	return s.String()
}

func (s *SearchKnowledgeBaseRequestBodyVideos) GetData() *string {
	return s.Data
}

func (s *SearchKnowledgeBaseRequestBodyVideos) GetFormat() *string {
	return s.Format
}

func (s *SearchKnowledgeBaseRequestBodyVideos) SetData(v string) *SearchKnowledgeBaseRequestBodyVideos {
	s.Data = &v
	return s
}

func (s *SearchKnowledgeBaseRequestBodyVideos) SetFormat(v string) *SearchKnowledgeBaseRequestBodyVideos {
	s.Format = &v
	return s
}

func (s *SearchKnowledgeBaseRequestBodyVideos) Validate() error {
	return dara.Validate(s)
}
