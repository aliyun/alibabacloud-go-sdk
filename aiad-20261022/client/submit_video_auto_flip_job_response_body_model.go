// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitVideoAutoFlipJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *SubmitVideoAutoFlipJobResponseBody
	GetJobId() *string
	SetRequestId(v string) *SubmitVideoAutoFlipJobResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SubmitVideoAutoFlipJobResponseBody
	GetSuccess() *bool
}

type SubmitVideoAutoFlipJobResponseBody struct {
	// 已受理的任务 ID。返回 ID 不代表处理完成，请通过 Get/List 查询结果。
	//
	// This parameter is required.
	//
	// example:
	//
	// vaf_4e1aa349c07c417fa307a8d0792ea6ee
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// 本次请求 ID，由平台生成并由后端回填。
	//
	// This parameter is required.
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// 成功响应固定为 true
	//
	// This parameter is required.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SubmitVideoAutoFlipJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoAutoFlipJobResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitVideoAutoFlipJobResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *SubmitVideoAutoFlipJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitVideoAutoFlipJobResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SubmitVideoAutoFlipJobResponseBody) SetJobId(v string) *SubmitVideoAutoFlipJobResponseBody {
	s.JobId = &v
	return s
}

func (s *SubmitVideoAutoFlipJobResponseBody) SetRequestId(v string) *SubmitVideoAutoFlipJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitVideoAutoFlipJobResponseBody) SetSuccess(v bool) *SubmitVideoAutoFlipJobResponseBody {
	s.Success = &v
	return s
}

func (s *SubmitVideoAutoFlipJobResponseBody) Validate() error {
	return dara.Validate(s)
}
