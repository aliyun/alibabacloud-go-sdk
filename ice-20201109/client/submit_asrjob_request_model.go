// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitASRJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *SubmitASRJobRequest
	GetDescription() *string
	SetDuration(v string) *SubmitASRJobRequest
	GetDuration() *string
	SetEditingConfig(v string) *SubmitASRJobRequest
	GetEditingConfig() *string
	SetInputFile(v string) *SubmitASRJobRequest
	GetInputFile() *string
	SetStartTime(v string) *SubmitASRJobRequest
	GetStartTime() *string
	SetTitle(v string) *SubmitASRJobRequest
	GetTitle() *string
	SetUserData(v string) *SubmitASRJobRequest
	GetUserData() *string
}

type SubmitASRJobRequest struct {
	// The job description. The maximum length is 128 bytes.
	//
	// example:
	//
	// Test description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The duration.
	//
	// example:
	//
	// 00:00:10
	Duration *string `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The audio speech-to-text configuration:
	//
	// - HotwordLibraryIdList: the list of hotword library IDs. Currently, only one hotword library ID can be passed. Support for multiple hotword library IDs is planned for the future.
	//
	// - SentenceMaxLength: the maximum length of each sentence in the output result. Type: int.
	//
	// - EnableSemanticSentenceDetection: specifies whether to segment sentences in the output result based on semantics. Type: bool. Default value: false.
	//
	// example:
	//
	// {
	//
	// 	"HotwordLibraryIdList": "******2609a14f54a0636b7e16******"
	//
	// }
	EditingConfig *string `json:"EditingConfig,omitempty" xml:"EditingConfig,omitempty"`
	// The input configuration. OSS URLs and content library material IDs are supported.
	//
	// example:
	//
	// oss://example-bucket.oss-cn-shanghai.aliyuncs.com/example.mp4
	InputFile *string `json:"InputFile,omitempty" xml:"InputFile,omitempty"`
	// The start time.
	//
	// example:
	//
	// 00:00:00
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The job title. The maximum length is 128 bytes.
	//
	// example:
	//
	// Test title
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The custom settings. You can pass in customer business information, such as the business environment and job information, in JSON string format.
	//
	// example:
	//
	// {
	//
	//       "user": "data",
	//
	//       "env": "prod"
	//
	// }
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitASRJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitASRJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitASRJobRequest) GetDescription() *string {
	return s.Description
}

func (s *SubmitASRJobRequest) GetDuration() *string {
	return s.Duration
}

func (s *SubmitASRJobRequest) GetEditingConfig() *string {
	return s.EditingConfig
}

func (s *SubmitASRJobRequest) GetInputFile() *string {
	return s.InputFile
}

func (s *SubmitASRJobRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *SubmitASRJobRequest) GetTitle() *string {
	return s.Title
}

func (s *SubmitASRJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitASRJobRequest) SetDescription(v string) *SubmitASRJobRequest {
	s.Description = &v
	return s
}

func (s *SubmitASRJobRequest) SetDuration(v string) *SubmitASRJobRequest {
	s.Duration = &v
	return s
}

func (s *SubmitASRJobRequest) SetEditingConfig(v string) *SubmitASRJobRequest {
	s.EditingConfig = &v
	return s
}

func (s *SubmitASRJobRequest) SetInputFile(v string) *SubmitASRJobRequest {
	s.InputFile = &v
	return s
}

func (s *SubmitASRJobRequest) SetStartTime(v string) *SubmitASRJobRequest {
	s.StartTime = &v
	return s
}

func (s *SubmitASRJobRequest) SetTitle(v string) *SubmitASRJobRequest {
	s.Title = &v
	return s
}

func (s *SubmitASRJobRequest) SetUserData(v string) *SubmitASRJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitASRJobRequest) Validate() error {
	return dara.Validate(s)
}
