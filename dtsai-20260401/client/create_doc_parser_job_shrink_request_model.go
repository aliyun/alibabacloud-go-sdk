// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDocParserJobShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentName(v string) *CreateDocParserJobShrinkRequest
	GetAgentName() *string
	SetAsrLanguage(v string) *CreateDocParserJobShrinkRequest
	GetAsrLanguage() *string
	SetAudioClipOutput(v bool) *CreateDocParserJobShrinkRequest
	GetAudioClipOutput() *bool
	SetAudioWindowSeconds(v int32) *CreateDocParserJobShrinkRequest
	GetAudioWindowSeconds() *int32
	SetChunkSummary(v bool) *CreateDocParserJobShrinkRequest
	GetChunkSummary() *bool
	SetDocumentStructure(v bool) *CreateDocParserJobShrinkRequest
	GetDocumentStructure() *bool
	SetFileFormat(v string) *CreateDocParserJobShrinkRequest
	GetFileFormat() *string
	SetFileName(v string) *CreateDocParserJobShrinkRequest
	GetFileName() *string
	SetFileUrl(v string) *CreateDocParserJobShrinkRequest
	GetFileUrl() *string
	SetFrameOutput(v bool) *CreateDocParserJobShrinkRequest
	GetFrameOutput() *bool
	SetGlobalSummary(v bool) *CreateDocParserJobShrinkRequest
	GetGlobalSummary() *bool
	SetImageMode(v string) *CreateDocParserJobShrinkRequest
	GetImageMode() *string
	SetImageUnderstanding(v string) *CreateDocParserJobShrinkRequest
	GetImageUnderstanding() *string
	SetMediaChunkIntervalSeconds(v int32) *CreateDocParserJobShrinkRequest
	GetMediaChunkIntervalSeconds() *int32
	SetMediaChunkStrategy(v string) *CreateDocParserJobShrinkRequest
	GetMediaChunkStrategy() *string
	SetMediaFramesPerMinute(v float64) *CreateDocParserJobShrinkRequest
	GetMediaFramesPerMinute() *float64
	SetMediaMaxFrameBudget(v int32) *CreateDocParserJobShrinkRequest
	GetMediaMaxFrameBudget() *int32
	SetMediaMinFrameBudget(v int32) *CreateDocParserJobShrinkRequest
	GetMediaMinFrameBudget() *int32
	SetOssFileUrl(v string) *CreateDocParserJobShrinkRequest
	GetOssFileUrl() *string
	SetOutputFormat(v string) *CreateDocParserJobShrinkRequest
	GetOutputFormat() *string
	SetParseScene(v string) *CreateDocParserJobShrinkRequest
	GetParseScene() *string
	SetRegionId(v string) *CreateDocParserJobShrinkRequest
	GetRegionId() *string
	SetReservedShrink(v string) *CreateDocParserJobShrinkRequest
	GetReservedShrink() *string
	SetResponseMode(v string) *CreateDocParserJobShrinkRequest
	GetResponseMode() *string
	SetResultType(v string) *CreateDocParserJobShrinkRequest
	GetResultType() *string
	SetTableFormat(v string) *CreateDocParserJobShrinkRequest
	GetTableFormat() *string
}

