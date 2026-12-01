// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitTraceM3u8JobShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetKeyUri(v string) *SubmitTraceM3u8JobShrinkRequest
	GetKeyUri() *string
	SetOutputShrink(v string) *SubmitTraceM3u8JobShrinkRequest
	GetOutputShrink() *string
	SetParams(v string) *SubmitTraceM3u8JobShrinkRequest
	GetParams() *string
	SetTrace(v string) *SubmitTraceM3u8JobShrinkRequest
	GetTrace() *string
	SetTraceMediaId(v string) *SubmitTraceM3u8JobShrinkRequest
	GetTraceMediaId() *string
}

type SubmitTraceM3u8JobShrinkRequest struct {
	// The URI of the key server.
	//
	// example:
	//
	// https://cipher.abc.com
	KeyUri *string `json:"KeyUri,omitempty" xml:"KeyUri,omitempty"`
	// The OSS output address of the m3u8 file.
	//
	//
	// > The region of the OSS bucket must be the same as the region of the current MPS.
	//
	// This parameter is required.
	OutputShrink *string `json:"Output,omitempty" xml:"Output,omitempty"`
	// The watermark job parameters. The value is a JSON string. The following parameters are supported:
	//
	// - m3u8Type: the algorithm type. Default value: v1.
	//
	//   - v1: generates an m3u8 file with an absolute path, which can be played directly. The signature authentication is valid for 24 hours. After the authentication expires, you must resubmit the job to obtain the m3u8 file.
	//
	//   - v2: generates an m3u8 file with a relative path, which must be placed in the same directory as the TS files.
	//
	// example:
	//
	// {"m3u8Type":"v1"}
	Params *string `json:"Params,omitempty" xml:"Params,omitempty"`
	// The tracing watermark information.
	//
	// example:
	//
	// Traceability Watermark Test
	Trace *string `json:"Trace,omitempty" xml:"Trace,omitempty"`
	// The media ID of the processed tracing watermark AB stream. You can obtain this ID from the response parameters of the operation that submits a video tracing watermark AB stream job.
	//
	// example:
	//
	// 437bd2b516ffda105d07b12a9a82****
	TraceMediaId *string `json:"TraceMediaId,omitempty" xml:"TraceMediaId,omitempty"`
}

func (s SubmitTraceM3u8JobShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitTraceM3u8JobShrinkRequest) GoString() string {
	return s.String()
}

func (s *SubmitTraceM3u8JobShrinkRequest) GetKeyUri() *string {
	return s.KeyUri
}

func (s *SubmitTraceM3u8JobShrinkRequest) GetOutputShrink() *string {
	return s.OutputShrink
}

func (s *SubmitTraceM3u8JobShrinkRequest) GetParams() *string {
	return s.Params
}

func (s *SubmitTraceM3u8JobShrinkRequest) GetTrace() *string {
	return s.Trace
}

func (s *SubmitTraceM3u8JobShrinkRequest) GetTraceMediaId() *string {
	return s.TraceMediaId
}

func (s *SubmitTraceM3u8JobShrinkRequest) SetKeyUri(v string) *SubmitTraceM3u8JobShrinkRequest {
	s.KeyUri = &v
	return s
}

func (s *SubmitTraceM3u8JobShrinkRequest) SetOutputShrink(v string) *SubmitTraceM3u8JobShrinkRequest {
	s.OutputShrink = &v
	return s
}

func (s *SubmitTraceM3u8JobShrinkRequest) SetParams(v string) *SubmitTraceM3u8JobShrinkRequest {
	s.Params = &v
	return s
}

func (s *SubmitTraceM3u8JobShrinkRequest) SetTrace(v string) *SubmitTraceM3u8JobShrinkRequest {
	s.Trace = &v
	return s
}

func (s *SubmitTraceM3u8JobShrinkRequest) SetTraceMediaId(v string) *SubmitTraceM3u8JobShrinkRequest {
	s.TraceMediaId = &v
	return s
}

func (s *SubmitTraceM3u8JobShrinkRequest) Validate() error {
	return dara.Validate(s)
}
