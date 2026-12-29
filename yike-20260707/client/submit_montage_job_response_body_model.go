// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitMontageJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *SubmitMontageJobResponseBody
	GetJobId() *string
	SetProjectId(v string) *SubmitMontageJobResponseBody
	GetProjectId() *string
	SetRequestId(v string) *SubmitMontageJobResponseBody
	GetRequestId() *string
	SetStatus(v string) *SubmitMontageJobResponseBody
	GetStatus() *string
}

type SubmitMontageJobResponseBody struct {
	// The ID of the remix parent task.
	//
	// example:
	//
	// montage_7a91****b5c6
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The editing project ID.
	//
	// example:
	//
	// 6f2d****42aa
	ProjectId *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Id of the request
	//
	// example:
	//
	// E4C3****52F3
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status of the remix task.
	//
	// example:
	//
	// Queued
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s SubmitMontageJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitMontageJobResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitMontageJobResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *SubmitMontageJobResponseBody) GetProjectId() *string {
	return s.ProjectId
}

func (s *SubmitMontageJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitMontageJobResponseBody) GetStatus() *string {
	return s.Status
}

func (s *SubmitMontageJobResponseBody) SetJobId(v string) *SubmitMontageJobResponseBody {
	s.JobId = &v
	return s
}

func (s *SubmitMontageJobResponseBody) SetProjectId(v string) *SubmitMontageJobResponseBody {
	s.ProjectId = &v
	return s
}

func (s *SubmitMontageJobResponseBody) SetRequestId(v string) *SubmitMontageJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitMontageJobResponseBody) SetStatus(v string) *SubmitMontageJobResponseBody {
	s.Status = &v
	return s
}

func (s *SubmitMontageJobResponseBody) Validate() error {
	return dara.Validate(s)
}
