// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitVideoGenerationJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAspectRatio(v string) *SubmitVideoGenerationJobRequest
	GetAspectRatio() *string
	SetClientToken(v string) *SubmitVideoGenerationJobRequest
	GetClientToken() *string
	SetDuration(v string) *SubmitVideoGenerationJobRequest
	GetDuration() *string
	SetInput(v string) *SubmitVideoGenerationJobRequest
	GetInput() *string
	SetJobParameters(v string) *SubmitVideoGenerationJobRequest
	GetJobParameters() *string
	SetJobType(v string) *SubmitVideoGenerationJobRequest
	GetJobType() *string
	SetMediaProcessing(v string) *SubmitVideoGenerationJobRequest
	GetMediaProcessing() *string
	SetModel(v string) *SubmitVideoGenerationJobRequest
	GetModel() *string
	SetN(v int32) *SubmitVideoGenerationJobRequest
	GetN() *int32
	SetOutput(v string) *SubmitVideoGenerationJobRequest
	GetOutput() *string
	SetResolution(v string) *SubmitVideoGenerationJobRequest
	GetResolution() *string
	SetScene(v string) *SubmitVideoGenerationJobRequest
	GetScene() *string
	SetUserData(v string) *SubmitVideoGenerationJobRequest
	GetUserData() *string
}

