// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVideoAutoFlipJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobs(v []*ListVideoAutoFlipJobResponseBodyJobs) *ListVideoAutoFlipJobResponseBody
	GetJobs() []*ListVideoAutoFlipJobResponseBodyJobs
	SetPageNumber(v int32) *ListVideoAutoFlipJobResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListVideoAutoFlipJobResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListVideoAutoFlipJobResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListVideoAutoFlipJobResponseBody
	GetSuccess() *bool
	SetTotal(v int64) *ListVideoAutoFlipJobResponseBody
	GetTotal() *int64
}

type ListVideoAutoFlipJobResponseBody struct {
	// 当前页任务，按创建时间倒序；无数据返回空数组。
	//
	// This parameter is required.
	Jobs []*ListVideoAutoFlipJobResponseBodyJobs `json:"Jobs,omitempty" xml:"Jobs,omitempty" type:"Repeated"`
	// 本次查询页码。
	//
	// This parameter is required.
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// 本次查询每页数量。
	//
	// This parameter is required.
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// 本次请求 ID，由平台生成并由后端回填。
	//
	// This parameter is required.
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// 成功响应固定为 true
	//
	// This parameter is required.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// 匹配条件的任务总数。
	//
	// This parameter is required.
	Total *int64 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s ListVideoAutoFlipJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListVideoAutoFlipJobResponseBody) GoString() string {
	return s.String()
}

func (s *ListVideoAutoFlipJobResponseBody) GetJobs() []*ListVideoAutoFlipJobResponseBodyJobs {
	return s.Jobs
}

func (s *ListVideoAutoFlipJobResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListVideoAutoFlipJobResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListVideoAutoFlipJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListVideoAutoFlipJobResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListVideoAutoFlipJobResponseBody) GetTotal() *int64 {
	return s.Total
}

func (s *ListVideoAutoFlipJobResponseBody) SetJobs(v []*ListVideoAutoFlipJobResponseBodyJobs) *ListVideoAutoFlipJobResponseBody {
	s.Jobs = v
	return s
}

func (s *ListVideoAutoFlipJobResponseBody) SetPageNumber(v int32) *ListVideoAutoFlipJobResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBody) SetPageSize(v int32) *ListVideoAutoFlipJobResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBody) SetRequestId(v string) *ListVideoAutoFlipJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBody) SetSuccess(v bool) *ListVideoAutoFlipJobResponseBody {
	s.Success = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBody) SetTotal(v int64) *ListVideoAutoFlipJobResponseBody {
	s.Total = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBody) Validate() error {
	if s.Jobs != nil {
		for _, item := range s.Jobs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListVideoAutoFlipJobResponseBodyJobs struct {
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
	Result *ListVideoAutoFlipJobResponseBodyJobsResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
	// 仅 FAILED 时有值，true 表示临时性错误；需要重做时换新的 ClientToken 提交，同 token 不复活任务。
	Retryable *bool `json:"Retryable,omitempty" xml:"Retryable,omitempty"`
	// 业务任务状态。FINISHED 为成功，FAILED 为失败；查询成功不代表任务已成功。
	//
	// This parameter is required.
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// 提交时保存的自定义 JSON 字符串，未传为 null。
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s ListVideoAutoFlipJobResponseBodyJobs) String() string {
	return dara.Prettify(s)
}

func (s ListVideoAutoFlipJobResponseBodyJobs) GoString() string {
	return s.String()
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetCurrentStep() *string {
	return s.CurrentStep
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetDisplayErrorMessage() *string {
	return s.DisplayErrorMessage
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetGmtCreateTime() *string {
	return s.GmtCreateTime
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetGmtModifiedTime() *string {
	return s.GmtModifiedTime
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetJobId() *string {
	return s.JobId
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetMediaId() *string {
	return s.MediaId
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetOutputHeight() *int32 {
	return s.OutputHeight
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetOutputWidth() *int32 {
	return s.OutputWidth
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetResult() *ListVideoAutoFlipJobResponseBodyJobsResult {
	return s.Result
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetRetryable() *bool {
	return s.Retryable
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetStatus() *string {
	return s.Status
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) GetUserData() *string {
	return s.UserData
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetCurrentStep(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.CurrentStep = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetDisplayErrorMessage(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.DisplayErrorMessage = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetErrorCode(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.ErrorCode = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetErrorMessage(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.ErrorMessage = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetGmtCreateTime(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.GmtCreateTime = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetGmtModifiedTime(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.GmtModifiedTime = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetJobId(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.JobId = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetMediaId(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.MediaId = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetOutputHeight(v int32) *ListVideoAutoFlipJobResponseBodyJobs {
	s.OutputHeight = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetOutputWidth(v int32) *ListVideoAutoFlipJobResponseBodyJobs {
	s.OutputWidth = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetResult(v *ListVideoAutoFlipJobResponseBodyJobsResult) *ListVideoAutoFlipJobResponseBodyJobs {
	s.Result = v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetRetryable(v bool) *ListVideoAutoFlipJobResponseBodyJobs {
	s.Retryable = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetStatus(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.Status = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) SetUserData(v string) *ListVideoAutoFlipJobResponseBodyJobs {
	s.UserData = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobs) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListVideoAutoFlipJobResponseBodyJobsResult struct {
	// 产物视频的新媒资 ID；作为产物持久标识保存。
	//
	// This parameter is required.
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// 产物播放/下载签名 URL，每次查询从媒资服务获取。不要持久化；媒资不可用或地址查询失败时为 null，可稍后重查或通过 MediaId 查询。
	MediaUrl *string `json:"MediaUrl,omitempty" xml:"MediaUrl,omitempty"`
}

func (s ListVideoAutoFlipJobResponseBodyJobsResult) String() string {
	return dara.Prettify(s)
}

func (s ListVideoAutoFlipJobResponseBodyJobsResult) GoString() string {
	return s.String()
}

func (s *ListVideoAutoFlipJobResponseBodyJobsResult) GetMediaId() *string {
	return s.MediaId
}

func (s *ListVideoAutoFlipJobResponseBodyJobsResult) GetMediaUrl() *string {
	return s.MediaUrl
}

func (s *ListVideoAutoFlipJobResponseBodyJobsResult) SetMediaId(v string) *ListVideoAutoFlipJobResponseBodyJobsResult {
	s.MediaId = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobsResult) SetMediaUrl(v string) *ListVideoAutoFlipJobResponseBodyJobsResult {
	s.MediaUrl = &v
	return s
}

func (s *ListVideoAutoFlipJobResponseBodyJobsResult) Validate() error {
	return dara.Validate(s)
}
