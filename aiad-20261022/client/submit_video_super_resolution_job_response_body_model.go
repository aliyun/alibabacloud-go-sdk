// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitVideoSuperResolutionJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *SubmitVideoSuperResolutionJobResponseBody
	GetJobId() *string
	SetRequestId(v string) *SubmitVideoSuperResolutionJobResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SubmitVideoSuperResolutionJobResponseBody
	GetSuccess() *bool
}

type SubmitVideoSuperResolutionJobResponseBody struct {
	// The ID of the accepted task. You can use this ID to call GetVideoSuperResolutionJob to query the processing result.
	//
	// This parameter is required.
	//
	// example:
	//
	// vsr_6219895b81ce472a93d28a7466ffa24e
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The ID of the request.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2DD31858-D49A-5BBE-ABE6-D220ADF7B36C
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. The value is true if the request is successful.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SubmitVideoSuperResolutionJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoSuperResolutionJobResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitVideoSuperResolutionJobResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *SubmitVideoSuperResolutionJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitVideoSuperResolutionJobResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SubmitVideoSuperResolutionJobResponseBody) SetJobId(v string) *SubmitVideoSuperResolutionJobResponseBody {
	s.JobId = &v
	return s
}

func (s *SubmitVideoSuperResolutionJobResponseBody) SetRequestId(v string) *SubmitVideoSuperResolutionJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitVideoSuperResolutionJobResponseBody) SetSuccess(v bool) *SubmitVideoSuperResolutionJobResponseBody {
	s.Success = &v
	return s
}

func (s *SubmitVideoSuperResolutionJobResponseBody) Validate() error {
	return dara.Validate(s)
}
