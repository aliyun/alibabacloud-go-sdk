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
	// 未能返回详情的媒资 ID 列表。
	IgnoredList []*string `json:"IgnoredList,omitempty" xml:"IgnoredList,omitempty" type:"Repeated"`
	// 媒资详情列表。
	MediaInfos []*BatchGetMediaInfosResponseBodyMediaInfos `json:"MediaInfos,omitempty" xml:"MediaInfos,omitempty" type:"Repeated"`
	// 本次请求标识。
	//
	// This parameter is required.
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// 成功响应固定为 true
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
	Watermark *BatchGetMediaInfosResponseBodyMediaInfosWatermark `json:"Watermark,omitempty" xml:"Watermark,omitempty" type:"Struct"`
	// 像素宽度；尚未探测完成时可能为空。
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
