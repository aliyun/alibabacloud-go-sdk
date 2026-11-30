// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVideoAutoFlipJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *GetVideoAutoFlipJobRequest
	GetJobId() *string
	SetYikeLang(v string) *GetVideoAutoFlipJobRequest
	GetYikeLang() *string
}

type GetVideoAutoFlipJobRequest struct {
	// Submit 返回的任务 ID，不能为空白或含控制字符。
	//
	// This parameter is required.
	//
	// example:
	//
	// vaf_4e1aa349c07c417fa307a8d0792ea6ee
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// 可选的展示错误语言，例如 zh-CN、en-US；只影响展示文案，不改变错误码或任务状态。
	//
	// example:
	//
	// zh-CN
	YikeLang *string `json:"YikeLang,omitempty" xml:"YikeLang,omitempty"`
}

func (s GetVideoAutoFlipJobRequest) String() string {
	return dara.Prettify(s)
}

func (s GetVideoAutoFlipJobRequest) GoString() string {
	return s.String()
}

func (s *GetVideoAutoFlipJobRequest) GetJobId() *string {
	return s.JobId
}

func (s *GetVideoAutoFlipJobRequest) GetYikeLang() *string {
	return s.YikeLang
}

func (s *GetVideoAutoFlipJobRequest) SetJobId(v string) *GetVideoAutoFlipJobRequest {
	s.JobId = &v
	return s
}

func (s *GetVideoAutoFlipJobRequest) SetYikeLang(v string) *GetVideoAutoFlipJobRequest {
	s.YikeLang = &v
	return s
}

func (s *GetVideoAutoFlipJobRequest) Validate() error {
	return dara.Validate(s)
}
