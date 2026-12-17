// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchGetMediaInfosResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetIgnoredList(v []*string) *BatchGetMediaInfosResponseBody
	GetIgnoredList() []*string
	SetMediaInfos(v []*BatchGetMediaInfosResponseBodyMediaInfos) *BatchGetMediaInfosResponseBody
	GetMediaInfos() []*BatchGetMediaInfosResponseBodyMediaInfos
	SetRequestId(v string) *BatchGetMediaInfosResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *BatchGetMediaInfosResponseBody
	GetSuccess() *bool
}

type BatchGetMediaInfosResponseBody struct {
	// The IDs of the media assets whose details are not returned in this request. The request can still be successful even if some IDs appear in this list.
	IgnoredList []*string `json:"IgnoredList,omitempty" xml:"IgnoredList,omitempty" type:"Repeated"`
	// The media assets whose details can be returned, arranged in the relative order of the request. If the same visible media asset is requested multiple times, the corresponding duplicates appear in the result.
	MediaInfos []*BatchGetMediaInfosResponseBodyMediaInfos `json:"MediaInfos,omitempty" xml:"MediaInfos,omitempty" type:"Repeated"`
	// The ID of the request.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7C05EDF2-AC7B-5CD7-85D6-B8D8AD10A1D4
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the query is successful. If the value is true, some media assets may still be listed in IgnoredList.
	//
	// This parameter is required.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s BatchGetMediaInfosResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BatchGetMediaInfosResponseBody) GoString() string {
	return s.String()
}

func (s *BatchGetMediaInfosResponseBody) GetIgnoredList() []*string {
	return s.IgnoredList
}

func (s *BatchGetMediaInfosResponseBody) GetMediaInfos() []*BatchGetMediaInfosResponseBodyMediaInfos {
	return s.MediaInfos
}

func (s *BatchGetMediaInfosResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BatchGetMediaInfosResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *BatchGetMediaInfosResponseBody) SetIgnoredList(v []*string) *BatchGetMediaInfosResponseBody {
	s.IgnoredList = v
	return s
}

func (s *BatchGetMediaInfosResponseBody) SetMediaInfos(v []*BatchGetMediaInfosResponseBodyMediaInfos) *BatchGetMediaInfosResponseBody {
	s.MediaInfos = v
	return s
}

func (s *BatchGetMediaInfosResponseBody) SetRequestId(v string) *BatchGetMediaInfosResponseBody {
	s.RequestId = &v
	return s
}

func (s *BatchGetMediaInfosResponseBody) SetSuccess(v bool) *BatchGetMediaInfosResponseBody {
	s.Success = &v
	return s
}

