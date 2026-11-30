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
	// 媒资详情。
	MediaInfo *GetMediaInfoResponseBodyMediaInfo `json:"MediaInfo,omitempty" xml:"MediaInfo,omitempty" type:"Struct"`
	// 本次请求标识。
	//
	// This parameter is required.
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// POP 成功响应固定为 true；由 PopResponseAdvice 在 DTO 外补充。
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
	// 封面临时访问地址。
	CoverUrl *string `json:"CoverUrl,omitempty" xml:"CoverUrl,omitempty"`
	// 创建时间，Unix 毫秒时间戳。 单位毫秒（宽高不在此列）。
	CreationTime *int64 `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	// 媒体或灵感时长，毫秒。 单位毫秒（宽高不在此列）。
	DurationMs *int64 `json:"DurationMs,omitempty" xml:"DurationMs,omitempty"`
	// 可见动态元数据；默认仅允许的产品字段，不是任意内部元数据。
	DynamicMetadata map[string]*string `json:"DynamicMetadata,omitempty" xml:"DynamicMetadata,omitempty"`
	// 文件名；媒资查询结果中为可下载名称。
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// 文件大小，字节。
	FileSize *int64 `json:"FileSize,omitempty" xml:"FileSize,omitempty"`
	// 文件临时访问地址；不要视为永久 URL，失效后重新查询。
	FileUrl *string `json:"FileUrl,omitempty" xml:"FileUrl,omitempty"`
	// 像素高度；尚未探测完成时可能为空。
	Height *int64 `json:"Height,omitempty" xml:"Height,omitempty"`
	// 媒资业务 ID。
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// 媒体类型；模型配置使用 image/video，媒资返回值以实际上游为准。
	MediaType *string `json:"MediaType,omitempty" xml:"MediaType,omitempty"`
	// 来源类型；取值按对应模块定义。
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// 状态；不同模块的枚举见状态说明。
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// 展示标题；媒资改名时不带扩展名。
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// 独立水印处理信息。POP 保留外层原始媒资并附带本对象；水印功能关闭或没有映射记录时省略。本对象的成功或失败不改变原任务计费结算。
	Watermark *GetMediaInfoResponseBodyMediaInfoWatermark `json:"Watermark,omitempty" xml:"Watermark,omitempty" type:"Struct"`
	// 像素宽度；尚未探测完成时可能为空。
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
	// 水印媒资封面地址，可能省略。
	CoverUrl *string `json:"CoverUrl,omitempty" xml:"CoverUrl,omitempty"`
	// 水印失败的展示错误信息。
	DisplayErrorMessage *string `json:"DisplayErrorMessage,omitempty" xml:"DisplayErrorMessage,omitempty"`
	// 时长，毫秒。水印媒资可用且对应信息存在时返回。
	DurationMs *int64 `json:"DurationMs,omitempty" xml:"DurationMs,omitempty"`
	// 水印失败的公共错误码，仅失败时返回。
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// 水印失败的公共英文错误信息。
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// 水印媒资文件名。
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// 文件大小，字节。水印媒资可用且对应信息存在时返回。
	FileSize *int64 `json:"FileSize,omitempty" xml:"FileSize,omitempty"`
	// 水印文件临时访问地址，仅可用时返回，失效后重新查询。
	FileUrl *string `json:"FileUrl,omitempty" xml:"FileUrl,omitempty"`
	// 像素高度。水印媒资可用且对应信息存在时返回。
	Height *int64 `json:"Height,omitempty" xml:"Height,omitempty"`
	// 水印媒资 ID；仅水印任务成功且原始/水印媒资均可用时返回。
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// 水印媒资类型，使用媒资服务的返回值。
	MediaType *string `json:"MediaType,omitempty" xml:"MediaType,omitempty"`
	// 水印交付状态：PROCESSING 处理中、SUCCESS 可用、FAILED 失败；与外层原始媒资状态独立。
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// 水印媒资展示标题。
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// 像素宽度。水印媒资可用且对应信息存在时返回。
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
