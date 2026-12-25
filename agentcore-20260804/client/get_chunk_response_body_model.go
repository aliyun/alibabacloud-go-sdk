// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetChunkResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetChunkResponseBody
	GetCode() *string
	SetData(v *GetChunkResponseBodyData) *GetChunkResponseBody
	GetData() *GetChunkResponseBodyData
	SetHttpStatusCode(v int32) *GetChunkResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetChunkResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetChunkResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetChunkResponseBody
	GetSuccess() *bool
}

type GetChunkResponseBody struct {
	// The stable result code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The details of the chunk with the specified sequence number in the currently published generation of the asset.
	Data *GetChunkResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s GetChunkResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetChunkResponseBody) GoString() string {
	return s.String()
}

func (s *GetChunkResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetChunkResponseBody) GetData() *GetChunkResponseBodyData {
	return s.Data
}

func (s *GetChunkResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetChunkResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetChunkResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetChunkResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetChunkResponseBody) SetCode(v string) *GetChunkResponseBody {
	s.Code = &v
	return s
}

func (s *GetChunkResponseBody) SetData(v *GetChunkResponseBodyData) *GetChunkResponseBody {
	s.Data = v
	return s
}

func (s *GetChunkResponseBody) SetHttpStatusCode(v int32) *GetChunkResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetChunkResponseBody) SetMessage(v string) *GetChunkResponseBody {
	s.Message = &v
	return s
}

func (s *GetChunkResponseBody) SetRequestId(v string) *GetChunkResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetChunkResponseBody) SetSuccess(v bool) *GetChunkResponseBody {
	s.Success = &v
	return s
}

func (s *GetChunkResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetChunkResponseBodyData struct {
	// The asset to which the chunk belongs.
	//
	// example:
	//
	// asset-001
	AssetId *string `json:"assetId,omitempty" xml:"assetId,omitempty"`
	// The 1-based logical sequence number within the published asset. Re-chunking may change the sequence number. You must pass back the chunkToken of this item when editing.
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
	// The opaque token to be passed back as-is during updates. It is verified against the current published result at the beginning of the request. An error is reported if it has expired. It does not follow new results of concurrent publishing after a pure start or stop operation. Do not parse or generate it manually.
	//
	// example:
	//
	// ct-0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	ChunkToken *string `json:"chunkToken,omitempty" xml:"chunkToken,omitempty"`
	// The chunk type. TEXT indicates text content, IMAGE indicates a standalone image or an image in a document, and AUDIO and VIDEO indicate audio and video clips. If omitted, it is processed as TEXT.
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
	// The text source. OCR indicates recognized text, CAPTION indicates image captions, OCR_AND_CAPTION indicates a combination of both, ASR indicates transcription, SUBTITLE indicates subtitles, MIXED indicates multiple sources, and NONE indicates no text.
	//
	// example:
	//
	// OCR
	ContentSource *string `json:"contentSource,omitempty" xml:"contentSource,omitempty"`
	// The time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-10-27T02:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// Indicates whether the chunk is enabled. Disabled chunks do not participate in retrieval. Administrative permissions are still required for chunk O&M queries.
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
	// The document page number, paragraph, full image, or the start and end time of audio and video.
	Location *GetChunkResponseBodyDataLocation `json:"location,omitempty" xml:"location,omitempty" type:"Struct"`
	// The media access token. Valid for 15 minutes. Users with the agentcore:GetChunkMediaUrl permission for the target knowledge base can pass this token as-is to GetChunkMediaUrl to obtain the signed media URL for the chunk. Query again after it expires.
	//
	// example:
	//
	// mt-example
	MediaToken *string `json:"mediaToken,omitempty" xml:"mediaToken,omitempty"`
	// Follows the EB location format, such as p.3 for PDF, s.2 for PPT, or the worksheet name for a spreadsheet. The previous location is not returned if manual editing invalidates the mapping.
	//
	// example:
	//
	// p.3
	SourceLocation *string `json:"sourceLocation,omitempty" xml:"sourceLocation,omitempty"`
	// The hierarchical heading path where the chunk is located. This field is not returned if the location cannot be determined.
	//
	// example:
	//
	// Product Guide > Configuration
	TitlePath *string `json:"titlePath,omitempty" xml:"titlePath,omitempty"`
	// The time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-10-27T02:05:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s GetChunkResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetChunkResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetChunkResponseBodyData) GetAssetId() *string {
	return s.AssetId
}

func (s *GetChunkResponseBodyData) GetChunkSeq() *int32 {
	return s.ChunkSeq
}

func (s *GetChunkResponseBodyData) GetChunkSize() *int32 {
	return s.ChunkSize
}

func (s *GetChunkResponseBodyData) GetChunkToken() *string {
	return s.ChunkToken
}

func (s *GetChunkResponseBodyData) GetChunkType() *string {
	return s.ChunkType
}

func (s *GetChunkResponseBodyData) GetContent() *string {
	return s.Content
}

func (s *GetChunkResponseBodyData) GetContentSource() *string {
	return s.ContentSource
}

func (s *GetChunkResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetChunkResponseBodyData) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetChunkResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *GetChunkResponseBodyData) GetLocation() *GetChunkResponseBodyDataLocation {
	return s.Location
}

