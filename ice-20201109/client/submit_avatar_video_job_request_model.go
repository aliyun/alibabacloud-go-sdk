// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitAvatarVideoJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *SubmitAvatarVideoJobRequest
	GetDescription() *string
	SetEditingConfig(v string) *SubmitAvatarVideoJobRequest
	GetEditingConfig() *string
	SetInputConfig(v string) *SubmitAvatarVideoJobRequest
	GetInputConfig() *string
	SetOutputConfig(v string) *SubmitAvatarVideoJobRequest
	GetOutputConfig() *string
	SetTitle(v string) *SubmitAvatarVideoJobRequest
	GetTitle() *string
	SetUserData(v string) *SubmitAvatarVideoJobRequest
	GetUserData() *string
}

type SubmitAvatarVideoJobRequest struct {
	// The description of the task. The description can be up to 128 bytes in length.
	//
	// example:
	//
	// Test Description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The configuration information for the digital human task. You can configure information such as the digital human ID, voice, and speech rate.
	//
	// example:
	//
	// {"AvatarId":"yunqiao"}
	EditingConfig *string `json:"EditingConfig,omitempty" xml:"EditingConfig,omitempty"`
	// The input parameters for the digital human task. Text, audio files stored in OSS, and media assets are supported as input. Audio files support only the MP3 or WAV format.
	//
	// 	Notice: The length of the input text cannot be less than 5 characters.
	//
	// example:
	//
	// {"Text": "Do you not see the Yellow River\"s waters descending from heaven, rushing to the sea never to return.Do you not see in the bright mirror of the high hall, the sad sight of white hair,Hair turns from black to white in the course of a day."}
	InputConfig *string `json:"InputConfig,omitempty" xml:"InputConfig,omitempty"`
	// The output information of the task. You can configure the output address.
	//
	// example:
	//
	// {"MediaURL":"https://your-bucket.oss-cn-shanghai.aliyuncs.com/xxx.mp4"}
	OutputConfig *string `json:"OutputConfig,omitempty" xml:"OutputConfig,omitempty"`
	// The title of the task. The title can be up to 128 bytes in length.
	//
	// example:
	//
	// Test Title
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The custom settings of the user. You can pass in customer business information, such as the business environment and task information, in JSON string format.
	//
	// example:
	//
	// {"user":"data","env":"prod"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitAvatarVideoJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitAvatarVideoJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitAvatarVideoJobRequest) GetDescription() *string {
	return s.Description
}

func (s *SubmitAvatarVideoJobRequest) GetEditingConfig() *string {
	return s.EditingConfig
}

func (s *SubmitAvatarVideoJobRequest) GetInputConfig() *string {
	return s.InputConfig
}

func (s *SubmitAvatarVideoJobRequest) GetOutputConfig() *string {
	return s.OutputConfig
}

func (s *SubmitAvatarVideoJobRequest) GetTitle() *string {
	return s.Title
}

func (s *SubmitAvatarVideoJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitAvatarVideoJobRequest) SetDescription(v string) *SubmitAvatarVideoJobRequest {
	s.Description = &v
	return s
}

func (s *SubmitAvatarVideoJobRequest) SetEditingConfig(v string) *SubmitAvatarVideoJobRequest {
	s.EditingConfig = &v
	return s
}

func (s *SubmitAvatarVideoJobRequest) SetInputConfig(v string) *SubmitAvatarVideoJobRequest {
	s.InputConfig = &v
	return s
}

func (s *SubmitAvatarVideoJobRequest) SetOutputConfig(v string) *SubmitAvatarVideoJobRequest {
	s.OutputConfig = &v
	return s
}

func (s *SubmitAvatarVideoJobRequest) SetTitle(v string) *SubmitAvatarVideoJobRequest {
	s.Title = &v
	return s
}

func (s *SubmitAvatarVideoJobRequest) SetUserData(v string) *SubmitAvatarVideoJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitAvatarVideoJobRequest) Validate() error {
	return dara.Validate(s)
}
