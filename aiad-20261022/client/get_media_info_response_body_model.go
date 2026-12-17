// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMediaInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMediaInfo(v *GetMediaInfoResponseBodyMediaInfo) *GetMediaInfoResponseBody
	GetMediaInfo() *GetMediaInfoResponseBodyMediaInfo
	SetRequestId(v string) *GetMediaInfoResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetMediaInfoResponseBody
	GetSuccess() *bool
}

type GetMediaInfoResponseBody struct {
	// The details of the media asset.
	MediaInfo *GetMediaInfoResponseBodyMediaInfo `json:"MediaInfo,omitempty" xml:"MediaInfo,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// This parameter is required.
	//
	// example:
	//
	// A799AB26-A957-53AB-8ECE-3EE8365A9759
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. The value is `true` if the request is successful.
	//
	// This parameter is required.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetMediaInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMediaInfoResponseBody) GoString() string {
	return s.String()
}

func (s *GetMediaInfoResponseBody) GetMediaInfo() *GetMediaInfoResponseBodyMediaInfo {
	return s.MediaInfo
}

func (s *GetMediaInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMediaInfoResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetMediaInfoResponseBody) SetMediaInfo(v *GetMediaInfoResponseBodyMediaInfo) *GetMediaInfoResponseBody {
	s.MediaInfo = v
	return s
}

func (s *GetMediaInfoResponseBody) SetRequestId(v string) *GetMediaInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMediaInfoResponseBody) SetSuccess(v bool) *GetMediaInfoResponseBody {
	s.Success = &v
	return s
}

func (s *GetMediaInfoResponseBody) Validate() error {
	if s.MediaInfo != nil {
		if err := s.MediaInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMediaInfoResponseBodyMediaInfo struct {
	// The temporary access URL of the cover image.
	//
	// example:
	//
	// https://cdn.example.com/previews/d493ec9b612371f1b3e6bb9d5492a201/cover.jpg
	CoverUrl *string `json:"CoverUrl,omitempty" xml:"CoverUrl,omitempty"`
	// The creation time. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1894003200000
	CreationTime *int64 `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	// The duration of the media or inspiration, in milliseconds.
	//
	// example:
	//
	// 5000
	DurationMs *int64 `json:"DurationMs,omitempty" xml:"DurationMs,omitempty"`
	// The additional attributes of the media asset.
	//
	// example:
	//
	// {}
	DynamicMetadata map[string]*string `json:"DynamicMetadata,omitempty" xml:"DynamicMetadata,omitempty"`
	// The file name. In the media asset query result, this is the downloadable name.
	//
	// example:
	//
	// travel-cup.png
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The size of the file, in bytes.
	//
	// example:
	//
	// 245760
	FileSize *int64 `json:"FileSize,omitempty" xml:"FileSize,omitempty"`
	// The temporary access URL of the file. Do not treat this as a permanent URL. Query it again after it expires.
	//
	// example:
	//
	// https://cdn.example.com/assets/2030/01/07/08/image/d493ec9b612371f1b3e6bb9d5492a201.png
	FileUrl *string `json:"FileUrl,omitempty" xml:"FileUrl,omitempty"`
	// The height in pixels. This value may be empty if media probing is not completed.
	//
	// example:
	//
	// 1024
	Height *int64 `json:"Height,omitempty" xml:"Height,omitempty"`
	// The business ID of the media asset.
	//
	// example:
	//
	// d493ec9b612371f1b3e6bb9d5492a201
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The media type, such as `image` or `video`.
	//
	// example:
	//
	// image
	MediaType *string `json:"MediaType,omitempty" xml:"MediaType,omitempty"`
	// The source type. Valid values are defined by the corresponding module.
	//
	// example:
	//
	// LocalUpload
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The current status.
	//
	// example:
	//
	// Normal
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The display title. The file name extension is not included when the media asset is renamed.
	//
	// example:
	//
	// New travel mug product display
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The watermark processing status and available watermark version information. This is provided when watermark information is available. The outer `MediaId` identifies the original media asset.
	Watermark *GetMediaInfoResponseBodyMediaInfoWatermark `json:"Watermark,omitempty" xml:"Watermark,omitempty" type:"Struct"`
	// The width in pixels. This value may be empty if media probing is not completed.
	//
	// example:
	//
	// 1024
	Width *int64 `json:"Width,omitempty" xml:"Width,omitempty"`
}

func (s GetMediaInfoResponseBodyMediaInfo) String() string {
	return dara.Prettify(s)
}

func (s GetMediaInfoResponseBodyMediaInfo) GoString() string {
	return s.String()
}