func (s *GetChunkResponseBodyData) GetMediaToken() *string {
	return s.MediaToken
}

func (s *GetChunkResponseBodyData) GetSourceLocation() *string {
	return s.SourceLocation
}

func (s *GetChunkResponseBodyData) GetTitlePath() *string {
	return s.TitlePath
}

func (s *GetChunkResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetChunkResponseBodyData) SetAssetId(v string) *GetChunkResponseBodyData {
	s.AssetId = &v
	return s
}

func (s *GetChunkResponseBodyData) SetChunkSeq(v int32) *GetChunkResponseBodyData {
	s.ChunkSeq = &v
	return s
}

func (s *GetChunkResponseBodyData) SetChunkSize(v int32) *GetChunkResponseBodyData {
	s.ChunkSize = &v
	return s
}

func (s *GetChunkResponseBodyData) SetChunkToken(v string) *GetChunkResponseBodyData {
	s.ChunkToken = &v
	return s
}

func (s *GetChunkResponseBodyData) SetChunkType(v string) *GetChunkResponseBodyData {
	s.ChunkType = &v
	return s
}

func (s *GetChunkResponseBodyData) SetContent(v string) *GetChunkResponseBodyData {
	s.Content = &v
	return s
}

func (s *GetChunkResponseBodyData) SetContentSource(v string) *GetChunkResponseBodyData {
	s.ContentSource = &v
	return s
}

func (s *GetChunkResponseBodyData) SetCreatedAt(v string) *GetChunkResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetChunkResponseBodyData) SetEnabled(v bool) *GetChunkResponseBodyData {
	s.Enabled = &v
	return s
}

func (s *GetChunkResponseBodyData) SetFileName(v string) *GetChunkResponseBodyData {
	s.FileName = &v
	return s
}

func (s *GetChunkResponseBodyData) SetLocation(v *GetChunkResponseBodyDataLocation) *GetChunkResponseBodyData {
	s.Location = v
	return s
}

func (s *GetChunkResponseBodyData) SetMediaToken(v string) *GetChunkResponseBodyData {
	s.MediaToken = &v
	return s
}

func (s *GetChunkResponseBodyData) SetSourceLocation(v string) *GetChunkResponseBodyData {
	s.SourceLocation = &v
	return s
}

func (s *GetChunkResponseBodyData) SetTitlePath(v string) *GetChunkResponseBodyData {
	s.TitlePath = &v
	return s
}

