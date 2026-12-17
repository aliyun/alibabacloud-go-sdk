// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitVideoAutoFlipJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *SubmitVideoAutoFlipJobResponseBody
	GetJobId() *string
	SetRequestId(v string) *SubmitVideoAutoFlipJobResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SubmitVideoAutoFlipJobResponseBody
	GetSuccess() *bool
}

type SubmitVideoAutoFlipJobResponseBody struct {
	// The ID of the accepted job. A returned ID does not indicate that processing is complete. Query the result by using the Get or List operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// vaf_1e513a549c2e45d1abfd1c1493f524a0
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The ID of the request.
	//
	// This parameter is required.
	//
	// example:
	//
	// 88DA9D85-2BEE-57D2-896D-3D201B4F34DC
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. The value is true if the request is successful.
	//
	// This parameter is required.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SubmitVideoAutoFlipJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoAutoFlipJobResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitVideoAutoFlipJobResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *SubmitVideoAutoFlipJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitVideoAutoFlipJobResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SubmitVideoAutoFlipJobResponseBody) SetJobId(v string) *SubmitVideoAutoFlipJobResponseBody {
	s.JobId = &v
	return s
}

func (s *SubmitVideoAutoFlipJobResponseBody) SetRequestId(v string) *SubmitVideoAutoFlipJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitVideoAutoFlipJobResponseBody) SetSuccess(v bool) *SubmitVideoAutoFlipJobResponseBody {
	s.Success = &v
	return s
}

func (s *SubmitVideoAutoFlipJobResponseBody) Validate() error {
	return dara.Validate(s)
}
