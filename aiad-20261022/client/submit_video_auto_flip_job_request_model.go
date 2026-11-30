// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitVideoAutoFlipJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *SubmitVideoAutoFlipJobRequest
	GetClientToken() *string
	SetMediaId(v string) *SubmitVideoAutoFlipJobRequest
	GetMediaId() *string
	SetOutputHeight(v int32) *SubmitVideoAutoFlipJobRequest
	GetOutputHeight() *int32
	SetOutputWidth(v int32) *SubmitVideoAutoFlipJobRequest
	GetOutputWidth() *int32
	SetUserData(v string) *SubmitVideoAutoFlipJobRequest
	GetUserData() *string
}

type SubmitVideoAutoFlipJobRequest struct {
	// 幂等提交键；同一次逻辑请求重试保持不变，新请求换新值。具体必填性见本行。
	//
	// example:
	//
	// video-order-0001
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// 源视频媒资 ID。必须是当前调用身份可访问的、状态 Normal 的视频；文件大小大于 0 且不超过当前媒资大小上限（文档为 5 GiB）。不接受 URL。不能为空白或含控制字符。
	//
	// This parameter is required.
	//
	// example:
	//
	// 12f4b480d91a71f1bf8af6e7e57a6002
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// 输出视频高度（像素），必填正整数；无默认值。不限于竖屏或 9:16 比例。
	//
	// This parameter is required.
	//
	// example:
	//
	// 720
	OutputHeight *int32 `json:"OutputHeight,omitempty" xml:"OutputHeight,omitempty"`
	// 输出视频宽度（像素），必填正整数；无默认值。比例和实际处理能力由下游决定。
	//
	// This parameter is required.
	//
	// example:
	//
	// 640
	OutputWidth *int32 `json:"OutputWidth,omitempty" xml:"OutputWidth,omitempty"`
	// 可选 JSON 对象字符串，最大 8192 字符，保存并在任务查询中回传；不能传非空 NotifyAddress（不支持回调）。
	//
	// example:
	//
	// {"BizOrderId":"order-0001"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitVideoAutoFlipJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoAutoFlipJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitVideoAutoFlipJobRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *SubmitVideoAutoFlipJobRequest) GetMediaId() *string {
	return s.MediaId
}

func (s *SubmitVideoAutoFlipJobRequest) GetOutputHeight() *int32 {
	return s.OutputHeight
}

func (s *SubmitVideoAutoFlipJobRequest) GetOutputWidth() *int32 {
	return s.OutputWidth
}

func (s *SubmitVideoAutoFlipJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitVideoAutoFlipJobRequest) SetClientToken(v string) *SubmitVideoAutoFlipJobRequest {
	s.ClientToken = &v
	return s
}

func (s *SubmitVideoAutoFlipJobRequest) SetMediaId(v string) *SubmitVideoAutoFlipJobRequest {
	s.MediaId = &v
	return s
}

func (s *SubmitVideoAutoFlipJobRequest) SetOutputHeight(v int32) *SubmitVideoAutoFlipJobRequest {
	s.OutputHeight = &v
	return s
}

func (s *SubmitVideoAutoFlipJobRequest) SetOutputWidth(v int32) *SubmitVideoAutoFlipJobRequest {
	s.OutputWidth = &v
	return s
}

func (s *SubmitVideoAutoFlipJobRequest) SetUserData(v string) *SubmitVideoAutoFlipJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitVideoAutoFlipJobRequest) Validate() error {
	return dara.Validate(s)
}
