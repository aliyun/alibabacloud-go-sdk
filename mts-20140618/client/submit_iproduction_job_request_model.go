// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitIProductionJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFunctionName(v string) *SubmitIProductionJobRequest
	GetFunctionName() *string
	SetInput(v string) *SubmitIProductionJobRequest
	GetInput() *string
	SetJobParams(v string) *SubmitIProductionJobRequest
	GetJobParams() *string
	SetModelId(v string) *SubmitIProductionJobRequest
	GetModelId() *string
	SetNotifyUrl(v string) *SubmitIProductionJobRequest
	GetNotifyUrl() *string
	SetOutput(v string) *SubmitIProductionJobRequest
	GetOutput() *string
	SetOwnerAccount(v string) *SubmitIProductionJobRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *SubmitIProductionJobRequest
	GetOwnerId() *int64
	SetPipelineId(v string) *SubmitIProductionJobRequest
	GetPipelineId() *string
	SetResourceOwnerAccount(v string) *SubmitIProductionJobRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *SubmitIProductionJobRequest
	GetResourceOwnerId() *int64
	SetScheduleParams(v string) *SubmitIProductionJobRequest
	GetScheduleParams() *string
	SetUserData(v string) *SubmitIProductionJobRequest
	GetUserData() *string
}

type SubmitIProductionJobRequest struct {
	// The name of the algorithm. For the regions supported by each algorithm, see [Regions](https://help.aliyun.com/document_detail/43248.html). Valid values:
	//
	// - **VideoH2V**: intelligent landscape-to-portrait for video
	//
	// - **VideoDelogo**: video logo removal
	//
	// - **Cover**: intelligent cover
	//
	// - **VideoClip**: video synopsis
	//
	// - **ImageH2V**: intelligent landscape-to-portrait for image
	//
	// - **ImageDelogo**: image logo removal
	//
	// - **CaptionExtraction**: caption extraction (the algorithm takes the URL of the video to be processed as input and outputs the extracted caption file)
	//
	// - **VideoDetext**: video caption removal
	//
	// - **VideoGreenScreenMatting**: image matting (the algorithm takes the URL of the video to be matted and the URL of the replacement background image as input, and outputs the composited video)
	//
	// - **MusicSegmentDetect**: chorus detection (takes the URL of the audio or video to be processed as input, and outputs the start and end times of each detected chorus segment. If no chorus is detected, an empty result is returned)
	//
	// - **AudioMixing**: audio mixing
	//
	// - **AudioBeatDetection**: beat detection (takes the URL of the audio or video to be processed as input, and outputs the detected beat time list BeatList and downbeat time list DownBeatList)
	//
	// - **ImageCartoonize**: 3D style and face stylization (to use the face stylization feature, contact the DingTalk account yuanzhigao1209)
	//
	// - **AudioQualityAssessment**: audio quality assessment
	//
	// - **FaceBeauty**: video face beautification
	//
	// - **SpeechDenoise**: intelligent noise reduction
	//
	//
	//
	//     > Audio quality assessment supports 16-bit quantized WAV audio files, mono or stereo channels, and sampling rates ranging from 8000 to 48000 Hz.
	//
	// This parameter is required.
	//
	// example:
	//
	// ImageCartoonize
	FunctionName *string `json:"FunctionName,omitempty" xml:"FunctionName,omitempty"`
	// The OSS Bucket of the input file. Currently, only OSS paths are supported, and the region of the OSS bucket must be the same as the region of the current MPS service. You can obtain the path from the **MPS console*	- > **Media Management*	- > **Media Library*	- or by selecting the corresponding bucket in the OSS console.
	//
	// > Depending on the algorithm, Input may be required in certain scenarios. Specify this parameter based on your business requirements.
	//
	// example:
	//
	// oss://example-****.oss-cn-shanghai.aliyuncs.com/example.mp4
	Input *string `json:"Input,omitempty" xml:"Input,omitempty"`
	// The algorithm job parameters. This is a JSON object, and the content varies depending on the algorithm. For more information, see [Supplementary description of intelligent production operation parameters](https://help.aliyun.com/document_detail/352026.html).
	//
	// example:
	//
	// {"Model":"gif"}
	JobParams *string `json:"JobParams,omitempty" xml:"JobParams,omitempty"`
	// The algorithm model ID. If this parameter is left empty, the default model for the corresponding algorithm is used. In most cases, leave this parameter empty to use the default model.
	//
	// example:
	//
	// null
	ModelId *string `json:"ModelId,omitempty" xml:"ModelId,omitempty"`
	// The callback URL. Currently, only MNS MSMQ are supported. You can view the MSMQ path in the **MNS console*	- > **Queue List*	- > **Details**.
	//
	// example:
	//
	// mns://125340688170****.mns.cn-beijing.aliyuncs.com/queues/example-pipeline
	NotifyUrl *string `json:"NotifyUrl,omitempty" xml:"NotifyUrl,omitempty"`
	// The OSS Bucket of the output file. Currently, only OSS paths are supported. You can obtain the path from the **MPS console*	- > **Media Management*	- > **Media Library*	- or by selecting the corresponding bucket in the OSS console. The region of the OSS bucket must be the same as the region of the current MPS service.
	//
	// > The format is `oss://example-****.oss-cn-shanghai.aliyuncs.com/iproduction/{source}-{timestamp}-{sequenceId}.srt`, where `{source}`, `{timestamp}`, and `{sequenceId}` are placeholders that are populated with the input file name, UNIX timestamp, and sequence number, respectively. The placeholders are not mandatory. However, for algorithms that produce multiple outputs, such as intelligent cover, include the sequence number placeholder to ensure unique output file paths. The file extension is user-defined.
	//
	// example:
	//
	// oss://example-****.oss-cn-shanghai.aliyuncs.com/iproduction/{source}-{timestamp}-{sequenceId}.srt
	Output       *string `json:"Output,omitempty" xml:"Output,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The ID of the MPS queue. You can obtain the ID from the **MPS console*	- > **Global Settings*	- > **MPS Queue**. This parameter is used to determine the job callback queue and provide tenant isolation. If this parameter is not specified, the default MPS queue is used, which supports a maximum of 10 concurrent jobs and is not bound to message notifications.
	//
	// example:
	//
	// 39f8e0bc005e4f309379701645f4****
	PipelineId           *string `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The job scheduling parameters for configuring task scheduling. This parameter is optional. Leave it empty if not needed.
	//
	// example:
	//
	// null
	ScheduleParams *string `json:"ScheduleParams,omitempty" xml:"ScheduleParams,omitempty"`
	// The custom business data that is returned in the callback message to the callback URL. This parameter is optional. Leave it empty if not needed.
	//
	// example:
	//
	// {\"key\":\"value\"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitIProductionJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitIProductionJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitIProductionJobRequest) GetFunctionName() *string {
	return s.FunctionName
}

