// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSearchKnowledgeBaseResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *SearchKnowledgeBaseResponseBody
	GetCode() *string
	SetData(v *SearchKnowledgeBaseResponseBodyData) *SearchKnowledgeBaseResponseBody
	GetData() *SearchKnowledgeBaseResponseBodyData
	SetHttpStatusCode(v int32) *SearchKnowledgeBaseResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *SearchKnowledgeBaseResponseBody
	GetMessage() *string
	SetRequestId(v string) *SearchKnowledgeBaseResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SearchKnowledgeBaseResponseBody
	GetSuccess() *bool
}

type SearchKnowledgeBaseResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// Contains only published results that the caller is authorized to access.
	Data *SearchKnowledgeBaseResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The actual HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The description of the data masking result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request trace ID.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s SearchKnowledgeBaseResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SearchKnowledgeBaseResponseBody) GoString() string {
	return s.String()
}

func (s *SearchKnowledgeBaseResponseBody) GetCode() *string {
	return s.Code
}

func (s *SearchKnowledgeBaseResponseBody) GetData() *SearchKnowledgeBaseResponseBodyData {
	return s.Data
}

func (s *SearchKnowledgeBaseResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *SearchKnowledgeBaseResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SearchKnowledgeBaseResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SearchKnowledgeBaseResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SearchKnowledgeBaseResponseBody) SetCode(v string) *SearchKnowledgeBaseResponseBody {
	s.Code = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBody) SetData(v *SearchKnowledgeBaseResponseBodyData) *SearchKnowledgeBaseResponseBody {
	s.Data = v
	return s
}

