// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitTraceExtractJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCallBack(v string) *SubmitTraceExtractJobRequest
	GetCallBack() *string
	SetInput(v string) *SubmitTraceExtractJobRequest
	GetInput() *string
	SetParams(v string) *SubmitTraceExtractJobRequest
	GetParams() *string
	SetUrl(v string) *SubmitTraceExtractJobRequest
	GetUrl() *string
	SetUserData(v string) *SubmitTraceExtractJobRequest
	GetUserData() *string
}

type SubmitTraceExtractJobRequest struct {
	// The callback URL for job results. Only HTTP URLs are supported.
	//
	// example:
	//
	// http://example.com/callback
	CallBack *string `json:"CallBack,omitempty" xml:"CallBack,omitempty"`
	// The OSS address of the input file for trace watermark extraction.
	//
	// example:
	//
	// {"Bucket":"example","Location":"oss-cn-shanghai","Object":"example.mp4"}
	Input *string `json:"Input,omitempty" xml:"Input,omitempty"`
	// Parameters for the extraction job, specified as a JSON string. The following parameter is supported:
	//
	// - m3u8Type: The algorithm type. Default: v1.
	//
	//   - v1: Extracts an M3U8 file with an absolute path.
	//
	//   - v2: Extracts an M3U8 file with a relative path.
	//
	// example:
	//
	// {"m3u8Type":"v1"}
	Params *string `json:"Params,omitempty" xml:"Params,omitempty"`
	// A publicly accessible URL of the video file. If specified, this URL is used as the job input and takes precedence over the Input parameter.
	//
	// example:
	//
	// http://www.example.com/video/test.mp4
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
	// User-defined data. Maximum length: 1,024 bytes.
	//
	// example:
	//
	// 123
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitTraceExtractJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitTraceExtractJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitTraceExtractJobRequest) GetCallBack() *string {
	return s.CallBack
}

func (s *SubmitTraceExtractJobRequest) GetInput() *string {
	return s.Input
}

func (s *SubmitTraceExtractJobRequest) GetParams() *string {
	return s.Params
}

func (s *SubmitTraceExtractJobRequest) GetUrl() *string {
	return s.Url
}

func (s *SubmitTraceExtractJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitTraceExtractJobRequest) SetCallBack(v string) *SubmitTraceExtractJobRequest {
	s.CallBack = &v
	return s
}

func (s *SubmitTraceExtractJobRequest) SetInput(v string) *SubmitTraceExtractJobRequest {
	s.Input = &v
	return s
}

func (s *SubmitTraceExtractJobRequest) SetParams(v string) *SubmitTraceExtractJobRequest {
	s.Params = &v
	return s
}

func (s *SubmitTraceExtractJobRequest) SetUrl(v string) *SubmitTraceExtractJobRequest {
	s.Url = &v
	return s
}

func (s *SubmitTraceExtractJobRequest) SetUserData(v string) *SubmitTraceExtractJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitTraceExtractJobRequest) Validate() error {
	return dara.Validate(s)
}
