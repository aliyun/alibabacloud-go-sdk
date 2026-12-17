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
	// The task ID returned by the Submit operation. The ID cannot be empty or contain control characters. It must be 1 to 64 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// vaf_1e513a549c2e45d1abfd1c1493f524a0
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The optional language for displaying error messages, such as zh-CN or en-US. This parameter only affects the displayed text and does not change the error code or task status.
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
