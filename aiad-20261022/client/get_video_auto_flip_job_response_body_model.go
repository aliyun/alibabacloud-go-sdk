// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVideoAutoFlipJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJob(v *GetVideoAutoFlipJobResponseBodyJob) *GetVideoAutoFlipJobResponseBody
	GetJob() *GetVideoAutoFlipJobResponseBodyJob
	SetRequestId(v string) *GetVideoAutoFlipJobResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetVideoAutoFlipJobResponseBody
	GetSuccess() *bool
}

type GetVideoAutoFlipJobResponseBody struct {
	// 任务详情。
	//
	// This parameter is required.
	Job *GetVideoAutoFlipJobResponseBodyJob `json:"Job,omitempty" xml:"Job,omitempty" type:"Struct"`
	// 本次请求 ID，由平台生成并由后端回填。
	//
	// This parameter is required.
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// 成功响应固定为 true
	//
	// This parameter is required.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetVideoAutoFlipJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetVideoAutoFlipJobResponseBody) GoString() string {
	return s.String()
}

func (s *GetVideoAutoFlipJobResponseBody) GetJob() *GetVideoAutoFlipJobResponseBodyJob {
	return s.Job
}

func (s *GetVideoAutoFlipJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetVideoAutoFlipJobResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetVideoAutoFlipJobResponseBody) SetJob(v *GetVideoAutoFlipJobResponseBodyJob) *GetVideoAutoFlipJobResponseBody {
	s.Job = v
	return s
}