func (s *BatchGetMediaInfosResponseBody) Validate() error {
	if s.MediaInfos != nil {
		for _, item := range s.MediaInfos {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BatchGetMediaInfosResponseBodyMediaInfos struct {
	// The temporary access URL of the media asset cover. This is provided when the media asset status is Normal and a cover exists.
	//
	// example:
	//
	// https://cdn.example.com/previews/d493ec9b612371f1b3e6bb9d54926602.jpg
	CoverUrl *string `json:"CoverUrl,omitempty" xml:"CoverUrl,omitempty"`
	// The creation time. It is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1894003200000
	CreationTime *int64 `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	// The duration of the media asset in milliseconds. This can be empty if no duration is available.
	//
	// example:
	//
	// 5000
	DurationMs *int64 `json:"DurationMs,omitempty" xml:"DurationMs,omitempty"`
	// The additional attributes of the media asset. You can read the asset type through MediaAssetType, such as Image or Video. If this attribute is missing, treat it as a null value.
	//
	// example:
	//
	// {}
	DynamicMetadata map[string]*string `json:"DynamicMetadata,omitempty" xml:"DynamicMetadata,omitempty"`
	// The recommended file name for downloading, which usually consists of the display title and the file extension.
	//
	// example:
	//
	// Travel Mug New Product Display.mp4
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The file size in bytes.
	//
	// example:
	//
	// 2949120
	FileSize *int64 `json:"FileSize,omitempty" xml:"FileSize,omitempty"`
	// The temporary access URL of the media asset file. This is provided only when the media asset status is Normal and an available URL exists. You can query it again after the URL expires.
	//
	// example:
	//
	// https://cdn.example.com/assets/d493ec9b612371f1b3e6bb9d54926602.mp4
	FileUrl *string `json:"FileUrl,omitempty" xml:"FileUrl,omitempty"`
	// The height in pixels. This may be empty if detection is not completed.
	//
	// example:
	//
	// 720
	Height *int64 `json:"Height,omitempty" xml:"Height,omitempty"`
	// The business ID of the media asset.
	//
	// example:
	//
	// d493ec9b612371f1b3e6bb9d54926602
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The media type, such as `image` or `video`.
	//
	// example:
	//
	// video
	MediaType *string `json:"MediaType,omitempty" xml:"MediaType,omitempty"`
	// The source of the media asset. For example, LocalUpload indicates local upload, RemoteImport indicates import by URL, and Generation indicates output from a generation task.
	//
	// example:
	//
	// Generation
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The current status of the media asset. For example, Normal indicates normal, Uploading indicates uploading, Processing indicates processing, and Blocked indicates restricted. For returned media assets that are not in the Normal status, the file URL, cover URL, and watermark information are unavailable.
	//
	// example:
	//
	// Normal
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The display title. The extension is not included when the media asset is renamed.
	//
	// example:
	//
	// Travel Mug New Product Display
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// Returned when the original media asset is available and watermark processing information exists. If the status is PROCESSING, you can query it later. If the status is SUCCESS, you can read the watermarked version. If the status is FAILED, you can view the error message.
	Watermark *BatchGetMediaInfosResponseBodyMediaInfosWatermark `json:"Watermark,omitempty" xml:"Watermark,omitempty" type:"Struct"`
	// The width in pixels. This may be empty if detection is not completed.
	//
	// example:
	//
	// 1280
	Width *int64 `json:"Width,omitempty" xml:"Width,omitempty"`
}

func (s BatchGetMediaInfosResponseBodyMediaInfos) String() string {
	return dara.Prettify(s)
}

func (s BatchGetMediaInfosResponseBodyMediaInfos) GoString() string {
	return s.String()
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) GetCoverUrl() *string {
	return s.CoverUrl
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) GetCreationTime() *int64 {
	return s.CreationTime
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) GetDurationMs() *int64 {
	return s.DurationMs
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) GetDynamicMetadata() map[string]*string {
	return s.DynamicMetadata
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) GetFileName() *string {
	return s.FileName
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) GetFileSize() *int64 {
	return s.FileSize
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) GetFileUrl() *string {
	return s.FileUrl
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) GetHeight() *int64 {
	return s.Height
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) GetMediaId() *string {
	return s.MediaId
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) GetMediaType() *string {
	return s.MediaType
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) GetSourceType() *string {
	return s.SourceType
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) GetStatus() *string {
	return s.Status
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) GetTitle() *string {
	return s.Title
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) GetWatermark() *BatchGetMediaInfosResponseBodyMediaInfosWatermark {
	return s.Watermark
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) GetWidth() *int64 {
	return s.Width
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) SetCoverUrl(v string) *BatchGetMediaInfosResponseBodyMediaInfos {
	s.CoverUrl = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) SetCreationTime(v int64) *BatchGetMediaInfosResponseBodyMediaInfos {
	s.CreationTime = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) SetDurationMs(v int64) *BatchGetMediaInfosResponseBodyMediaInfos {
	s.DurationMs = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) SetDynamicMetadata(v map[string]*string) *BatchGetMediaInfosResponseBodyMediaInfos {
	s.DynamicMetadata = v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) SetFileName(v string) *BatchGetMediaInfosResponseBodyMediaInfos {
	s.FileName = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) SetFileSize(v int64) *BatchGetMediaInfosResponseBodyMediaInfos {
	s.FileSize = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) SetFileUrl(v string) *BatchGetMediaInfosResponseBodyMediaInfos {
	s.FileUrl = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) SetHeight(v int64) *BatchGetMediaInfosResponseBodyMediaInfos {
	s.Height = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) SetMediaId(v string) *BatchGetMediaInfosResponseBodyMediaInfos {
	s.MediaId = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) SetMediaType(v string) *BatchGetMediaInfosResponseBodyMediaInfos {
	s.MediaType = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) SetSourceType(v string) *BatchGetMediaInfosResponseBodyMediaInfos {
	s.SourceType = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) SetStatus(v string) *BatchGetMediaInfosResponseBodyMediaInfos {
	s.Status = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) SetTitle(v string) *BatchGetMediaInfosResponseBodyMediaInfos {
	s.Title = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) SetWatermark(v *BatchGetMediaInfosResponseBodyMediaInfosWatermark) *BatchGetMediaInfosResponseBodyMediaInfos {
	s.Watermark = v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) SetWidth(v int64) *BatchGetMediaInfosResponseBodyMediaInfos {
	s.Width = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfos) Validate() error {
	if s.Watermark != nil {
		if err := s.Watermark.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BatchGetMediaInfosResponseBodyMediaInfosWatermark struct {
	// The cover URL of the watermarked media asset. This may be omitted.
	//
	// example:
	//
	// https://cdn.example.com/previews/fe3b2ee26aa271f1b3b1861cdce06002.jpg
	CoverUrl *string `json:"CoverUrl,omitempty" xml:"CoverUrl,omitempty"`
	// The display error message for watermark failure.
	//
	// example:
	//
	// Resource not found
	DisplayErrorMessage *string `json:"DisplayErrorMessage,omitempty" xml:"DisplayErrorMessage,omitempty"`
	// The duration of the watermarked version in milliseconds. This is returned when the watermark is available and the duration is obtained.
	//
	// example:
	//
	// 5000
	DurationMs *int64 `json:"DurationMs,omitempty" xml:"DurationMs,omitempty"`
	// The common error code for watermark failure. This is returned only when the watermark processing fails.
	//
	// example:
	//
	// ResourceNotFound
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The common English error message for watermark failure.
	//
	// example:
	//
	// The requested resource was not found
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The recommended download file name for the watermarked version. This is returned when the watermarked version is available.
	//
	// example:
	//
	// Travel Mug New Product Display.mp4
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The file size in bytes. This is returned when the watermarked media asset is available and the corresponding information exists.
	//
	// example:
	//
	// 2814080
	FileSize *int64 `json:"FileSize,omitempty" xml:"FileSize,omitempty"`
	// The temporary access URL of the watermarked file. This is returned only when it is available. Query it again after it expires.
	//
	// example:
	//
	// https://cdn.example.com/assets/fe3b2ee26aa271f1b3b1861cdce06002.mp4
	FileUrl *string `json:"FileUrl,omitempty" xml:"FileUrl,omitempty"`
	// The height in pixels. This is returned when the watermarked media asset is available and the corresponding information exists.
	//
	// example:
	//
	// 720
	Height *int64 `json:"Height,omitempty" xml:"Height,omitempty"`
	// The ID of the watermarked media asset. This is returned only when the watermark task is successful and both the original and watermarked media assets are available.
	//
	// example:
	//
	// fe3b2ee26aa271f1b3b1861cdce06002
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The media type of the watermarked version.
	//
	// example:
	//
	// video
	MediaType *string `json:"MediaType,omitempty" xml:"MediaType,omitempty"`
	// The watermark status. `PROCESSING` indicates that the watermark is being processed, `SUCCESS` indicates that the watermark is available, and `FAILED` indicates that the watermark processing failed.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The display title of the watermarked media asset.
	//
	// example:
	//
	// Travel Mug New Product Display
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The width in pixels. This is returned when the watermarked media asset is available and the corresponding information exists.
	//
	// example:
	//
	// 1280
	Width *int64 `json:"Width,omitempty" xml:"Width,omitempty"`
}

func (s BatchGetMediaInfosResponseBodyMediaInfosWatermark) String() string {
	return dara.Prettify(s)
}

func (s BatchGetMediaInfosResponseBodyMediaInfosWatermark) GoString() string {
	return s.String()
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) GetCoverUrl() *string {
	return s.CoverUrl
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) GetDisplayErrorMessage() *string {
	return s.DisplayErrorMessage
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) GetDurationMs() *int64 {
	return s.DurationMs
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) GetFileName() *string {
	return s.FileName
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) GetFileSize() *int64 {
	return s.FileSize
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) GetFileUrl() *string {
	return s.FileUrl
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) GetHeight() *int64 {
	return s.Height
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) GetMediaId() *string {
	return s.MediaId
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) GetMediaType() *string {
	return s.MediaType
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) GetStatus() *string {
	return s.Status
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) GetTitle() *string {
	return s.Title
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) GetWidth() *int64 {
	return s.Width
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) SetCoverUrl(v string) *BatchGetMediaInfosResponseBodyMediaInfosWatermark {
	s.CoverUrl = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) SetDisplayErrorMessage(v string) *BatchGetMediaInfosResponseBodyMediaInfosWatermark {
	s.DisplayErrorMessage = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) SetDurationMs(v int64) *BatchGetMediaInfosResponseBodyMediaInfosWatermark {
	s.DurationMs = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) SetErrorCode(v string) *BatchGetMediaInfosResponseBodyMediaInfosWatermark {
	s.ErrorCode = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) SetErrorMessage(v string) *BatchGetMediaInfosResponseBodyMediaInfosWatermark {
	s.ErrorMessage = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) SetFileName(v string) *BatchGetMediaInfosResponseBodyMediaInfosWatermark {
	s.FileName = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) SetFileSize(v int64) *BatchGetMediaInfosResponseBodyMediaInfosWatermark {
	s.FileSize = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) SetFileUrl(v string) *BatchGetMediaInfosResponseBodyMediaInfosWatermark {
	s.FileUrl = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) SetHeight(v int64) *BatchGetMediaInfosResponseBodyMediaInfosWatermark {
	s.Height = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) SetMediaId(v string) *BatchGetMediaInfosResponseBodyMediaInfosWatermark {
	s.MediaId = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) SetMediaType(v string) *BatchGetMediaInfosResponseBodyMediaInfosWatermark {
	s.MediaType = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) SetStatus(v string) *BatchGetMediaInfosResponseBodyMediaInfosWatermark {
	s.Status = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) SetTitle(v string) *BatchGetMediaInfosResponseBodyMediaInfosWatermark {
	s.Title = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) SetWidth(v int64) *BatchGetMediaInfosResponseBodyMediaInfosWatermark {
	s.Width = &v
	return s
}

func (s *BatchGetMediaInfosResponseBodyMediaInfosWatermark) Validate() error {
	return dara.Validate(s)
}