func (s *GetMediaInfoResponseBodyMediaInfo) GetCoverUrl() *string {
	return s.CoverUrl
}

func (s *GetMediaInfoResponseBodyMediaInfo) GetCreationTime() *int64 {
	return s.CreationTime
}

func (s *GetMediaInfoResponseBodyMediaInfo) GetDurationMs() *int64 {
	return s.DurationMs
}

func (s *GetMediaInfoResponseBodyMediaInfo) GetDynamicMetadata() map[string]*string {
	return s.DynamicMetadata
}

func (s *GetMediaInfoResponseBodyMediaInfo) GetFileName() *string {
	return s.FileName
}

func (s *GetMediaInfoResponseBodyMediaInfo) GetFileSize() *int64 {
	return s.FileSize
}

func (s *GetMediaInfoResponseBodyMediaInfo) GetFileUrl() *string {
	return s.FileUrl
}

func (s *GetMediaInfoResponseBodyMediaInfo) GetHeight() *int64 {
	return s.Height
}

func (s *GetMediaInfoResponseBodyMediaInfo) GetMediaId() *string {
	return s.MediaId
}

func (s *GetMediaInfoResponseBodyMediaInfo) GetMediaType() *string {
	return s.MediaType
}

func (s *GetMediaInfoResponseBodyMediaInfo) GetSourceType() *string {
	return s.SourceType
}

func (s *GetMediaInfoResponseBodyMediaInfo) GetStatus() *string {
	return s.Status
}

func (s *GetMediaInfoResponseBodyMediaInfo) GetTitle() *string {
	return s.Title
}

func (s *GetMediaInfoResponseBodyMediaInfo) GetWatermark() *GetMediaInfoResponseBodyMediaInfoWatermark {
	return s.Watermark
}

func (s *GetMediaInfoResponseBodyMediaInfo) GetWidth() *int64 {
	return s.Width
}