func (s *SubmitIProductionJobRequest) GetInput() *string {
	return s.Input
}

func (s *SubmitIProductionJobRequest) GetJobParams() *string {
	return s.JobParams
}

func (s *SubmitIProductionJobRequest) GetModelId() *string {
	return s.ModelId
}

func (s *SubmitIProductionJobRequest) GetNotifyUrl() *string {
	return s.NotifyUrl
}

func (s *SubmitIProductionJobRequest) GetOutput() *string {
	return s.Output
}

func (s *SubmitIProductionJobRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *SubmitIProductionJobRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *SubmitIProductionJobRequest) GetPipelineId() *string {
	return s.PipelineId
}

func (s *SubmitIProductionJobRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *SubmitIProductionJobRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *SubmitIProductionJobRequest) GetScheduleParams() *string {
	return s.ScheduleParams
}

func (s *SubmitIProductionJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitIProductionJobRequest) SetFunctionName(v string) *SubmitIProductionJobRequest {
	s.FunctionName = &v
	return s
}

func (s *SubmitIProductionJobRequest) SetInput(v string) *SubmitIProductionJobRequest {
	s.Input = &v
	return s
}

func (s *SubmitIProductionJobRequest) SetJobParams(v string) *SubmitIProductionJobRequest {
	s.JobParams = &v
	return s
}

func (s *SubmitIProductionJobRequest) SetModelId(v string) *SubmitIProductionJobRequest {
	s.ModelId = &v
	return s
}

func (s *SubmitIProductionJobRequest) SetNotifyUrl(v string) *SubmitIProductionJobRequest {
	s.NotifyUrl = &v
	return s
}

func (s *SubmitIProductionJobRequest) SetOutput(v string) *SubmitIProductionJobRequest {
	s.Output = &v
	return s
}

func (s *SubmitIProductionJobRequest) SetOwnerAccount(v string) *SubmitIProductionJobRequest {
	s.OwnerAccount = &v
	return s
}

func (s *SubmitIProductionJobRequest) SetOwnerId(v int64) *SubmitIProductionJobRequest {
	s.OwnerId = &v
	return s
}

func (s *SubmitIProductionJobRequest) SetPipelineId(v string) *SubmitIProductionJobRequest {
	s.PipelineId = &v
	return s
}

func (s *SubmitIProductionJobRequest) SetResourceOwnerAccount(v string) *SubmitIProductionJobRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *SubmitIProductionJobRequest) SetResourceOwnerId(v int64) *SubmitIProductionJobRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *SubmitIProductionJobRequest) SetScheduleParams(v string) *SubmitIProductionJobRequest {
	s.ScheduleParams = &v
	return s
}

func (s *SubmitIProductionJobRequest) SetUserData(v string) *SubmitIProductionJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitIProductionJobRequest) Validate() error {
	return dara.Validate(s)
}
