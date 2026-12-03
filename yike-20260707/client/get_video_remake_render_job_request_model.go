// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVideoRemakeRenderJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *GetVideoRemakeRenderJobRequest
	GetJobId() *string
}

type GetVideoRemakeRenderJobRequest struct {
	// Required. The job ID returned by SubmitVideoRemakeRenderJob.
	//
	// example:
	//
	// 0123456789abcdef0123456789abcdef
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
}

func (s GetVideoRemakeRenderJobRequest) String() string {
	return dara.Prettify(s)
}

func (s GetVideoRemakeRenderJobRequest) GoString() string {
	return s.String()
}

func (s *GetVideoRemakeRenderJobRequest) GetJobId() *string {
	return s.JobId
}

func (s *GetVideoRemakeRenderJobRequest) SetJobId(v string) *GetVideoRemakeRenderJobRequest {
	s.JobId = &v
	return s
}

func (s *GetVideoRemakeRenderJobRequest) Validate() error {
	return dara.Validate(s)
}
