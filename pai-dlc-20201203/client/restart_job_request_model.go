// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRestartJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *RestartJobRequest
	GetJobId() *string
	SetReason(v string) *RestartJobRequest
	GetReason() *string
}

type RestartJobRequest struct {
	// The job ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// dlc-20210126170216-mtl37ge7gkvdz
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The reason for the restart.
	//
	// example:
	//
	// Suspected node failure, manual restart
	Reason *string `json:"Reason,omitempty" xml:"Reason,omitempty"`
}

func (s RestartJobRequest) String() string {
	return dara.Prettify(s)
}

func (s RestartJobRequest) GoString() string {
	return s.String()
}

func (s *RestartJobRequest) GetJobId() *string {
	return s.JobId
}

func (s *RestartJobRequest) GetReason() *string {
	return s.Reason
}

func (s *RestartJobRequest) SetJobId(v string) *RestartJobRequest {
	s.JobId = &v
	return s
}

func (s *RestartJobRequest) SetReason(v string) *RestartJobRequest {
	s.Reason = &v
	return s
}

func (s *RestartJobRequest) Validate() error {
	return dara.Validate(s)
}
