// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitVideoCognitionJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInput(v *SubmitVideoCognitionJobRequestInput) *SubmitVideoCognitionJobRequest
	GetInput() *SubmitVideoCognitionJobRequestInput
	SetParams(v string) *SubmitVideoCognitionJobRequest
	GetParams() *string
	SetTemplateConfig(v string) *SubmitVideoCognitionJobRequest
	GetTemplateConfig() *string
	SetTemplateId(v string) *SubmitVideoCognitionJobRequest
	GetTemplateId() *string
	SetTitle(v string) *SubmitVideoCognitionJobRequest
	GetTitle() *string
	SetUserData(v string) *SubmitVideoCognitionJobRequest
	GetUserData() *string
}

type SubmitVideoCognitionJobRequest struct {
	// The input media structure.
	Input *SubmitVideoCognitionJobRequestInput `json:"Input,omitempty" xml:"Input,omitempty" type:"Struct"`
	// The additional request parameters, represented as a JSON string. This parameter supports additional parameters for operators such as natural language processing, shot segmentation, custom tagging, and action recognition.
	//
	// example:
	//
	// {
	//
	// 	"nlpParams": {
	//
	// 		"sourceLanguage": "cn",
	//
	// 		"diarizationEnabled": true,
	//
	// 		"speakerCount": 2,
	//
	// 		"summarizationEnabled": true,
	//
	// 		"summarizationTypes": "Paragraph,Conversational,QuestionsAnswering,MindMap",
	//
	// 		"translationEnabled": true,
	//
	// 		"targetLanguages": "en",
	//
	// 		"autoChaptersEnabled": true,
	//
	// 		"meetingAssistanceEnabled": true
	//
	// 	}
	//
	// }
	Params *string `json:"Params,omitempty" xml:"Params,omitempty"`
	// The template configuration.
	//
	// example:
	//
	// {"AnalyseTypes":"ocr,face"}
	TemplateConfig *string `json:"TemplateConfig,omitempty" xml:"TemplateConfig,omitempty"`
	// The ID of the template used to specify the analysis algorithm. For related operations, see [Create a custom template](https://www.alibabacloud.com/help/en/ims/developer-reference/api-ice-2020-11-09-createcustomtemplate) and [Smart label templates](https://www.alibabacloud.com/help/en/ims/user-guide/smart-tagging-template).
	//
	// example:
	//
	// 39f8e0bc00***************
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The video title. The title supports Chinese characters, English letters, digits, and hyphens (-). It cannot start with a special character and cannot exceed 256 bytes in length.
	//
	// example:
	//
	// example-title-****
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The user-defined data. This data is returned as-is when the result is retrieved. The length cannot exceed 1,024 bytes.
	//
	// example:
	//
	// {"test":1}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitVideoCognitionJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoCognitionJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitVideoCognitionJobRequest) GetInput() *SubmitVideoCognitionJobRequestInput {
	return s.Input
}

func (s *SubmitVideoCognitionJobRequest) GetParams() *string {
	return s.Params
}

func (s *SubmitVideoCognitionJobRequest) GetTemplateConfig() *string {
	return s.TemplateConfig
}

func (s *SubmitVideoCognitionJobRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *SubmitVideoCognitionJobRequest) GetTitle() *string {
	return s.Title
}

func (s *SubmitVideoCognitionJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitVideoCognitionJobRequest) SetInput(v *SubmitVideoCognitionJobRequestInput) *SubmitVideoCognitionJobRequest {
	s.Input = v
	return s
}

func (s *SubmitVideoCognitionJobRequest) SetParams(v string) *SubmitVideoCognitionJobRequest {
	s.Params = &v
	return s
}

func (s *SubmitVideoCognitionJobRequest) SetTemplateConfig(v string) *SubmitVideoCognitionJobRequest {
	s.TemplateConfig = &v
	return s
}

func (s *SubmitVideoCognitionJobRequest) SetTemplateId(v string) *SubmitVideoCognitionJobRequest {
	s.TemplateId = &v
	return s
}

func (s *SubmitVideoCognitionJobRequest) SetTitle(v string) *SubmitVideoCognitionJobRequest {
	s.Title = &v
	return s
}

func (s *SubmitVideoCognitionJobRequest) SetUserData(v string) *SubmitVideoCognitionJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitVideoCognitionJobRequest) Validate() error {
	if s.Input != nil {
		if err := s.Input.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitVideoCognitionJobRequestInput struct {
	// The media address. If the Type parameter is set to OSS, specify an OSS address, such as OSS://test-bucket/video/202208/test.mp4. If the Type parameter is set to Media, specify a mediaId, such as c5c62d8f0361337cab312dce8e77dc6d. If the Type parameter is set to URL, specify an HTTP URL, such as https://zc-test.oss-cn-shanghai.aliyuncs.com/test/unknowFace.mp4.
	//
	// example:
	//
	// c5c62d8f03613************c6d
	Media *string `json:"Media,omitempty" xml:"Media,omitempty"`
	// The media type. Valid values:
	//
	// - OSS
	//
	// - Media
	//
	// - URL
	//
	// example:
	//
	// Media
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s SubmitVideoCognitionJobRequestInput) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoCognitionJobRequestInput) GoString() string {
	return s.String()
}

func (s *SubmitVideoCognitionJobRequestInput) GetMedia() *string {
	return s.Media
}

func (s *SubmitVideoCognitionJobRequestInput) GetType() *string {
	return s.Type
}

func (s *SubmitVideoCognitionJobRequestInput) SetMedia(v string) *SubmitVideoCognitionJobRequestInput {
	s.Media = &v
	return s
}

func (s *SubmitVideoCognitionJobRequestInput) SetType(v string) *SubmitVideoCognitionJobRequestInput {
	s.Type = &v
	return s
}

func (s *SubmitVideoCognitionJobRequestInput) Validate() error {
	return dara.Validate(s)
}