type CreateDocParserJobShrinkRequest struct {
	// The agent name.
	//
	// example:
	//
	// codex
	AgentName *string `json:"AgentName,omitempty" xml:"AgentName,omitempty"`
	// The language hint for Automatic Speech Recognition (ASR). Valid values: auto, zh, and en. Default value: auto. When auto is used, the language field in the result is empty.
	//
	// example:
	//
	// zh
	AsrLanguage *string `json:"AsrLanguage,omitempty" xml:"AsrLanguage,omitempty"`
	// Specifies whether to output segmented audio clips to OSS. Default value: true.
	//
	// example:
	//
	// true
	AudioClipOutput *bool `json:"AudioClipOutput,omitempty" xml:"AudioClipOutput,omitempty"`
	// The audio chunk window duration in seconds. This parameter takes effect only for pure audio. Valid values: 10 to 600. If this parameter is passed in a video request, an InvalidParameter error is returned.
	//
	// example:
	//
	// 200
	AudioWindowSeconds *int32 `json:"AudioWindowSeconds,omitempty" xml:"AudioWindowSeconds,omitempty"`
	// Specifies whether to generate a one-sentence summary for each segment. Default value: true.
	//
	// example:
	//
	// true
	ChunkSummary *bool `json:"ChunkSummary,omitempty" xml:"ChunkSummary,omitempty"`
	// Specifies whether to extract the table of contents and section structure of the document. Default value: false.
	//
	// example:
	//
	// false
	DocumentStructure *bool `json:"DocumentStructure,omitempty" xml:"DocumentStructure,omitempty"`
	// The format of the input file. Valid values:
	//
	// - **pdf**: PDF file.
	//
	// - **docx**: Word document (DOCX format).
	//
	// - **doc**: Word document (DOC format).
	//
	// - **pptx**: PowerPoint presentation (PPTX format).
	//
	// - **ppt**: PowerPoint presentation (PPT format).
	//
	// - **txt**: Plain text file.
	//
	// - **md**: Markdown file.
	//
	// - **png**: PNG image.
	//
	// - **jpg**: JPG image.
	//
	// - **jpeg**: JPEG image.
	//
	// This parameter is required.
	//
	// example:
	//
	// pdf
	FileFormat *string `json:"FileFormat,omitempty" xml:"FileFormat,omitempty"`
	// The name of the file. The name must include the file name extension.
	//
	// This parameter is required.
	//
	// example:
	//
	// document.pdf
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The HTTP or HTTPS URL of the file to be parsed.
	//
	// > SDKs in various languages also provide the `CreateDocParserJobAdvance` method, which allows you to directly pass a local file stream (such as InputStream in Java) without uploading the file to OSS and constructing a FileUrl in advance. When you use the Advance method, use the `FileUrlObject` parameter (file stream) instead of the `FileUrl` parameter (URL string), and keep other request parameters unchanged. The SDK automatically performs the following operations:
	//
	// > 1. Obtains temporary OSS upload credentials.
	//
	// > 2. Uploads the file stream directly to OSS.
	//
	// > 3. Calls the CreateDocParserJob operation by using the generated OSS URL.
	//
	// example:
	//
	// https://xxx.oss-cn-beijing.aliyuncs.com/document.pdf?Expires=xxx&OSSAccessKeyId=xxx&Signature=xxx
	FileUrl *string `json:"FileUrl,omitempty" xml:"FileUrl,omitempty"`
	// Specifies whether to output the original images of keyframes to OSS. This parameter takes effect only for videos. Default value: true. The media references in the result are oss:// protocol addresses, and the caller must have OSS permissions to read them.
	//
	// example:
	//
	// true
	FrameOutput *bool `json:"FrameOutput,omitempty" xml:"FrameOutput,omitempty"`
	// Specifies whether to generate a global summary for the entire media. Default value: true.
	//
	// example:
	//
	// true
	GlobalSummary *bool `json:"GlobalSummary,omitempty" xml:"GlobalSummary,omitempty"`
	// The image hosting mode. Valid values: ignore, base64, placeholder, and oss. Default value: oss. In oss mode, image links are returned in the body text.
	//
	// example:
	//
	// ignore
	ImageMode *string `json:"ImageMode,omitempty" xml:"ImageMode,omitempty"`
	// Specifies whether to generate image understanding text. Valid values: full and none. Default value: full.
	//
	// example:
	//
	// full
	ImageUnderstanding *string `json:"ImageUnderstanding,omitempty" xml:"ImageUnderstanding,omitempty"`
	// The media chunk interval in seconds. This parameter takes effect only for videos. It specifies the duration of each segment in seconds when the interval strategy is used. Valid values: 5 to 600.
	//
	// example:
	//
	// 200
	MediaChunkIntervalSeconds *int32 `json:"MediaChunkIntervalSeconds,omitempty" xml:"MediaChunkIntervalSeconds,omitempty"`
	// The chunking strategy. This parameter takes effect only for videos. Valid values: scene and interval. Default value: scene. In scene mode, the video is chunked by scene. In interval mode, the video is chunked at fixed intervals.
	//
	// example:
	//
	// scene
	MediaChunkStrategy *string `json:"MediaChunkStrategy,omitempty" xml:"MediaChunkStrategy,omitempty"`
	// The number of frames extracted per minute. This parameter takes effect only for videos. Valid values: 0 to 30. A value of 0 indicates that the dynamic frame budget is disabled.
	//
	// example:
	//
	// 200
	MediaFramesPerMinute *float64 `json:"MediaFramesPerMinute,omitempty" xml:"MediaFramesPerMinute,omitempty"`
	// The maximum media frame budget. This parameter takes effect only for videos. It specifies the upper limit of the frame budget. Valid values: 1 to 600. If the lower limit is also set, the lower limit cannot be greater than the upper limit.
	//
	// example:
	//
	// 200
	MediaMaxFrameBudget *int32 `json:"MediaMaxFrameBudget,omitempty" xml:"MediaMaxFrameBudget,omitempty"`
	// The minimum media frame budget. This parameter takes effect only for videos. It specifies the lower limit of the frame budget. Valid values: 1 to 600. If the upper limit is also set, the lower limit cannot be greater than the upper limit.
	//
	// example:
	//
	// 100
	MediaMinFrameBudget *int32 `json:"MediaMinFrameBudget,omitempty" xml:"MediaMinFrameBudget,omitempty"`
	// The OSS file URL.
	//
	// example:
	//
	// https://pop-file-upload-cn-beijing.oss-cn-beijing.aliyuncs.com/121852226****
	OssFileUrl *string `json:"OssFileUrl,omitempty" xml:"OssFileUrl,omitempty"`
	// The output format of the parsing result. Valid values:
	//
	// - **markdown**: Markdown format.
	//
	// This parameter is required.
	//
	// example:
	//
	// markdown
	OutputFormat *string `json:"OutputFormat,omitempty" xml:"OutputFormat,omitempty"`
	// The parsing scene. This parameter takes effect only for document and image parsing. Valid values: general and formula_ocr. Default value: general. In formula_ocr mode, full-page OCR is performed, and formulas are output in LaTeX format.
	//
	// example:
	//
	// formula_ocr
	ParseScene *string `json:"ParseScene,omitempty" xml:"ParseScene,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// Reserved for system use. You do not need to specify this parameter.
	//
	// example:
	//
	// {}
	ReservedShrink *string `json:"Reserved,omitempty" xml:"Reserved,omitempty"`
	// The response mode. Valid values: async and sync. Default value: async. In async mode, only the JobId is returned, and the caller must poll for the result. In sync mode, the parsing result is returned synchronously within the same request. For more information, see the response description below.
	//
	// example:
	//
	// sync
	ResponseMode *string `json:"ResponseMode,omitempty" xml:"ResponseMode,omitempty"`
	// The result return method. Valid values: content and url. Default value: content. In content mode, the Markdown body text is returned. In url mode, a temporary OSS download URL is returned.
	//
	// example:
	//
	// content
	ResultType *string `json:"ResultType,omitempty" xml:"ResultType,omitempty"`
	// The table format. Valid values: html and markdown. Default value: markdown.
	//
	// example:
	//
	// html
	TableFormat *string `json:"TableFormat,omitempty" xml:"TableFormat,omitempty"`
}

func (s CreateDocParserJobShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDocParserJobShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateDocParserJobShrinkRequest) GetAgentName() *string {
	return s.AgentName
}

func (s *CreateDocParserJobShrinkRequest) GetAsrLanguage() *string {
	return s.AsrLanguage
}

func (s *CreateDocParserJobShrinkRequest) GetAudioClipOutput() *bool {
	return s.AudioClipOutput
}

func (s *CreateDocParserJobShrinkRequest) GetAudioWindowSeconds() *int32 {
	return s.AudioWindowSeconds
}

func (s *CreateDocParserJobShrinkRequest) GetChunkSummary() *bool {
	return s.ChunkSummary
}

func (s *CreateDocParserJobShrinkRequest) GetDocumentStructure() *bool {
	return s.DocumentStructure
}

func (s *CreateDocParserJobShrinkRequest) GetFileFormat() *string {
	return s.FileFormat
}

func (s *CreateDocParserJobShrinkRequest) GetFileName() *string {
	return s.FileName
}

func (s *CreateDocParserJobShrinkRequest) GetFileUrl() *string {
	return s.FileUrl
}

func (s *CreateDocParserJobShrinkRequest) GetFrameOutput() *bool {
	return s.FrameOutput
}

func (s *CreateDocParserJobShrinkRequest) GetGlobalSummary() *bool {
	return s.GlobalSummary
}

func (s *CreateDocParserJobShrinkRequest) GetImageMode() *string {
	return s.ImageMode
}

func (s *CreateDocParserJobShrinkRequest) GetImageUnderstanding() *string {
	return s.ImageUnderstanding
}

func (s *CreateDocParserJobShrinkRequest) GetMediaChunkIntervalSeconds() *int32 {
	return s.MediaChunkIntervalSeconds
}

func (s *CreateDocParserJobShrinkRequest) GetMediaChunkStrategy() *string {
	return s.MediaChunkStrategy
}

func (s *CreateDocParserJobShrinkRequest) GetMediaFramesPerMinute() *float64 {
	return s.MediaFramesPerMinute
}

func (s *CreateDocParserJobShrinkRequest) GetMediaMaxFrameBudget() *int32 {
	return s.MediaMaxFrameBudget
}

func (s *CreateDocParserJobShrinkRequest) GetMediaMinFrameBudget() *int32 {
	return s.MediaMinFrameBudget
}

func (s *CreateDocParserJobShrinkRequest) GetOssFileUrl() *string {
	return s.OssFileUrl
}

func (s *CreateDocParserJobShrinkRequest) GetOutputFormat() *string {
	return s.OutputFormat
}

func (s *CreateDocParserJobShrinkRequest) GetParseScene() *string {
	return s.ParseScene
}

func (s *CreateDocParserJobShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateDocParserJobShrinkRequest) GetReservedShrink() *string {
	return s.ReservedShrink
}

func (s *CreateDocParserJobShrinkRequest) GetResponseMode() *string {
	return s.ResponseMode
}

func (s *CreateDocParserJobShrinkRequest) GetResultType() *string {
	return s.ResultType
}

func (s *CreateDocParserJobShrinkRequest) GetTableFormat() *string {
	return s.TableFormat
}

func (s *CreateDocParserJobShrinkRequest) SetAgentName(v string) *CreateDocParserJobShrinkRequest {
	s.AgentName = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetAsrLanguage(v string) *CreateDocParserJobShrinkRequest {
	s.AsrLanguage = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetAudioClipOutput(v bool) *CreateDocParserJobShrinkRequest {
	s.AudioClipOutput = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetAudioWindowSeconds(v int32) *CreateDocParserJobShrinkRequest {
	s.AudioWindowSeconds = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetChunkSummary(v bool) *CreateDocParserJobShrinkRequest {
	s.ChunkSummary = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetDocumentStructure(v bool) *CreateDocParserJobShrinkRequest {
	s.DocumentStructure = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetFileFormat(v string) *CreateDocParserJobShrinkRequest {
	s.FileFormat = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetFileName(v string) *CreateDocParserJobShrinkRequest {
	s.FileName = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetFileUrl(v string) *CreateDocParserJobShrinkRequest {
	s.FileUrl = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetFrameOutput(v bool) *CreateDocParserJobShrinkRequest {
	s.FrameOutput = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetGlobalSummary(v bool) *CreateDocParserJobShrinkRequest {
	s.GlobalSummary = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetImageMode(v string) *CreateDocParserJobShrinkRequest {
	s.ImageMode = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetImageUnderstanding(v string) *CreateDocParserJobShrinkRequest {
	s.ImageUnderstanding = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetMediaChunkIntervalSeconds(v int32) *CreateDocParserJobShrinkRequest {
	s.MediaChunkIntervalSeconds = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetMediaChunkStrategy(v string) *CreateDocParserJobShrinkRequest {
	s.MediaChunkStrategy = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetMediaFramesPerMinute(v float64) *CreateDocParserJobShrinkRequest {
	s.MediaFramesPerMinute = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetMediaMaxFrameBudget(v int32) *CreateDocParserJobShrinkRequest {
	s.MediaMaxFrameBudget = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetMediaMinFrameBudget(v int32) *CreateDocParserJobShrinkRequest {
	s.MediaMinFrameBudget = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetOssFileUrl(v string) *CreateDocParserJobShrinkRequest {
	s.OssFileUrl = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetOutputFormat(v string) *CreateDocParserJobShrinkRequest {
	s.OutputFormat = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetParseScene(v string) *CreateDocParserJobShrinkRequest {
	s.ParseScene = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetRegionId(v string) *CreateDocParserJobShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetReservedShrink(v string) *CreateDocParserJobShrinkRequest {
	s.ReservedShrink = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetResponseMode(v string) *CreateDocParserJobShrinkRequest {
	s.ResponseMode = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetResultType(v string) *CreateDocParserJobShrinkRequest {
	s.ResultType = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) SetTableFormat(v string) *CreateDocParserJobShrinkRequest {
	s.TableFormat = &v
	return s
}

func (s *CreateDocParserJobShrinkRequest) Validate() error {
	return dara.Validate(s)
}