func (s *SearchKnowledgeBaseResponseBody) SetHttpStatusCode(v int32) *SearchKnowledgeBaseResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBody) SetMessage(v string) *SearchKnowledgeBaseResponseBody {
	s.Message = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBody) SetRequestId(v string) *SearchKnowledgeBaseResponseBody {
	s.RequestId = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBody) SetSuccess(v bool) *SearchKnowledgeBaseResponseBody {
	s.Success = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SearchKnowledgeBaseResponseBodyData struct {
	// The final authorized and published candidates, which may be fewer than topK. Backend failures return an error rather than faking success with empty results.
	Chunks []*SearchKnowledgeBaseResponseBodyDataChunks `json:"chunks,omitempty" xml:"chunks,omitempty" type:"Repeated"`
	// Specifies the actual final ranking stage: keyword, vector, rrf, weighted, or rerank. This does not replace the detailed scores.
	//
	// example:
	//
	// rrf
	ScoreType *string `json:"scoreType,omitempty" xml:"scoreType,omitempty"`
	// The server-side processing duration for this knowledge base retrieval, in milliseconds.
	//
	// example:
	//
	// 120
	TimeSpent *int64 `json:"timeSpent,omitempty" xml:"timeSpent,omitempty"`
}

func (s SearchKnowledgeBaseResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s SearchKnowledgeBaseResponseBodyData) GoString() string {
	return s.String()
}

func (s *SearchKnowledgeBaseResponseBodyData) GetChunks() []*SearchKnowledgeBaseResponseBodyDataChunks {
	return s.Chunks
}

func (s *SearchKnowledgeBaseResponseBodyData) GetScoreType() *string {
	return s.ScoreType
}

func (s *SearchKnowledgeBaseResponseBodyData) GetTimeSpent() *int64 {
	return s.TimeSpent
}

func (s *SearchKnowledgeBaseResponseBodyData) SetChunks(v []*SearchKnowledgeBaseResponseBodyDataChunks) *SearchKnowledgeBaseResponseBodyData {
	s.Chunks = v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyData) SetScoreType(v string) *SearchKnowledgeBaseResponseBodyData {
	s.ScoreType = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyData) SetTimeSpent(v int64) *SearchKnowledgeBaseResponseBodyData {
	s.TimeSpent = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyData) Validate() error {
	if s.Chunks != nil {
		for _, item := range s.Chunks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SearchKnowledgeBaseResponseBodyDataChunks struct {
	// The asset to which the matched chunk belongs.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The display name of the matched asset.
	//
	// example:
	//
	// guide.pdf
	AssetName *string `json:"assetName,omitempty" xml:"assetName,omitempty"`
	// The 1-based logical sequence number within the published asset.
	//
	// example:
	//
	// 1
	ChunkSeq *int32 `json:"chunkSeq,omitempty" xml:"chunkSeq,omitempty"`
	// An opaque token to be passed back as-is during updates. It is validated against the current published results at the beginning of the request, and an error is returned if it has expired. It does not track concurrently published new results after pure start-stop operations, and must not be parsed or generated manually.
	//
	// example:
	//
	// ct-0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	ChunkToken *string `json:"chunkToken,omitempty" xml:"chunkToken,omitempty"`
	// The chunk content that has passed permission, enablement status, and published version validations.
	//
	// example:
	//
	// Welcome to the product
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The file name that matches the published original file. It is not affected by changes to the asset display name.
	//
	// example:
	//
	// guide.pdf
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The ranking score interpreted by scoreType. It is not guaranteed to be normalized and cannot be directly compared across different modes or queries.
	//
	// example:
	//
	// 0.0325
	Score *float64 `json:"score,omitempty" xml:"score,omitempty"`
	// Retains the detailed normalized scores for the vector, keyword, fusion, and reranking stages. Stages not involved are not returned.
	Scores *SearchKnowledgeBaseResponseBodyDataChunksScores `json:"scores,omitempty" xml:"scores,omitempty" type:"Struct"`
	// The source location, such as p.3 for PDF pages, s.2 for PPT slides, or a worksheet name. It is not returned if it cannot be mapped.
	//
	// example:
	//
	// p.3
	SourceLocation *string `json:"sourceLocation,omitempty" xml:"sourceLocation,omitempty"`
	// The title hierarchy to which the matched chunk belongs. It is not returned if it cannot be located.
	//
	// example:
	//
	// Product Guide > Configuration
	TitlePath *string `json:"titlePath,omitempty" xml:"titlePath,omitempty"`
}

func (s SearchKnowledgeBaseResponseBodyDataChunks) String() string {
	return dara.Prettify(s)
}

func (s SearchKnowledgeBaseResponseBodyDataChunks) GoString() string {
	return s.String()
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetAssetId() *string {
	return s.AssetId
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetAssetName() *string {
	return s.AssetName
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetChunkSeq() *int32 {
	return s.ChunkSeq
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetChunkToken() *string {
	return s.ChunkToken
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetContent() *string {
	return s.Content
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetFileName() *string {
	return s.FileName
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetScore() *float64 {
	return s.Score
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetScores() *SearchKnowledgeBaseResponseBodyDataChunksScores {
	return s.Scores
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetSourceLocation() *string {
	return s.SourceLocation
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetTitlePath() *string {
	return s.TitlePath
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetAssetId(v string) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.AssetId = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetAssetName(v string) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.AssetName = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetChunkSeq(v int32) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.ChunkSeq = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetChunkToken(v string) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.ChunkToken = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetContent(v string) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.Content = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetFileName(v string) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.FileName = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetScore(v float64) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.Score = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetScores(v *SearchKnowledgeBaseResponseBodyDataChunksScores) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.Scores = v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetSourceLocation(v string) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.SourceLocation = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetTitlePath(v string) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.TitlePath = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) Validate() error {
	if s.Scores != nil {
		if err := s.Scores.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SearchKnowledgeBaseResponseBodyDataChunksScores struct {
	// The normalized score for the fusion stage. It is not returned if this stage is not involved.
	//
	// example:
	//
	// 0.85
	Fusion *float64 `json:"fusion,omitempty" xml:"fusion,omitempty"`
	// The normalized score for the keyword channel. It is not returned if this stage is not involved.
	//
	// example:
	//
	// 0.8
	Keyword *float64 `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// The normalized score for the reranking stage. It is not returned if this stage is not involved.
	//
	// example:
	//
	// 0.92
	Rerank *float64 `json:"rerank,omitempty" xml:"rerank,omitempty"`
	// The normalized score for the vector channel. It is not returned if this stage is not involved.
	//
	// example:
	//
	// 0.9
	Vector *float64 `json:"vector,omitempty" xml:"vector,omitempty"`
}

func (s SearchKnowledgeBaseResponseBodyDataChunksScores) String() string {
	return dara.Prettify(s)
}

func (s SearchKnowledgeBaseResponseBodyDataChunksScores) GoString() string {
	return s.String()
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksScores) GetFusion() *float64 {
	return s.Fusion
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksScores) GetKeyword() *float64 {
	return s.Keyword
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksScores) GetRerank() *float64 {
	return s.Rerank
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksScores) GetVector() *float64 {
	return s.Vector
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksScores) SetFusion(v float64) *SearchKnowledgeBaseResponseBodyDataChunksScores {
	s.Fusion = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksScores) SetKeyword(v float64) *SearchKnowledgeBaseResponseBodyDataChunksScores {
	s.Keyword = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksScores) SetRerank(v float64) *SearchKnowledgeBaseResponseBodyDataChunksScores {
	s.Rerank = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksScores) SetVector(v float64) *SearchKnowledgeBaseResponseBodyDataChunksScores {
	s.Vector = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksScores) Validate() error {
	return dara.Validate(s)
}