type SubmitVideoGenerationJobRequest struct {
	// The aspect ratio. Valid values: 16:9 (default), 9:16, 4:3, 3:4, 1:1, 21:9, and adaptive. For Wonder-Select-*, adaptive is available only for video_edit and video_extend.
	//
	// example:
	//
	// 9:16
	AspectRatio *string `json:"AspectRatio,omitempty" xml:"AspectRatio,omitempty"`
	// The idempotency parameter. A unique, case-sensitive, 32-character random string. This parameter ensures that the request is completed only once, preventing duplicate operations caused by multiple retries.
	//
	// example:
	//
	// ****3e761e9d11edba640c42a1b7****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The output duration. Valid values: 4 to 15 seconds. Default value: 5s.
	//
	// - For the video_edit type, only -1 (adaptive) can be specified.
	//
	// - For Wonder-Ultra-	- models, the supported duration is 4 to 30 seconds.
	//
	// - For Wonder-Select-	- models, the supported duration is 2 to 45 seconds.
	//
	// example:
	//
	// 5
	Duration *string `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The task input. Required. A JSON string that contains the following fields:
	//
	// - Prompt: String. Required. The prompt. For the Wonder-Select series, this field is required only for text-to-video and is optional for other job types.
	//
	// - Medias: The media list.
	//
	//   - When JobType is set to image_to_video, this field is required and only one media file is needed.
	//
	//   - When JobType is set to first_last_frame, this field is required and exactly two media files are needed.
	//
	//   - When JobType is set to last_frame, this field is required and only one media file is needed.
	//
	//   - When JobType is set to reference_to_video, this field is required. The maximum number of media files is 9 (up to 15 for Wonder-Pro and Wonder-Standard, up to 50 for Wonder-Ultra, up to 20 for Wonder-Ultra-Flash, and at least 1 for Wonder-Select-	- with up to 50 images, 10 videos, and 10 audio files. The duration of a single video must be between 2 and 45 seconds).
	//
	// > The Media structure contains the following fields: Type, the media type. String. Valid values: `image`, `video`, and `audio`. URL, the media download URL. String. MediaId, the media asset ID. String.
	//
	// >
	//
	// example:
	//
	// {"Prompt":"Image 1 is on the basketball court, using Image 2 to perform a slam dunk","Medias":[{"Type":"image","Url":"https://xxx/xxx.jpg"},{"Type":"image","Url":"https://xxx/xxx.jpg"}]}
	Input *string `json:"Input,omitempty" xml:"Input,omitempty"`
	// The job feature parameters. A JSON string that contains the following fields:
	//
	// - EnableAudio: Boolean. Optional. Specifies whether to output audio. Valid values: true (yes) and false (no).
	//
	// - Watermark: Boolean. Optional. Specifies whether to include a watermark. Valid values: true (includes an "AI-generated" watermark in the bottom right corner of the video) and false (no watermark).
	//
	// - OutputFormat: String. Optional. Valid values: mov and mp4. Valid only for Wonder-Ultra-	- and Wonder-Select-*.
	//
	// - ReturnLastFrame: Boolean. Optional. Specifies whether to return the last frame. Valid values: true (yes) and false (no). Valid only for the Wonder series.
	//
	// example:
	//
	// {}
	JobParameters *string `json:"JobParameters,omitempty" xml:"JobParameters,omitempty"`
	// The job type. Required. Valid values:
	//
	// - text_to_video: text-to-video
	//
	// - image_to_video: image-to-video
	//
	// - first_last_frame: first and last frame-to-video
	//
	// - reference_to_video: reference-to-video
	//
	// - video_extend: video extension (valid only for Wonder-Ultra-	- and Wonder-Select-*)
	//
	// - video_edit: video editing (valid only for Wonder-Ultra-	- and Wonder-Select-*)
	//
	// - last_frame: last frame-to-video (valid only for Wonder-Select-*)
	//
	// - auto: all-purpose reference model (valid only for Wonder-Select-*)
	//
	// example:
	//
	// text_to_video
	JobType *string `json:"JobType,omitempty" xml:"JobType,omitempty"`
	// The media processing configuration. A JSON string that contains the following fields:
	//
	// - EnableSubtitleRemoval: Boolean. Specifies whether to remove subtitles. Valid values: true (yes) and false (no, default).
	//
	// - EnableAudioRemoval: Array. Specifies whether to remove unexpected audio effects. Valid values: empty or `[]` (no processing), `["bgm"]` (remove background music), and `["sfx"]` (remove sound effects).
	//
	// - EnableVideoEnhanced: Boolean. Specifies whether to enable image enhancement. Valid values: true (yes) and false (no, default). Valid only for Wonder-Select-*.
	//
	// example:
	//
	// {"EnableSubtitleRemoval":true}
	MediaProcessing *string `json:"MediaProcessing,omitempty" xml:"MediaProcessing,omitempty"`
	// The model name. Required. Valid values:
	//
	// - Wonder-Ultra
	//
	// - Wonder-Ultra-Flash
	//
	// - Wonder-Pro
	//
	// - Wonder-Standard
	//
	// - Wonder-Select-Standard
	//
	// - Wonder-Select-Prime
	//
	// example:
	//
	// Wonder-Ultra
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The number of outputs. Valid values: 1 to 4. Default value: 1.
	//
	// example:
	//
	// 1
	N *int32 `json:"N,omitempty" xml:"N,omitempty"`
	// The output configuration JSON string. OssUri is the optional customer OSS output directory. If not specified, a signed URL for the service-generated artifact is returned.
	//
	// example:
	//
	// {"OssUri":"oss://example-bucket/video-translation/output/"}
	Output *string `json:"Output,omitempty" xml:"Output,omitempty"`
	// The resolution. Valid values:
	//
	// - 1080P
	//
	// - 720P (default)
	//
	// - 480P
	//
	// example:
	//
	// 720P
	Resolution *string `json:"Resolution,omitempty" xml:"Resolution,omitempty"`
	// The scene type. Enumerated type. Currently, only `general` is supported.
	//
	// example:
	//
	// general
	Scene *string `json:"Scene,omitempty" xml:"Scene,omitempty"`
	// The user-defined parameters. A JSON string that is returned as-is in the callback result. The system reserved field NotifyAddress specifies the callback URL. The system calls back this URL after the task is completed.
	//
	// example:
	//
	// {"NotifyAddress": "http://xxx.callback.url"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitVideoGenerationJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoGenerationJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitVideoGenerationJobRequest) GetAspectRatio() *string {
	return s.AspectRatio
}

func (s *SubmitVideoGenerationJobRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *SubmitVideoGenerationJobRequest) GetDuration() *string {
	return s.Duration
}

func (s *SubmitVideoGenerationJobRequest) GetInput() *string {
	return s.Input
}

func (s *SubmitVideoGenerationJobRequest) GetJobParameters() *string {
	return s.JobParameters
}

func (s *SubmitVideoGenerationJobRequest) GetJobType() *string {
	return s.JobType
}

func (s *SubmitVideoGenerationJobRequest) GetMediaProcessing() *string {
	return s.MediaProcessing
}

func (s *SubmitVideoGenerationJobRequest) GetModel() *string {
	return s.Model
}

func (s *SubmitVideoGenerationJobRequest) GetN() *int32 {
	return s.N
}

func (s *SubmitVideoGenerationJobRequest) GetOutput() *string {
	return s.Output
}

func (s *SubmitVideoGenerationJobRequest) GetResolution() *string {
	return s.Resolution
}

func (s *SubmitVideoGenerationJobRequest) GetScene() *string {
	return s.Scene
}

func (s *SubmitVideoGenerationJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitVideoGenerationJobRequest) SetAspectRatio(v string) *SubmitVideoGenerationJobRequest {
	s.AspectRatio = &v
	return s
}

func (s *SubmitVideoGenerationJobRequest) SetClientToken(v string) *SubmitVideoGenerationJobRequest {
	s.ClientToken = &v
	return s
}

func (s *SubmitVideoGenerationJobRequest) SetDuration(v string) *SubmitVideoGenerationJobRequest {
	s.Duration = &v
	return s
}

func (s *SubmitVideoGenerationJobRequest) SetInput(v string) *SubmitVideoGenerationJobRequest {
	s.Input = &v
	return s
}

func (s *SubmitVideoGenerationJobRequest) SetJobParameters(v string) *SubmitVideoGenerationJobRequest {
	s.JobParameters = &v
	return s
}

func (s *SubmitVideoGenerationJobRequest) SetJobType(v string) *SubmitVideoGenerationJobRequest {
	s.JobType = &v
	return s
}

func (s *SubmitVideoGenerationJobRequest) SetMediaProcessing(v string) *SubmitVideoGenerationJobRequest {
	s.MediaProcessing = &v
	return s
}

func (s *SubmitVideoGenerationJobRequest) SetModel(v string) *SubmitVideoGenerationJobRequest {
	s.Model = &v
	return s
}

func (s *SubmitVideoGenerationJobRequest) SetN(v int32) *SubmitVideoGenerationJobRequest {
	s.N = &v
	return s
}

func (s *SubmitVideoGenerationJobRequest) SetOutput(v string) *SubmitVideoGenerationJobRequest {
	s.Output = &v
	return s
}

func (s *SubmitVideoGenerationJobRequest) SetResolution(v string) *SubmitVideoGenerationJobRequest {
	s.Resolution = &v
	return s
}

func (s *SubmitVideoGenerationJobRequest) SetScene(v string) *SubmitVideoGenerationJobRequest {
	s.Scene = &v
	return s
}

func (s *SubmitVideoGenerationJobRequest) SetUserData(v string) *SubmitVideoGenerationJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitVideoGenerationJobRequest) Validate() error {
	return dara.Validate(s)
}
