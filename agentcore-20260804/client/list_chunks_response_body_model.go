// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListChunksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListChunksResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *ListChunksResponseBody
	GetHttpStatusCode() *int32
	SetItems(v []*ListChunksResponseBodyItems) *ListChunksResponseBody
	GetItems() []*ListChunksResponseBodyItems
	SetMaxResults(v int32) *ListChunksResponseBody
	GetMaxResults() *int32
	SetMessage(v string) *ListChunksResponseBody
	GetMessage() *string
	SetNextToken(v string) *ListChunksResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListChunksResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListChunksResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListChunksResponseBody
	GetTotalCount() *int64
}

type ListChunksResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The actual HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The currently published chunks. Chunks are sorted by chunkSeq within a single asset, and by assetId and chunkSeq across multiple assets.
	Items []*ListChunksResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The page size used for this request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The description of the masking result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The token used to retrieve the next page of results. Pass the nextToken value from the previous response to continue pagination. If the value is empty, all results have been returned.
	//
	// example:
	//
	// opaque-next-token
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request trace ID.
	//
	// example:
	//
	// 01A00000-0000-0000-0000-000000000001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// The total number of chunks that match the filter conditions in the currently published generation of the asset. This parameter is returned only when assetId is specified and is not returned for cross-asset queries.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListChunksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListChunksResponseBody) GoString() string {
	return s.String()
}

func (s *ListChunksResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListChunksResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListChunksResponseBody) GetItems() []*ListChunksResponseBodyItems {
	return s.Items
}

func (s *ListChunksResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListChunksResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListChunksResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListChunksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListChunksResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListChunksResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListChunksResponseBody) SetCode(v string) *ListChunksResponseBody {
	s.Code = &v
	return s
}

func (s *ListChunksResponseBody) SetHttpStatusCode(v int32) *ListChunksResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListChunksResponseBody) SetItems(v []*ListChunksResponseBodyItems) *ListChunksResponseBody {
	s.Items = v
	return s
}

func (s *ListChunksResponseBody) SetMaxResults(v int32) *ListChunksResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListChunksResponseBody) SetMessage(v string) *ListChunksResponseBody {
	s.Message = &v
	return s
}

func (s *ListChunksResponseBody) SetNextToken(v string) *ListChunksResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListChunksResponseBody) SetRequestId(v string) *ListChunksResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListChunksResponseBody) SetSuccess(v bool) *ListChunksResponseBody {
	s.Success = &v
	return s
}

func (s *ListChunksResponseBody) SetTotalCount(v int64) *ListChunksResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListChunksResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListChunksResponseBodyItems struct {
	// The asset to which the chunk belongs.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The logical sequence number starting from 1 within the published asset. Re-chunking may change the sequence number. You must pass back the chunkToken of this item when editing.
	//
	// example:
	//
	// 1
	ChunkSeq *int32 `json:"chunkSeq,omitempty" xml:"chunkSeq,omitempty"`
	// The number of UTF-16 code units in the chunk content, following the ChunkSize metric of EB.
	//
	// example:
	//
	// 512
	ChunkSize *int32 `json:"chunkSize,omitempty" xml:"chunkSize,omitempty"`
	// The opaque token that must be passed back exactly as received during updates. The token is validated against the current published results at the beginning of the request. An error is returned if the token has expired. The token does not track new concurrently published results after a simple start or stop operation. Do not parse or generate this token.
	//
	// example:
	//
	// ct-0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	ChunkToken *string `json:"chunkToken,omitempty" xml:"chunkToken,omitempty"`
	// TEXT indicates body text, IMAGE indicates a standalone image or an image in a document, and AUDIO and VIDEO indicate audio and video clips.
	//
	// example:
	//
	// IMAGE
	ChunkType *string `json:"chunkType,omitempty" xml:"chunkType,omitempty"`
	// The content of the currently published chunk.
	//
	// example:
	//
	// Welcome to the product
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// OCR indicates recognized text, CAPTION indicates an image caption, OCR_AND_CAPTION indicates a combination of both, ASR indicates transcription, SUBTITLE indicates a subtitle, MIXED indicates multiple sources, and NONE indicates no text.
	//
	// example:
	//
	// OCR
	ContentSource *string `json:"contentSource,omitempty" xml:"contentSource,omitempty"`
	// The creation time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-10-27T02:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// Disabled chunks are not included in searches. Administrative permissions are still required for chunk O&M queries.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The name of the original file corresponding to the published chunk.
	//
	// example:
	//
	// guide.pdf
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// The document page number, paragraph, full image, or the start and end time of the audio or video.
	Location *ListChunksResponseBodyItemsLocation `json:"location,omitempty" xml:"location,omitempty" type:"Struct"`
	// The token is valid for 15 minutes. Users with the agentcore:GetChunkMediaUrl permission on the target knowledge base can pass this token exactly as received to GetChunkMediaUrl to obtain the signed media URL for the chunk. Query again if the token expires.
	//
	// example:
	//
	// mt-example
	MediaToken *string `json:"mediaToken,omitempty" xml:"mediaToken,omitempty"`
	// The location in the original file, following the EB format, such as p.3 for PDF, s.2 for PPT, or the worksheet name for spreadsheets. The old location is not returned if manual editing invalidates the mapping.
	//
	// example:
	//
	// p.3
	SourceLocation *string `json:"sourceLocation,omitempty" xml:"sourceLocation,omitempty"`
	// The hierarchical title path where the chunk is located. This parameter is not returned if the location cannot be determined.
	//
	// example:
	//
	// Product Guide > Configuration
	TitlePath *string `json:"titlePath,omitempty" xml:"titlePath,omitempty"`
	// The creation time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-10-27T02:05:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s ListChunksResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListChunksResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListChunksResponseBodyItems) GetAssetId() *string {
	return s.AssetId
}