func (s *GetMediaInfoResponseBodyMediaInfo) SetCoverUrl(v string) *GetMediaInfoResponseBodyMediaInfo {
	s.CoverUrl = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfo) SetCreationTime(v int64) *GetMediaInfoResponseBodyMediaInfo {
	s.CreationTime = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfo) SetDurationMs(v int64) *GetMediaInfoResponseBodyMediaInfo {
	s.DurationMs = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfo) SetDynamicMetadata(v map[string]*string) *GetMediaInfoResponseBodyMediaInfo {
	s.DynamicMetadata = v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfo) SetFileName(v string) *GetMediaInfoResponseBodyMediaInfo {
	s.FileName = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfo) SetFileSize(v int64) *GetMediaInfoResponseBodyMediaInfo {
	s.FileSize = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfo) SetFileUrl(v string) *GetMediaInfoResponseBodyMediaInfo {
	s.FileUrl = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfo) SetHeight(v int64) *GetMediaInfoResponseBodyMediaInfo {
	s.Height = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfo) SetMediaId(v string) *GetMediaInfoResponseBodyMediaInfo {
	s.MediaId = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfo) SetMediaType(v string) *GetMediaInfoResponseBodyMediaInfo {
	s.MediaType = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfo) SetSourceType(v string) *GetMediaInfoResponseBodyMediaInfo {
	s.SourceType = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfo) SetStatus(v string) *GetMediaInfoResponseBodyMediaInfo {
	s.Status = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfo) SetTitle(v string) *GetMediaInfoResponseBodyMediaInfo {
	s.Title = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfo) SetWatermark(v *GetMediaInfoResponseBodyMediaInfoWatermark) *GetMediaInfoResponseBodyMediaInfo {
	s.Watermark = v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfo) SetWidth(v int64) *GetMediaInfoResponseBodyMediaInfo {
	s.Width = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfo) Validate() error {
	if s.Watermark != nil {
		if err := s.Watermark.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMediaInfoResponseBodyMediaInfoWatermark struct {
	// The cover URL of the watermarked media asset. This may be omitted.
	//
	// example:
	//
	// https://cdn.example.com/previews/fe3b2ee26aa271f1b3b1861cdce01201/cover.jpg
	CoverUrl *string `json:"CoverUrl,omitempty" xml:"CoverUrl,omitempty"`
	// The display error message for watermark failure.
	//
	// example:
	//
	// Resource not found
	DisplayErrorMessage *string `json:"DisplayErrorMessage,omitempty" xml:"DisplayErrorMessage,omitempty"`
	// The duration, in milliseconds. This is returned when the watermarked media asset is available and the corresponding information exists.
	//
	// example:
	//
	// 5000
	DurationMs *int64 `json:"DurationMs,omitempty" xml:"DurationMs,omitempty"`
	// The common error code for watermark failure. This is returned only when the processing fails.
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
	// The file name of the watermarked media asset.
	//
	// example:
	//
	// travel-cup.png
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The size of the file, in bytes. This is returned when the watermarked media asset is available and the corresponding information exists.
	//
	// example:
	//
	// 245760
	FileSize *int64 `json:"FileSize,omitempty" xml:"FileSize,omitempty"`
	// The temporary access URL of the watermarked file. This is returned only when the file is available. Query it again after it expires.
	//
	// example:
	//
	// https://cdn.example.com/assets/2030/01/07/08/image/fe3b2ee26aa271f1b3b1861cdce01201.png
	FileUrl *string `json:"FileUrl,omitempty" xml:"FileUrl,omitempty"`
	// The height in pixels. This is returned when the watermarked media asset is available and the corresponding information exists.
	//
	// example:
	//
	// 1024
	Height *int64 `json:"Height,omitempty" xml:"Height,omitempty"`
	// The ID of the watermarked media asset. This is returned only when the watermark task is successful and both the original and watermarked media assets are available.
	//
	// example:
	//
	// fe3b2ee26aa271f1b3b1861cdce01201
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The media type of the watermarked version.
	//
	// example:
	//
	// image
	MediaType *string `json:"MediaType,omitempty" xml:"MediaType,omitempty"`
	// The watermark processing status. PROCESSING indicates that the watermark is being processed. SUCCESS indicates that the watermark is ready. FAILED indicates that the processing failed.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The display title of the watermarked media asset.
	//
	// example:
	//
	// New travel mug product display
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The width in pixels. This is returned when the watermarked media asset is available and the corresponding information exists.
	//
	// example:
	//
	// 1024
	Width *int64 `json:"Width,omitempty" xml:"Width,omitempty"`
}

func (s GetMediaInfoResponseBodyMediaInfoWatermark) String() string {
	return dara.Prettify(s)
}

func (s GetMediaInfoResponseBodyMediaInfoWatermark) GoString() string {
	return s.String()
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) GetCoverUrl() *string {
	return s.CoverUrl
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) GetDisplayErrorMessage() *string {
	return s.DisplayErrorMessage
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) GetDurationMs() *int64 {
	return s.DurationMs
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) GetFileName() *string {
	return s.FileName
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) GetFileSize() *int64 {
	return s.FileSize
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) GetFileUrl() *string {
	return s.FileUrl
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) GetHeight() *int64 {
	return s.Height
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) GetMediaId() *string {
	return s.MediaId
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) GetMediaType() *string {
	return s.MediaType
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) GetStatus() *string {
	return s.Status
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) GetTitle() *string {
	return s.Title
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) GetWidth() *int64 {
	return s.Width
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) SetCoverUrl(v string) *GetMediaInfoResponseBodyMediaInfoWatermark {
	s.CoverUrl = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) SetDisplayErrorMessage(v string) *GetMediaInfoResponseBodyMediaInfoWatermark {
	s.DisplayErrorMessage = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) SetDurationMs(v int64) *GetMediaInfoResponseBodyMediaInfoWatermark {
	s.DurationMs = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) SetErrorCode(v string) *GetMediaInfoResponseBodyMediaInfoWatermark {
	s.ErrorCode = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) SetErrorMessage(v string) *GetMediaInfoResponseBodyMediaInfoWatermark {
	s.ErrorMessage = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) SetFileName(v string) *GetMediaInfoResponseBodyMediaInfoWatermark {
	s.FileName = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) SetFileSize(v int64) *GetMediaInfoResponseBodyMediaInfoWatermark {
	s.FileSize = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) SetFileUrl(v string) *GetMediaInfoResponseBodyMediaInfoWatermark {
	s.FileUrl = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) SetHeight(v int64) *GetMediaInfoResponseBodyMediaInfoWatermark {
	s.Height = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) SetMediaId(v string) *GetMediaInfoResponseBodyMediaInfoWatermark {
	s.MediaId = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) SetMediaType(v string) *GetMediaInfoResponseBodyMediaInfoWatermark {
	s.MediaType = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) SetStatus(v string) *GetMediaInfoResponseBodyMediaInfoWatermark {
	s.Status = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) SetTitle(v string) *GetMediaInfoResponseBodyMediaInfoWatermark {
	s.Title = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) SetWidth(v int64) *GetMediaInfoResponseBodyMediaInfoWatermark {
	s.Width = &v
	return s
}

func (s *GetMediaInfoResponseBodyMediaInfoWatermark) Validate() error {
	return dara.Validate(s)
}
