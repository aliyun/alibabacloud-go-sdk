// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitSceneMediaSelectionJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEditingConfig(v string) *SubmitSceneMediaSelectionJobRequest
	GetEditingConfig() *string
	SetInputConfig(v string) *SubmitSceneMediaSelectionJobRequest
	GetInputConfig() *string
	SetJobType(v string) *SubmitSceneMediaSelectionJobRequest
	GetJobType() *string
	SetOutputConfig(v string) *SubmitSceneMediaSelectionJobRequest
	GetOutputConfig() *string
	SetUserData(v string) *SubmitSceneMediaSelectionJobRequest
	GetUserData() *string
}

type SubmitSceneMediaSelectionJobRequest struct {
	// The editing configuration, which is the same as the EditingConfig parameter for the intelligent graphic matching and highlight mashup features of one-click video production.
	//
	// - When JobType is set to Smart_Mix_Media_Select, see [Intelligent graphic matching parameter settings](https://www.alibabacloud.com/help/en/ims/use-cases/intelligent-graphic-matching-into-a-piece/).
	//
	// - When JobType is set to Screen_Media_Highlights_Media_Select, see [Highlight mashup parameter settings](https://www.alibabacloud.com/help/en/ims/use-cases/create-highlight-videos).
	//
	// example:
	//
	// {
	//
	//   "MediaConfig": {
	//
	//       "Volume": 0
	//
	//   },
	//
	//   "SpeechConfig": {
	//
	//       "Volume": 1
	//
	//   },
	//
	//  "BackgroundMusicConfig": {
	//
	//       "Volume": 0.3
	//
	//   }
	//
	// }
	EditingConfig *string `json:"EditingConfig,omitempty" xml:"EditingConfig,omitempty"`
	// The input configuration, which is the same as the InputConfig parameter for the intelligent graphic matching and highlight mashup features of one-click video production.
	//
	// - When JobType is set to Smart_Mix_Media_Select, see [Intelligent graphic matching parameter settings](https://www.alibabacloud.com/help/en/ims/use-cases/intelligent-graphic-matching-into-a-piece/).
	//
	// - When JobType is set to Screen_Media_Highlights_Media_Select, see [Highlight mashup parameter settings](https://www.alibabacloud.com/help/en/ims/use-cases/create-highlight-videos).
	//
	// This parameter is required.
	//
	// example:
	//
	// {
	//
	// 	"BackgroundMusic": "****75c3936f3a8743850f2da942****",
	//
	// 	"MediaArray": [
	//
	// 		"https://test-bucket.oss-cn-shanghai.aliyuncs.com/test.mp4"
	//
	// 	],
	//
	// 	"SpeechTextArray": [
	//
	// 		"A new Hema Fresh store just opened at the mall nearby, and today is its grand opening.",
	//
	// 		"There are quite a few people in the mall, and snacks and drinks are pretty affordable—come check it out!"
	//
	// 	]
	//
	// }
	InputConfig *string `json:"InputConfig,omitempty" xml:"InputConfig,omitempty"`
	// The task type. Valid values:
	//
	// - Smart_Mix_Media_Select: intelligent matching material selection.
	//
	// - Screen_Media_Highlights_Media_Select: highlight mashup material selection.
	//
	// Differences between the two scenarios:
	//
	// - Intelligent matching: You input voiceover scripts along with video and image materials. The system selects the most matching video and image materials based on the voiceover script content and returns the matching results. This scenario includes two sub-scenarios: general edition and film and television highlight edition. The general edition is suitable for daily general-purpose materials such as lifestyle, travel, and marketing. The film and television highlight edition is more suitable for plot-driven materials such as TV series and movies.
	//
	// - Highlight mashup: You input video materials (typically multi-episode short dramas). The system automatically selects appropriate highlight segments based on highlight definitions or storylines for subsequent mashup production.
	//
	// This parameter is required.
	//
	// example:
	//
	// Smart_Mix_Media_Select
	JobType *string `json:"JobType,omitempty" xml:"JobType,omitempty"`
	// The output configuration, which is the same as the OutputConfig parameter for the intelligent graphic matching and highlight mashup features of one-click video production.
	//
	// - When JobType is set to Smart_Mix_Media_Select, see [Intelligent graphic matching parameter settings](https://www.alibabacloud.com/help/en/ims/use-cases/intelligent-graphic-matching-into-a-piece/).
	//
	// - When JobType is set to Screen_Media_Highlights_Media_Select, see [Highlight mashup parameter settings](https://www.alibabacloud.com/help/en/ims/use-cases/create-highlight-videos).
	//
	// This parameter is required.
	//
	// example:
	//
	// {
	//
	//   "MediaURL": "http://test-bucket.oss-cn-shanghai.aliyuncs.com/xxx_{index}.mp4",
	//
	//   "Count": 1,
	//
	//   "Width": 1080,
	//
	//   "Height": 1920
	//
	// }
	OutputConfig *string `json:"OutputConfig,omitempty" xml:"OutputConfig,omitempty"`
	// The user business and callback configurations. For more information about the structure, see [UserData configuration](~~357745#section-urj-v3f-0s1~~).
	//
	// example:
	//
	// {"NotifyAddress":"http://xx.xx.xxx"} or {"NotifyAddress":"https://xx.xx.xxx"} or {"NotifyAddress":"ice-callback-demo"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitSceneMediaSelectionJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitSceneMediaSelectionJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitSceneMediaSelectionJobRequest) GetEditingConfig() *string {
	return s.EditingConfig
}

func (s *SubmitSceneMediaSelectionJobRequest) GetInputConfig() *string {
	return s.InputConfig
}

func (s *SubmitSceneMediaSelectionJobRequest) GetJobType() *string {
	return s.JobType
}

func (s *SubmitSceneMediaSelectionJobRequest) GetOutputConfig() *string {
	return s.OutputConfig
}

func (s *SubmitSceneMediaSelectionJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitSceneMediaSelectionJobRequest) SetEditingConfig(v string) *SubmitSceneMediaSelectionJobRequest {
	s.EditingConfig = &v
	return s
}

func (s *SubmitSceneMediaSelectionJobRequest) SetInputConfig(v string) *SubmitSceneMediaSelectionJobRequest {
	s.InputConfig = &v
	return s
}

func (s *SubmitSceneMediaSelectionJobRequest) SetJobType(v string) *SubmitSceneMediaSelectionJobRequest {
	s.JobType = &v
	return s
}

func (s *SubmitSceneMediaSelectionJobRequest) SetOutputConfig(v string) *SubmitSceneMediaSelectionJobRequest {
	s.OutputConfig = &v
	return s
}

func (s *SubmitSceneMediaSelectionJobRequest) SetUserData(v string) *SubmitSceneMediaSelectionJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitSceneMediaSelectionJobRequest) Validate() error {
	return dara.Validate(s)
}
