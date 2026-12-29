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
	// The published results that the caller has permission to access.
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
	// The request tracking ID.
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
	// The final authorized and published candidates. The number of candidates may be less than topK. If a backend failure occurs, an error is returned instead of a fake success with empty results.
	Chunks []*SearchKnowledgeBaseResponseBodyDataChunks `json:"chunks,omitempty" xml:"chunks,omitempty" type:"Repeated"`
	// The actual final ranking stage, such as keyword, vector, rrf, weighted, or rerank. This does not replace the detailed scores.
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
	// The logical sequence number starting from 1 within the published asset.
	//
	// example:
	//
	// 1
	ChunkSeq *int32 `json:"chunkSeq,omitempty" xml:"chunkSeq,omitempty"`
	// The opaque token passed back as-is during updates. It is verified against the current published results at the beginning of the request, and an error is reported if it has expired. After a simple start/stop operation, it does not follow newly published concurrent results, and must not be parsed or generated manually.
	//
	// example:
	//
	// ct-0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	ChunkToken *string `json:"chunkToken,omitempty" xml:"chunkToken,omitempty"`
	// The type of the chunk. TEXT indicates body text, IMAGE indicates a standalone image or an image in a document, and AUDIO and VIDEO indicate audio and video segments. If omitted, it is processed as TEXT.
	//
	// example:
	//
	// IMAGE
	ChunkType *string `json:"chunkType,omitempty" xml:"chunkType,omitempty"`
	// The chunk content that has passed the permission, enablement status, and published version verification.
	//
	// example:
	//
	// Welcome to the product
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The source of the text. OCR indicates recognized text, CAPTION indicates image captions, OCR_AND_CAPTION indicates a combination of both, ASR indicates transcription, SUBTITLE indicates subtitles, MIXED indicates multiple sources, and NONE indicates no text.
	//
	// example:
	//
	// OCR
	ContentSource *string `json:"contentSource,omitempty" xml:"contentSource,omitempty"`
	// The MIME type of the media file corresponding to the signed URL.
	//
	// example:
	//
	// video/mp4
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// The UTC time when the signed media URL expires.
	//
	// example:
	//
	// 2026-12-17T10:00:45Z
	ExpiresAt *string `json:"expiresAt,omitempty" xml:"expiresAt,omitempty"`
	// The file name consistent with the published original file, which is not affected by changes to the asset display name.
	//
	// example:
	//
	// guide.pdf
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The location of the chunk, such as the document page number, paragraph, full image, or the start and end time of an audio or video segment.
	Location *SearchKnowledgeBaseResponseBodyDataChunksLocation `json:"location,omitempty" xml:"location,omitempty" type:"Struct"`
	// The token is valid for 15 minutes. Users with the agentcore:GetChunkMediaUrl permission for the target knowledge base can pass this token as-is to GetChunkMediaUrl to obtain the signed media URL for the chunk. Query again after the token expires.
	//
	// example:
	//
	// mt-example
	MediaToken *string `json:"mediaToken,omitempty" xml:"mediaToken,omitempty"`
	// The signed media URL returned directly in URL mode. It is valid for 15 minutes, subject to expiresAt. Do not persist or log this URL.
	//
	// example:
	//
	// https://example.com/media/clip.mp4
	MediaUrl *string `json:"mediaUrl,omitempty" xml:"mediaUrl,omitempty"`
	// The ranking score interpreted by scoreType. Normalization is not guaranteed, and scores cannot be directly compared across different modes or queries.
	//
	// example:
	//
	// 0.0325
	Score *float64 `json:"score,omitempty" xml:"score,omitempty"`
	// The detailed normalized scores for the vector, keyword, fusion, and reranking stages. Stages that are not involved are not returned.
	Scores *SearchKnowledgeBaseResponseBodyDataChunksScores `json:"scores,omitempty" xml:"scores,omitempty" type:"Struct"`
	// The source location, such as p.3 for a PDF page, s.2 for a PPT slide, or a worksheet name. This field is not returned if the location cannot be mapped.
	//
	// example:
	//
	// p.3
	SourceLocation *string `json:"sourceLocation,omitempty" xml:"sourceLocation,omitempty"`
	// The title hierarchy to which the matched chunk belongs. This field is not returned if the hierarchy cannot be located.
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

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetChunkType() *string {
	return s.ChunkType
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetContent() *string {
	return s.Content
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetContentSource() *string {
	return s.ContentSource
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetContentType() *string {
	return s.ContentType
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetFileName() *string {
	return s.FileName
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetLocation() *SearchKnowledgeBaseResponseBodyDataChunksLocation {
	return s.Location
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetMediaToken() *string {
	return s.MediaToken
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) GetMediaUrl() *string {
	return s.MediaUrl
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

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetChunkType(v string) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.ChunkType = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetContent(v string) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.Content = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetContentSource(v string) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.ContentSource = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetContentType(v string) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.ContentType = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetExpiresAt(v string) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.ExpiresAt = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetFileName(v string) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.FileName = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetLocation(v *SearchKnowledgeBaseResponseBodyDataChunksLocation) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.Location = v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetMediaToken(v string) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.MediaToken = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunks) SetMediaUrl(v string) *SearchKnowledgeBaseResponseBodyDataChunks {
	s.MediaUrl = &v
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
	if s.Location != nil {
		if err := s.Location.Validate(); err != nil {
			return err
		}
	}
	if s.Scores != nil {
		if err := s.Scores.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SearchKnowledgeBaseResponseBodyDataChunksLocation struct {
	// The left, top, right, and bottom boundaries relative to the upper-left corner of the page. This field is omitted if the image cannot be located.
	//
	// example:
	//
	// [50,80,850,620]
	BoxPx []*int32 `json:"boxPx,omitempty" xml:"boxPx,omitempty" type:"Repeated"`
	// The start time of the segment in milliseconds relative to the beginning of the original media.
	//
	// example:
	//
	// 768000
	EndMs *int64 `json:"endMs,omitempty" xml:"endMs,omitempty"`
	// The sequence number of the image at the corresponding location, starting from 1.
	//
	// example:
	//
	// 1
	Figure *int32 `json:"figure,omitempty" xml:"figure,omitempty"`
	// The type of location. page indicates a page, slide indicates a slide, paragraph indicates a paragraph, image indicates a full image, and time indicates a time interval.
	//
	// example:
	//
	// page
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The timestamp in milliseconds of the video frame matched by visual retrieval.
	//
	// example:
	//
	// 754000
	MatchedFrameMs *int64 `json:"matchedFrameMs,omitempty" xml:"matchedFrameMs,omitempty"`
	// The page number starting from 1. This field is returned only when kind is page.
	//
	// example:
	//
	// 3
	Page *int32 `json:"page,omitempty" xml:"page,omitempty"`
	// The width and height of the page in pixels. This field is omitted if the page cannot be located.
	//
	// example:
	//
	// [1200,1600]
	PageSizePx []*int32 `json:"pageSizePx,omitempty" xml:"pageSizePx,omitempty" type:"Repeated"`
	// The paragraph number starting from 1. This field is returned only when kind is paragraph.
	//
	// example:
	//
	// 5
	Paragraph *int32 `json:"paragraph,omitempty" xml:"paragraph,omitempty"`
	// The slide number starting from 1. This field is returned only when kind is slide.
	//
	// example:
	//
	// 2
	Slide *int32 `json:"slide,omitempty" xml:"slide,omitempty"`
	// The start time of the segment in milliseconds relative to the beginning of the original media.
	//
	// example:
	//
	// 750000
	StartMs *int64 `json:"startMs,omitempty" xml:"startMs,omitempty"`
}

func (s SearchKnowledgeBaseResponseBodyDataChunksLocation) String() string {
	return dara.Prettify(s)
}

func (s SearchKnowledgeBaseResponseBodyDataChunksLocation) GoString() string {
	return s.String()
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) GetBoxPx() []*int32 {
	return s.BoxPx
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) GetEndMs() *int64 {
	return s.EndMs
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) GetFigure() *int32 {
	return s.Figure
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) GetKind() *string {
	return s.Kind
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) GetMatchedFrameMs() *int64 {
	return s.MatchedFrameMs
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) GetPage() *int32 {
	return s.Page
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) GetPageSizePx() []*int32 {
	return s.PageSizePx
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) GetParagraph() *int32 {
	return s.Paragraph
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) GetSlide() *int32 {
	return s.Slide
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) GetStartMs() *int64 {
	return s.StartMs
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) SetBoxPx(v []*int32) *SearchKnowledgeBaseResponseBodyDataChunksLocation {
	s.BoxPx = v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) SetEndMs(v int64) *SearchKnowledgeBaseResponseBodyDataChunksLocation {
	s.EndMs = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) SetFigure(v int32) *SearchKnowledgeBaseResponseBodyDataChunksLocation {
	s.Figure = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) SetKind(v string) *SearchKnowledgeBaseResponseBodyDataChunksLocation {
	s.Kind = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) SetMatchedFrameMs(v int64) *SearchKnowledgeBaseResponseBodyDataChunksLocation {
	s.MatchedFrameMs = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) SetPage(v int32) *SearchKnowledgeBaseResponseBodyDataChunksLocation {
	s.Page = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) SetPageSizePx(v []*int32) *SearchKnowledgeBaseResponseBodyDataChunksLocation {
	s.PageSizePx = v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) SetParagraph(v int32) *SearchKnowledgeBaseResponseBodyDataChunksLocation {
	s.Paragraph = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) SetSlide(v int32) *SearchKnowledgeBaseResponseBodyDataChunksLocation {
	s.Slide = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) SetStartMs(v int64) *SearchKnowledgeBaseResponseBodyDataChunksLocation {
	s.StartMs = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksLocation) Validate() error {
	return dara.Validate(s)
}

type SearchKnowledgeBaseResponseBodyDataChunksScores struct {
	// The normalized score of the fusion stage. This score is not returned if the stage is not used.
	//
	// example:
	//
	// 0.85
	Fusion *float64 `json:"fusion,omitempty" xml:"fusion,omitempty"`
	// The normalized score of the keyword channel. This score is not returned if the channel is not used.
	//
	// example:
	//
	// 0.8
	Keyword *float64 `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// The normalized score of the reranking stage. This score is not returned if the stage is not used.
	//
	// example:
	//
	// 0.92
	Rerank *float64 `json:"rerank,omitempty" xml:"rerank,omitempty"`
	// The normalized score for the vector channel. This field is not returned if the vector channel is not involved.
	//
	// example:
	//
	// 0.9
	Vector *float64 `json:"vector,omitempty" xml:"vector,omitempty"`
	// The normalized score of the visual vector channel for the image-text model. This score is returned only when a visual vector match occurs.
	//
	// example:
	//
	// 0.85
	Visual *float64 `json:"visual,omitempty" xml:"visual,omitempty"`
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

func (s *SearchKnowledgeBaseResponseBodyDataChunksScores) GetVisual() *float64 {
	return s.Visual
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

func (s *SearchKnowledgeBaseResponseBodyDataChunksScores) SetVisual(v float64) *SearchKnowledgeBaseResponseBodyDataChunksScores {
	s.Visual = &v
	return s
}

func (s *SearchKnowledgeBaseResponseBodyDataChunksScores) Validate() error {
	return dara.Validate(s)
}
