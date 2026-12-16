// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVideoEnhanceJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *GetVideoEnhanceJobRequest
	GetJobId() *string
}

type GetVideoEnhanceJobRequest struct {
	// The job ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 68ca759e798b40b4903b255*******
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
}

func (s GetVideoEnhanceJobRequest) String() string {
	return dara.Prettify(s)
}

func (s GetVideoEnhanceJobRequest) GoString() string {
	return s.String()
}

func (s *GetVideoEnhanceJobRequest) GetJobId() *string {
	return s.JobId
}

func (s *GetVideoEnhanceJobRequest) SetJobId(v string) *GetVideoEnhanceJobRequest {
	s.JobId = &v
	return s
}

func (s *GetVideoEnhanceJobRequest) Validate() error {
	return dara.Validate(s)
}