func (s *GetChunkResponseBodyData) SetUpdatedAt(v string) *GetChunkResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *GetChunkResponseBodyData) Validate() error {
	if s.Location != nil {
		if err := s.Location.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetChunkResponseBodyDataLocation struct {
	// The left, top, right, and bottom boundaries relative to the upper-left corner of the page in sequence. This field is omitted when the location cannot be determined.
	//
	// example:
	//
	// [50,80,850,620]
	BoxPx []*int32 `json:"boxPx,omitempty" xml:"boxPx,omitempty" type:"Repeated"`
	// The number of milliseconds relative to the start of the original media.
	//
	// example:
	//
	// 768000
	EndMs *int64 `json:"endMs,omitempty" xml:"endMs,omitempty"`
	// The 1-based sequence number of the image at the corresponding location.
	//
	// example:
	//
	// 1
	Figure *int32 `json:"figure,omitempty" xml:"figure,omitempty"`
	// The location type. page indicates a page, slide indicates a slide, paragraph indicates a paragraph, image indicates a full image, and time indicates a time interval.
	//
	// example:
	//
	// page
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The millisecond position of the video frame matched by visual retrieval.
	//
	// example:
	//
	// 754000
	MatchedFrameMs *int64 `json:"matchedFrameMs,omitempty" xml:"matchedFrameMs,omitempty"`
	// The 1-based page number. This field is returned only when kind is page.
	//
	// example:
	//
	// 3
	Page *int32 `json:"page,omitempty" xml:"page,omitempty"`
	// The width and height in sequence. This field is omitted when the page cannot be located.
	//
	// example:
	//
	// [1200,1600]
	PageSizePx []*int32 `json:"pageSizePx,omitempty" xml:"pageSizePx,omitempty" type:"Repeated"`
	// The 1-based paragraph number. This field is returned only when kind is paragraph.
	//
	// example:
	//
	// 5
	Paragraph *int32 `json:"paragraph,omitempty" xml:"paragraph,omitempty"`
	// The 1-based slide number. This field is returned only when kind is slide.
	//
	// example:
	//
	// 2
	Slide *int32 `json:"slide,omitempty" xml:"slide,omitempty"`
	// The number of milliseconds relative to the start of the original media.
	//
	// example:
	//
	// 750000
	StartMs *int64 `json:"startMs,omitempty" xml:"startMs,omitempty"`
}

func (s GetChunkResponseBodyDataLocation) String() string {
	return dara.Prettify(s)
}

func (s GetChunkResponseBodyDataLocation) GoString() string {
	return s.String()
}

func (s *GetChunkResponseBodyDataLocation) GetBoxPx() []*int32 {
	return s.BoxPx
}

func (s *GetChunkResponseBodyDataLocation) GetEndMs() *int64 {
	return s.EndMs
}

func (s *GetChunkResponseBodyDataLocation) GetFigure() *int32 {
	return s.Figure
}

func (s *GetChunkResponseBodyDataLocation) GetKind() *string {
	return s.Kind
}

func (s *GetChunkResponseBodyDataLocation) GetMatchedFrameMs() *int64 {
	return s.MatchedFrameMs
}

func (s *GetChunkResponseBodyDataLocation) GetPage() *int32 {
	return s.Page
}

func (s *GetChunkResponseBodyDataLocation) GetPageSizePx() []*int32 {
	return s.PageSizePx
}

func (s *GetChunkResponseBodyDataLocation) GetParagraph() *int32 {
	return s.Paragraph
}

func (s *GetChunkResponseBodyDataLocation) GetSlide() *int32 {
	return s.Slide
}

func (s *GetChunkResponseBodyDataLocation) GetStartMs() *int64 {
	return s.StartMs
}

func (s *GetChunkResponseBodyDataLocation) SetBoxPx(v []*int32) *GetChunkResponseBodyDataLocation {
	s.BoxPx = v
	return s
}

func (s *GetChunkResponseBodyDataLocation) SetEndMs(v int64) *GetChunkResponseBodyDataLocation {
	s.EndMs = &v
	return s
}

func (s *GetChunkResponseBodyDataLocation) SetFigure(v int32) *GetChunkResponseBodyDataLocation {
	s.Figure = &v
	return s
}

func (s *GetChunkResponseBodyDataLocation) SetKind(v string) *GetChunkResponseBodyDataLocation {
	s.Kind = &v
	return s
}

func (s *GetChunkResponseBodyDataLocation) SetMatchedFrameMs(v int64) *GetChunkResponseBodyDataLocation {
	s.MatchedFrameMs = &v
	return s
}

func (s *GetChunkResponseBodyDataLocation) SetPage(v int32) *GetChunkResponseBodyDataLocation {
	s.Page = &v
	return s
}

func (s *GetChunkResponseBodyDataLocation) SetPageSizePx(v []*int32) *GetChunkResponseBodyDataLocation {
	s.PageSizePx = v
	return s
}

func (s *GetChunkResponseBodyDataLocation) SetParagraph(v int32) *GetChunkResponseBodyDataLocation {
	s.Paragraph = &v
	return s
}

func (s *GetChunkResponseBodyDataLocation) SetSlide(v int32) *GetChunkResponseBodyDataLocation {
	s.Slide = &v
	return s
}

func (s *GetChunkResponseBodyDataLocation) SetStartMs(v int64) *GetChunkResponseBodyDataLocation {
	s.StartMs = &v
	return s
}

func (s *GetChunkResponseBodyDataLocation) Validate() error {
	return dara.Validate(s)
}
