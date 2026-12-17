// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVideoSuperResolutionJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *GetVideoSuperResolutionJobRequest
	GetJobId() *string
	SetTeamId(v string) *GetVideoSuperResolutionJobRequest
	GetTeamId() *string
	SetYikeLang(v string) *GetVideoSuperResolutionJobRequest
	GetYikeLang() *string
}

type GetVideoSuperResolutionJobRequest struct {
	// The job ID returned by calling SubmitVideoSuperResolutionJob. The value must be 1 to 64 characters in length and cannot be empty or contain control characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// vsr_6219895b81ce472a93d28a7466ffa24e
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The ID of the team to which the query scope belongs. Only the default team of the current account is supported. If this parameter is not specified, the default team is used.
	//
	// example:
	//
	// 1234567890123456_default
	TeamId *string `json:"TeamId,omitempty" xml:"TeamId,omitempty"`
	// The optional language for displaying error messages, such as zh-CN and en-US. This parameter only affects the displayed text and does not change the error code or job status.
	//
	// example:
	//
	// zh-CN
	YikeLang *string `json:"YikeLang,omitempty" xml:"YikeLang,omitempty"`
}

func (s GetVideoSuperResolutionJobRequest) String() string {
	return dara.Prettify(s)
}

func (s GetVideoSuperResolutionJobRequest) GoString() string {
	return s.String()
}

func (s *GetVideoSuperResolutionJobRequest) GetJobId() *string {
	return s.JobId
}

func (s *GetVideoSuperResolutionJobRequest) GetTeamId() *string {
	return s.TeamId
}

func (s *GetVideoSuperResolutionJobRequest) GetYikeLang() *string {
	return s.YikeLang
}

func (s *GetVideoSuperResolutionJobRequest) SetJobId(v string) *GetVideoSuperResolutionJobRequest {
	s.JobId = &v
	return s
}

func (s *GetVideoSuperResolutionJobRequest) SetTeamId(v string) *GetVideoSuperResolutionJobRequest {
	s.TeamId = &v
	return s
}

func (s *GetVideoSuperResolutionJobRequest) SetYikeLang(v string) *GetVideoSuperResolutionJobRequest {
	s.YikeLang = &v
	return s
}

func (s *GetVideoSuperResolutionJobRequest) Validate() error {
	return dara.Validate(s)
}