func (s *ListChunksResponseBodyItems) GetChunkSeq() *int32 {
	return s.ChunkSeq
}

func (s *ListChunksResponseBodyItems) GetChunkSize() *int32 {
	return s.ChunkSize
}

func (s *ListChunksResponseBodyItems) GetChunkToken() *string {
	return s.ChunkToken
}

func (s *ListChunksResponseBodyItems) GetChunkType() *string {
	return s.ChunkType
}

func (s *ListChunksResponseBodyItems) GetContent() *string {
	return s.Content
}

func (s *ListChunksResponseBodyItems) GetContentSource() *string {
	return s.ContentSource
}

func (s *ListChunksResponseBodyItems) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListChunksResponseBodyItems) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListChunksResponseBodyItems) GetFileName() *string {
	return s.FileName
}

func (s *ListChunksResponseBodyItems) GetLocation() *ListChunksResponseBodyItemsLocation {
	return s.Location
}

func (s *ListChunksResponseBodyItems) GetMediaToken() *string {
	return s.MediaToken
}

func (s *ListChunksResponseBodyItems) GetSourceLocation() *string {
	return s.SourceLocation
}

func (s *ListChunksResponseBodyItems) GetTitlePath() *string {
	return s.TitlePath
}

func (s *ListChunksResponseBodyItems) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ListChunksResponseBodyItems) SetAssetId(v string) *ListChunksResponseBodyItems {
	s.AssetId = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetChunkSeq(v int32) *ListChunksResponseBodyItems {
	s.ChunkSeq = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetChunkSize(v int32) *ListChunksResponseBodyItems {
	s.ChunkSize = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetChunkToken(v string) *ListChunksResponseBodyItems {
	s.ChunkToken = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetChunkType(v string) *ListChunksResponseBodyItems {
	s.ChunkType = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetContent(v string) *ListChunksResponseBodyItems {
	s.Content = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetContentSource(v string) *ListChunksResponseBodyItems {
	s.ContentSource = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetCreatedAt(v string) *ListChunksResponseBodyItems {
	s.CreatedAt = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetEnabled(v bool) *ListChunksResponseBodyItems {
	s.Enabled = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetFileName(v string) *ListChunksResponseBodyItems {
	s.FileName = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetLocation(v *ListChunksResponseBodyItemsLocation) *ListChunksResponseBodyItems {
	s.Location = v
	return s
}

func (s *ListChunksResponseBodyItems) SetMediaToken(v string) *ListChunksResponseBodyItems {
	s.MediaToken = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetSourceLocation(v string) *ListChunksResponseBodyItems {
	s.SourceLocation = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetTitlePath(v string) *ListChunksResponseBodyItems {
	s.TitlePath = &v
	return s
}

func (s *ListChunksResponseBodyItems) SetUpdatedAt(v string) *ListChunksResponseBodyItems {
	s.UpdatedAt = &v
	return s
}

func (s *ListChunksResponseBodyItems) Validate() error {
	if s.Location != nil {
		if err := s.Location.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListChunksResponseBodyItemsLocation struct {
	// The left, top, right, and bottom boundaries relative to the upper-left corner of the page. This parameter is omitted if the image cannot be located.
	//
	// example:
	//
	// [50,80,850,620]
	BoxPx []*int32 `json:"boxPx,omitempty" xml:"boxPx,omitempty" type:"Repeated"`
	// The start time in milliseconds relative to the beginning of the original media.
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
	// page indicates a page, slide indicates a slide, paragraph indicates a paragraph, image indicates a full image, and time indicates a time interval.
	//
	// example:
	//
	// page
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The time in milliseconds of the video frame matched by visual search.
	//
	// example:
	//
	// 754000
	MatchedFrameMs *int64 `json:"matchedFrameMs,omitempty" xml:"matchedFrameMs,omitempty"`
	// The page number starting from 1. This parameter is returned only when kind is set to page.
	//
	// example:
	//
	// 3
	Page *int32 `json:"page,omitempty" xml:"page,omitempty"`
	// The width and height of the page in pixels. This parameter is omitted if the page cannot be located.
	//
	// example:
	//
	// [1200,1600]
	PageSizePx []*int32 `json:"pageSizePx,omitempty" xml:"pageSizePx,omitempty" type:"Repeated"`
	// The paragraph number starting from 1. This parameter is returned only when kind is set to paragraph.
	//
	// example:
	//
	// 5
	Paragraph *int32 `json:"paragraph,omitempty" xml:"paragraph,omitempty"`
	// The slide number starting from 1. This parameter is returned only when kind is set to slide.
	//
	// example:
	//
	// 2
	Slide *int32 `json:"slide,omitempty" xml:"slide,omitempty"`
	// The start time in milliseconds relative to the beginning of the original media.
	//
	// example:
	//
	// 750000
	StartMs *int64 `json:"startMs,omitempty" xml:"startMs,omitempty"`
}

func (s ListChunksResponseBodyItemsLocation) String() string {
	return dara.Prettify(s)
}

func (s ListChunksResponseBodyItemsLocation) GoString() string {
	return s.String()
}

func (s *ListChunksResponseBodyItemsLocation) GetBoxPx() []*int32 {
	return s.BoxPx
}

func (s *ListChunksResponseBodyItemsLocation) GetEndMs() *int64 {
	return s.EndMs
}

func (s *ListChunksResponseBodyItemsLocation) GetFigure() *int32 {
	return s.Figure
}

func (s *ListChunksResponseBodyItemsLocation) GetKind() *string {
	return s.Kind
}

func (s *ListChunksResponseBodyItemsLocation) GetMatchedFrameMs() *int64 {
	return s.MatchedFrameMs
}

func (s *ListChunksResponseBodyItemsLocation) GetPage() *int32 {
	return s.Page
}

func (s *ListChunksResponseBodyItemsLocation) GetPageSizePx() []*int32 {
	return s.PageSizePx
}

func (s *ListChunksResponseBodyItemsLocation) GetParagraph() *int32 {
	return s.Paragraph
}

func (s *ListChunksResponseBodyItemsLocation) GetSlide() *int32 {
	return s.Slide
}

func (s *ListChunksResponseBodyItemsLocation) GetStartMs() *int64 {
	return s.StartMs
}

func (s *ListChunksResponseBodyItemsLocation) SetBoxPx(v []*int32) *ListChunksResponseBodyItemsLocation {
	s.BoxPx = v
	return s
}

func (s *ListChunksResponseBodyItemsLocation) SetEndMs(v int64) *ListChunksResponseBodyItemsLocation {
	s.EndMs = &v
	return s
}

func (s *ListChunksResponseBodyItemsLocation) SetFigure(v int32) *ListChunksResponseBodyItemsLocation {
	s.Figure = &v
	return s
}

func (s *ListChunksResponseBodyItemsLocation) SetKind(v string) *ListChunksResponseBodyItemsLocation {
	s.Kind = &v
	return s
}

func (s *ListChunksResponseBodyItemsLocation) SetMatchedFrameMs(v int64) *ListChunksResponseBodyItemsLocation {
	s.MatchedFrameMs = &v
	return s
}

func (s *ListChunksResponseBodyItemsLocation) SetPage(v int32) *ListChunksResponseBodyItemsLocation {
	s.Page = &v
	return s
}

func (s *ListChunksResponseBodyItemsLocation) SetPageSizePx(v []*int32) *ListChunksResponseBodyItemsLocation {
	s.PageSizePx = v
	return s
}

func (s *ListChunksResponseBodyItemsLocation) SetParagraph(v int32) *ListChunksResponseBodyItemsLocation {
	s.Paragraph = &v
	return s
}

func (s *ListChunksResponseBodyItemsLocation) SetSlide(v int32) *ListChunksResponseBodyItemsLocation {
	s.Slide = &v
	return s
}

func (s *ListChunksResponseBodyItemsLocation) SetStartMs(v int64) *ListChunksResponseBodyItemsLocation {
	s.StartMs = &v
	return s
}

func (s *ListChunksResponseBodyItemsLocation) Validate() error {
	return dara.Validate(s)
}
