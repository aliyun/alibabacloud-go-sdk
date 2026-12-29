// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitMontageJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfig(v string) *SubmitMontageJobRequest
	GetConfig() *string
	SetInput(v string) *SubmitMontageJobRequest
	GetInput() *string
	SetProjectId(v string) *SubmitMontageJobRequest
	GetProjectId() *string
}

type SubmitMontageJobRequest struct {
	// Required. Pass a JSON string. To use the default configuration, specify `{}`.
	//
	// - DurationTarget specifies the target duration in seconds. Valid values: 1.5 to 600. AspectRatio specifies the aspect ratio. Valid values: `9:16` (default), `16:9`, or `1:1`.
	//
	// - Voiceover configures the voiceover settings. SubtitleEnabled specifies whether to enable voiceover subtitles. PreserveOriginalAudio specifies whether to preserve the original audio of the source materials. By default, voiceover is enabled, while automatic subtitles and original audio preservation are disabled.
	//
	// - OutputMediaConfig specifies the width, height, and frame rate. AutoRepair configures the automatic repair settings.
	//
	// - Shots, Supplement, and Assemble configure the storyboard, supplementary materials, and editing, respectively. To retrieve only the timeline, specify `{"Assemble":{"RenderEnabled":false}}`. For reference editing, use ReferenceEditing.
	//
	// For the default values, conditions, and examples of each subfield, refer to the operation description.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"DurationTarget":30,"AspectRatio":"9:16","Voiceover":{"VoiceId":"long****yue"},"SubtitleEnabled":false}
	Config *string `json:"Config,omitempty" xml:"Config,omitempty"`
	// Required. A JSON string that contains at least `Media` and `Prompt`.
	//
	// - `Media` is an array of 1 to 50 media assets. For each asset, specify `MediaId` or `MediaUrl`. You cannot specify both. If you specify a URL, you must set `Type` to `video` or `image`. You can use `Description` to describe the asset.
	//
	// - `Prompt` specifies the editing requirements and must be 1 to 20,000 characters in length. You must specify this parameter even if a voiceover script is provided.
	//
	// - `CreativeScript` specifies the voiceover script. If you specify this parameter, only one storyboard is generated.
	//
	// - You can use `Products` to provide products and selling points, use `StructureDescription` to describe the narrative structure, and use `ReferenceMedia` to specify an independent reference video.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"Media":[{"MediaId":"4a5f****e297","Type":"video"},{"MediaId":"c196****80fa","Type":"video"}],"Prompt":"Edit a hoodie showcase video. First show the upper-body fit, then show the fabric and cuff details, and add a Chinese voiceover."}
	Input *string `json:"Input,omitempty" xml:"Input,omitempty"`
	// Optional. The ID of an existing editing project. The ID must be 1 to 64 characters in length. You can omit this parameter for the first use. The system automatically creates a project and returns the ProjectId. To query the task progress, use the returned JobId.
	//
	// example:
	//
	// 6f2d****42aa
	ProjectId *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s SubmitMontageJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitMontageJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitMontageJobRequest) GetConfig() *string {
	return s.Config
}

func (s *SubmitMontageJobRequest) GetInput() *string {
	return s.Input
}

func (s *SubmitMontageJobRequest) GetProjectId() *string {
	return s.ProjectId
}

func (s *SubmitMontageJobRequest) SetConfig(v string) *SubmitMontageJobRequest {
	s.Config = &v
	return s
}

func (s *SubmitMontageJobRequest) SetInput(v string) *SubmitMontageJobRequest {
	s.Input = &v
	return s
}

func (s *SubmitMontageJobRequest) SetProjectId(v string) *SubmitMontageJobRequest {
	s.ProjectId = &v
	return s
}

func (s *SubmitMontageJobRequest) Validate() error {
	return dara.Validate(s)
}
