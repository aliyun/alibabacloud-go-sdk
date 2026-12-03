// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitVideoRemakeRenderJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *SubmitVideoRemakeRenderJobResponseBody
	GetJobId() *string
	SetRequestId(v string) *SubmitVideoRemakeRenderJobResponseBody
	GetRequestId() *string
}

type SubmitVideoRemakeRenderJobResponseBody struct {
	// The ID of the unified video remake task. You can use GetVideoRemakeRenderJob to query the progress and obtain the final video.
	//
	// example:
	//
	// 0123456789abcdef0123456789abcdef
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The tracking identifier for this submission request.
	//
	// example:
	//
	// 12345678-1234-4321-ABCD-123456789012
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SubmitVideoRemakeRenderJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoRemakeRenderJobResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitVideoRemakeRenderJobResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *SubmitVideoRemakeRenderJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitVideoRemakeRenderJobResponseBody) SetJobId(v string) *SubmitVideoRemakeRenderJobResponseBody {
	s.JobId = &v
	return s
}

func (s *SubmitVideoRemakeRenderJobResponseBody) SetRequestId(v string) *SubmitVideoRemakeRenderJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitVideoRemakeRenderJobResponseBody) Validate() error {
	return dara.Validate(s)
}
