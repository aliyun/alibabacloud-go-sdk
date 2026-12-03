// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitStoryboardScriptGenerateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *SubmitStoryboardScriptGenerateResponseBody
	GetJobId() *string
	SetRequestId(v string) *SubmitStoryboardScriptGenerateResponseBody
	GetRequestId() *string
}

type SubmitStoryboardScriptGenerateResponseBody struct {
	// The job ID.
	//
	// example:
	//
	// 68ca759e798b40b4903b255********
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// Id of the request
	//
	// example:
	//
	// ******11-DB8D-4A9A-875B-275798******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SubmitStoryboardScriptGenerateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitStoryboardScriptGenerateResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitStoryboardScriptGenerateResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *SubmitStoryboardScriptGenerateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitStoryboardScriptGenerateResponseBody) SetJobId(v string) *SubmitStoryboardScriptGenerateResponseBody {
	s.JobId = &v
	return s
}

func (s *SubmitStoryboardScriptGenerateResponseBody) SetRequestId(v string) *SubmitStoryboardScriptGenerateResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitStoryboardScriptGenerateResponseBody) Validate() error {
	return dara.Validate(s)
}
