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
	// The search text and the search configuration overrides for the current request. If mode, count, fusion, and reranking parameters are omitted, the knowledge base configuration is used. If the knowledge base is not configured, the system default values specified in each field description are used. If metadataFilter is omitted, no metadata filtering is applied.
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
	// The audio query. If this parameter is provided, you must provide both the format and the pure Base64-encoded data. MP3, WAV, and M4A formats are supported. The decoded size cannot exceed 3 MiB, and the maximum duration is 30 seconds.
	Audios []*SearchKnowledgeBaseRequestBodyAudios `json:"audios,omitempty" xml:"audios,omitempty" type:"Repeated"`
	// The image query. If this parameter is provided, you must provide both the format and the pure Base64-encoded data. PNG and JPEG formats are supported. The decoded size cannot exceed 5 MiB, and the total number of pixels cannot exceed 20 million.
	Images []*SearchKnowledgeBaseRequestBodyImages `json:"images,omitempty" xml:"images,omitempty" type:"Repeated"`
	// The media return mode. Default value: REFERENCE. For ready media results, a mediaToken is returned. You can use the mediaToken to call agentcore:GetChunkMediaUrl to obtain the media download URL. In URL mode, the mediaUrl, expiresAt, and contentType are returned directly based on search permissions. The tokens and signed URLs in both modes are valid for 15 minutes.
	//
	// example:
	//
	// REFERENCE
	MediaReturnMode *string `json:"mediaReturnMode,omitempty" xml:"mediaReturnMode,omitempty"`
	// The JSON expression tree used to filter search results based on document metadata. The maximum length is 8,192 characters. Logical nodes include {"AndAll":[child nodes...]} (all conditions met), {"OrAll":[child nodes...]} (any condition met), and {"NotAll":[child nodes...]} (no conditions met). Nesting is supported. Leaf nodes are formatted as {"Key":field name,"Operator":operator,"Value":value}. For In and NotIn operators, use "Values":[values...]. Valid operators are Equals, NotEquals, In, NotIn, GreaterThan, GreaterThanOrEqual, LessThan, LessThanOrEqual, StartsWith, and StringContains. Range operators apply only to LONG, DOUBLE, and DATETIME types. String operators apply only to the STRING type. Fields must be declared in the knowledge base metadataSchema. The nesting depth cannot exceed 5, and the total number of leaf conditions cannot exceed 20. DATETIME values accept ISO-8601 format with time zones, yyyy-MM-dd HH:mm:ss, or yyyy-MM-dd. OTS DSL, system fields, and tenant-controlled fields are not accepted.
	//
	// example:
	//
	// {"AndAll":[{"Key":"env","Operator":"In","Values":["prod","staging"]},{"Key":"score","Operator":"GreaterThan","Value":"0.8"}]}
	MetadataFilter *string `json:"metadataFilter,omitempty" xml:"metadataFilter,omitempty"`
	// The retrieval mode. KEYWORD indicates keyword retrieval, VECTOR indicates vector retrieval, and HYBRID indicates hybrid retrieval. If omitted, the knowledge base configuration is used. If the knowledge base is not configured, the default value is HYBRID.
	//
	// example:
	//
	// HYBRID
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The text used for both keyword retrieval and vector retrieval. The maximum length is 4,096 characters.
	//
	// example:
	//
	// Product documentation
	Query *string `json:"query,omitempty" xml:"query,omitempty"`
	// The fusion algorithm. RRF indicates reciprocal rank fusion, and WEIGHTED indicates weighted normalization fusion. This parameter takes effect only in HYBRID mode. If WEIGHTED is explicitly passed in a non-HYBRID mode, an InvalidParameter error is returned. If omitted, the knowledge base configuration is used. If the knowledge base is not configured, the default value is RRF.
	//
	// example:
	//
	// RRF
	RankAlgorithm *string `json:"rankAlgorithm,omitempty" xml:"rankAlgorithm,omitempty"`
	// Specifies whether to enable reranking. This parameter applies to the KEYWORD, VECTOR, and HYBRID modes. An explicit value overrides the knowledge base configuration. If omitted, the knowledge base configuration is used. If the knowledge base is not configured, the default value is false.
	Rerank *bool `json:"rerank,omitempty" xml:"rerank,omitempty"`
	// The reranking model. This parameter takes effect in all search modes when reranking is enabled. Valid values: qwen3-rerank, qwen3.7-text-rerank, gte-rerank-v2, and qwen3-vl-rerank. If omitted, the knowledge base configuration is used. If the knowledge base is not configured, the default value is qwen3-rerank. Score distributions of different models cannot be compared horizontally. Use the same model for a specific knowledge base.
	//
	// example:
	//
	// qwen3-rerank
	RerankModel *string `json:"rerankModel,omitempty" xml:"rerankModel,omitempty"`
	// The returned chunk types. You can specify a combination of TEXT, IMAGE, AUDIO, or VIDEO. Empty arrays or duplicate values are not allowed. If omitted, all chunk types supported by the knowledge base are searched. For plain text knowledge bases, only TEXT is searched. This parameter can also be omitted when using image, audio, or video queries. Specify TEXT to search only the body text.
	//
	// example:
	//
	// ["IMAGE"]
	ResultTypes []*string `json:"resultTypes,omitempty" xml:"resultTypes,omitempty" type:"Repeated"`
	// The RRF fusion parameter k that overrides the knowledge base configuration for the current request. This parameter takes effect only in HYBRID mode and must be greater than 0. If omitted, the knowledge base configuration is used. If the knowledge base is not configured, the default value is 60.
	//
	// example:
	//
	// 60
	RrfK *int32 `json:"rrfK,omitempty" xml:"rrfK,omitempty"`
	// The document tag filter used to filter chunks. If omitted, no tag filtering is applied. If specified, you can fill in only one of orAll and andAll. Each item supports 1 to 64 tags. Each tag must be 1 to 128 characters in length. Duplicate tags are automatically deduplicated. If metadataFilter is also specified, the document must meet both the tag and metadata filtering conditions.
	Tags *SearchKnowledgeBaseRequestBodyTags `json:"tags,omitempty" xml:"tags,omitempty" type:"Struct"`
	// The expected number of results. Valid values: 1 to 100. If omitted, the knowledge base configuration is used. If the knowledge base is not configured, the default value is 10. The actual number of results may be smaller after permission and filtering verification.
	//
	// example:
	//
	// 10
	TopK *int32 `json:"topK,omitempty" xml:"topK,omitempty"`
	// The vector path weight for WEIGHTED fusion. Valid values: 0 to 1. The keyword path weight is 1 minus this value. If omitted, the knowledge base configuration is used. If the knowledge base is not configured, the default value is 0.7.
	//
	// example:
	//
	// 0.7
	VectorWeight *float64 `json:"vectorWeight,omitempty" xml:"vectorWeight,omitempty"`
	// The video query. If this parameter is provided, you must provide both the format and the pure Base64-encoded data. MP4, MOV, and WebM formats are supported. The decoded size cannot exceed 5 MiB, and the maximum duration is 60 seconds.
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
	// The pure Base64-encoded audio content. The decoded size cannot exceed 3 MiB, and the maximum duration is 30 seconds. Do not include URL or data URI prefixes.
	//
	// example:
	//
	// AAAAHGZ0eXBpc29t
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The audio format. MP3, WAV, and M4A are supported.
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
	// The pure Base64-encoded image content. The decoded size cannot exceed 5 MiB, and the total number of pixels cannot exceed 20 million. Do not include URL or data URI prefixes.
	//
	// example:
	//
	// iVBORw0KGgo=
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The image format. PNG and JPEG are supported.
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
	// The document must contain all the specified tags.
	//
	// example:
	//
	// ["设备维护","水泵"]
	AndAll []*string `json:"andAll,omitempty" xml:"andAll,omitempty" type:"Repeated"`
	// The document matches if it contains any of the specified tags.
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
	// The pure Base64-encoded video content. The decoded size cannot exceed 5 MiB, and the maximum duration is 60 seconds. Do not include URL or data URI prefixes.
	//
	// example:
	//
	// AAAAHGZ0eXBpc29t
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The video format. MP4, MOV, and WebM are supported.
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
