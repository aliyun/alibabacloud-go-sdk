// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMontageJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *GetMontageJobRequest
	GetJobId() *string
}

type GetMontageJobRequest struct {
	// The ID of the parent montage task returned by SubmitMontageJob.
	//
	// This parameter is required.
	//
	// example:
	//
	// montage_7a91****b5c6
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
}

func (s GetMontageJobRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMontageJobRequest) GoString() string {
	return s.String()
}

func (s *GetMontageJobRequest) GetJobId() *string {
	return s.JobId
}

func (s *GetMontageJobRequest) SetJobId(v string) *GetMontageJobRequest {
	s.JobId = &v
	return s
}

func (s *GetMontageJobRequest) Validate() error {
	return dara.Validate(s)
}
