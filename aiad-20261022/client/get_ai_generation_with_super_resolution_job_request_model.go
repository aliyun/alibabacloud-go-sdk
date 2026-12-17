// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAiGenerationWithSuperResolutionJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *GetAiGenerationWithSuperResolutionJobRequest
	GetJobId() *string
	SetTeamId(v string) *GetAiGenerationWithSuperResolutionJobRequest
	GetTeamId() *string
	SetYikeLang(v string) *GetAiGenerationWithSuperResolutionJobRequest
	GetYikeLang() *string
}

type GetAiGenerationWithSuperResolutionJobRequest struct {
	// The ID of the task returned by calling SubmitAiGenerationWithSuperResolutionJob. The ID must be 1 to 64 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// agsr_548b051341e04d39833554ff55f0fceb
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The ID of the team to which the query scope belongs. Only teams under the current account are supported. If this parameter is omitted, the default team is used.
	//
	// example:
	//
	// 1234567890123456_default
	TeamId *string `json:"TeamId,omitempty" xml:"TeamId,omitempty"`
	// The prompt language used when a request error occurs. Valid values: zh-CN (Simplified Chinese) and en-US (English). Default value: zh-CN. The ErrorMessage returned when a task fails is in English.
	//
	// example:
	//
	// zh-CN
	YikeLang *string `json:"YikeLang,omitempty" xml:"YikeLang,omitempty"`
}

func (s GetAiGenerationWithSuperResolutionJobRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAiGenerationWithSuperResolutionJobRequest) GoString() string {
	return s.String()
}

func (s *GetAiGenerationWithSuperResolutionJobRequest) GetJobId() *string {
	return s.JobId
}

func (s *GetAiGenerationWithSuperResolutionJobRequest) GetTeamId() *string {
	return s.TeamId
}

func (s *GetAiGenerationWithSuperResolutionJobRequest) GetYikeLang() *string {
	return s.YikeLang
}

func (s *GetAiGenerationWithSuperResolutionJobRequest) SetJobId(v string) *GetAiGenerationWithSuperResolutionJobRequest {
	s.JobId = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobRequest) SetTeamId(v string) *GetAiGenerationWithSuperResolutionJobRequest {
	s.TeamId = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobRequest) SetYikeLang(v string) *GetAiGenerationWithSuperResolutionJobRequest {
	s.YikeLang = &v
	return s
}

func (s *GetAiGenerationWithSuperResolutionJobRequest) Validate() error {
	return dara.Validate(s)
}