func (s *GetVideoAutoFlipJobResponseBody) SetRequestId(v string) *GetVideoAutoFlipJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBody) SetSuccess(v bool) *GetVideoAutoFlipJobResponseBody {
	s.Success = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBody) Validate() error {
	if s.Job != nil {
		if err := s.Job.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetVideoAutoFlipJobResponseBodyJob struct {
	// 当前任务步骤。
	//
	// This parameter is required.
	CurrentStep *string `json:"CurrentStep,omitempty" xml:"CurrentStep,omitempty"`
	// 仅 FAILED 时有值，可向用户展示，语言由本次查询的 YikeLang 决定。
	DisplayErrorMessage *string `json:"DisplayErrorMessage,omitempty" xml:"DisplayErrorMessage,omitempty"`
	// 仅 FAILED 时有值，为任务错误码；不是请求级错误映射的根 ErrorCode。
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// 仅 FAILED 时有值，任务失败的英文公共描述。
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// 创建时间，ISO-8601 UTC 字符串。
	//
	// This parameter is required.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-11-10T09:45:35.068+00:00
	GmtCreateTime *string `json:"GmtCreateTime,omitempty" xml:"GmtCreateTime,omitempty"`
	// 最近修改时间，ISO-8601 UTC 字符串。
	//
	// This parameter is required.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-11-10T09:47:50.819+00:00
	GmtModifiedTime *string `json:"GmtModifiedTime,omitempty" xml:"GmtModifiedTime,omitempty"`
	// 任务业务 ID，由提交接口返回。
	//
	// This parameter is required.
	//
	// example:
	//
	// vaf_4e1aa349c07c417fa307a8d0792ea6ee
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// 提交任务时的源视频媒资 ID。
	//
	// This parameter is required.
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// 输出视频高度（像素），必填正整数；无默认值。不限于竖屏或 9:16 比例。
	//
	// This parameter is required.
	OutputHeight *int32 `json:"OutputHeight,omitempty" xml:"OutputHeight,omitempty"`
	// 输出视频宽度（像素），必填正整数；无默认值。比例和实际处理能力由下游决定。
	//
	// This parameter is required.
	OutputWidth *int32 `json:"OutputWidth,omitempty" xml:"OutputWidth,omitempty"`
	// 仅 Status=FINISHED 时有值，其余为 null。
	Result *GetVideoAutoFlipJobResponseBodyJobResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
	// 仅 FAILED 时有值，true 表示临时性错误；需要重做时换新的 ClientToken 提交，同 token 不复活任务。
	Retryable *bool `json:"Retryable,omitempty" xml:"Retryable,omitempty"`
	// 业务任务状态。FINISHED 为成功，FAILED 为失败；查询成功不代表任务已成功。
	//
	// This parameter is required.
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// 提交时保存的自定义 JSON 字符串，未传为 null。
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s GetVideoAutoFlipJobResponseBodyJob) String() string {
	return dara.Prettify(s)
}

func (s GetVideoAutoFlipJobResponseBodyJob) GoString() string {
	return s.String()
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetCurrentStep() *string {
	return s.CurrentStep
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetDisplayErrorMessage() *string {
	return s.DisplayErrorMessage
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetGmtCreateTime() *string {
	return s.GmtCreateTime
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetGmtModifiedTime() *string {
	return s.GmtModifiedTime
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetJobId() *string {
	return s.JobId
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetMediaId() *string {
	return s.MediaId
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetOutputHeight() *int32 {
	return s.OutputHeight
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetOutputWidth() *int32 {
	return s.OutputWidth
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetResult() *GetVideoAutoFlipJobResponseBodyJobResult {
	return s.Result
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetRetryable() *bool {
	return s.Retryable
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetStatus() *string {
	return s.Status
}

func (s *GetVideoAutoFlipJobResponseBodyJob) GetUserData() *string {
	return s.UserData
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetCurrentStep(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.CurrentStep = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetDisplayErrorMessage(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.DisplayErrorMessage = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetErrorCode(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.ErrorCode = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetErrorMessage(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.ErrorMessage = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetGmtCreateTime(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.GmtCreateTime = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetGmtModifiedTime(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.GmtModifiedTime = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetJobId(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.JobId = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetMediaId(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.MediaId = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetOutputHeight(v int32) *GetVideoAutoFlipJobResponseBodyJob {
	s.OutputHeight = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetOutputWidth(v int32) *GetVideoAutoFlipJobResponseBodyJob {
	s.OutputWidth = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetResult(v *GetVideoAutoFlipJobResponseBodyJobResult) *GetVideoAutoFlipJobResponseBodyJob {
	s.Result = v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetRetryable(v bool) *GetVideoAutoFlipJobResponseBodyJob {
	s.Retryable = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetStatus(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.Status = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) SetUserData(v string) *GetVideoAutoFlipJobResponseBodyJob {
	s.UserData = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJob) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetVideoAutoFlipJobResponseBodyJobResult struct {
	// 产物视频的新媒资 ID；作为产物持久标识保存。
	//
	// This parameter is required.
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// 产物播放/下载签名 URL，每次查询从媒资服务获取。不要持久化；媒资不可用或地址查询失败时为 null，可稍后重查或通过 MediaId 查询。
	MediaUrl *string `json:"MediaUrl,omitempty" xml:"MediaUrl,omitempty"`
}

func (s GetVideoAutoFlipJobResponseBodyJobResult) String() string {
	return dara.Prettify(s)
}

func (s GetVideoAutoFlipJobResponseBodyJobResult) GoString() string {
	return s.String()
}

func (s *GetVideoAutoFlipJobResponseBodyJobResult) GetMediaId() *string {
	return s.MediaId
}

func (s *GetVideoAutoFlipJobResponseBodyJobResult) GetMediaUrl() *string {
	return s.MediaUrl
}

func (s *GetVideoAutoFlipJobResponseBodyJobResult) SetMediaId(v string) *GetVideoAutoFlipJobResponseBodyJobResult {
	s.MediaId = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJobResult) SetMediaUrl(v string) *GetVideoAutoFlipJobResponseBodyJobResult {
	s.MediaUrl = &v
	return s
}

func (s *GetVideoAutoFlipJobResponseBodyJobResult) Validate() error {
	return dara.Validate(s)
}
