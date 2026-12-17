// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitAiGenerationWithSuperResolutionJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *SubmitAiGenerationWithSuperResolutionJobResponseBody
	GetJobId() *string
	SetRequestId(v string) *SubmitAiGenerationWithSuperResolutionJobResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SubmitAiGenerationWithSuperResolutionJobResponseBody
	GetSuccess() *bool
}

type SubmitAiGenerationWithSuperResolutionJobResponseBody struct {
	// The ID of the accepted job, which is used to query the progress and results.
	//
	// This parameter is required.
	//
	// example:
	//
	// agsr_548b051341e04d39833554ff55f0fceb
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The unique identifier of the request.
	//
	// This parameter is required.
	//
	// example:
	//
	// 6D3E1B7C-E307-5C00-A184-DFD5BC0EA564
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. To view the execution result of the job, check the job status.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SubmitAiGenerationWithSuperResolutionJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitAiGenerationWithSuperResolutionJobResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitAiGenerationWithSuperResolutionJobResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *SubmitAiGenerationWithSuperResolutionJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitAiGenerationWithSuperResolutionJobResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SubmitAiGenerationWithSuperResolutionJobResponseBody) SetJobId(v string) *SubmitAiGenerationWithSuperResolutionJobResponseBody {
	s.JobId = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobResponseBody) SetRequestId(v string) *SubmitAiGenerationWithSuperResolutionJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobResponseBody) SetSuccess(v bool) *SubmitAiGenerationWithSuperResolutionJobResponseBody {
	s.Success = &v
	return s
}

func (s *SubmitAiGenerationWithSuperResolutionJobResponseBody) Validate() error {
	return dara.Validate(s)
}
