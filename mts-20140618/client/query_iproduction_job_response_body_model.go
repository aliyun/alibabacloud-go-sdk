// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryIProductionJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetFunctionName(v string) *QueryIProductionJobResponseBody
	GetFunctionName() *string
	SetInput(v string) *QueryIProductionJobResponseBody
	GetInput() *string
	SetJobId(v string) *QueryIProductionJobResponseBody
	GetJobId() *string
	SetJobParams(v string) *QueryIProductionJobResponseBody
	GetJobParams() *string
	SetOutput(v string) *QueryIProductionJobResponseBody
	GetOutput() *string
	SetPipelineId(v string) *QueryIProductionJobResponseBody
	GetPipelineId() *string
	SetRequestId(v string) *QueryIProductionJobResponseBody
	GetRequestId() *string
	SetResult(v string) *QueryIProductionJobResponseBody
	GetResult() *string
	SetState(v string) *QueryIProductionJobResponseBody
	GetState() *string
	SetUserData(v string) *QueryIProductionJobResponseBody
	GetUserData() *string
}

type QueryIProductionJobResponseBody struct {
	// The algorithm name. Valid values:
	//
	// - **VideoH2V**: intelligent landscape-to-portrait.
	//
	// - **VideoDelogo**: video logo removal.
	//
	// - **Cover**: intelligent cover.
	//
	// - **VideoClip**: video synopsis.
	//
	// - **ImageH2V**: landscape-to-portrait.
	//
	// - **ImageDelogo**: image logo removal.
	//
	// - **CaptionExtraction**: caption extraction.
	//
	// - **VideoDetext**: video caption removal.
	//
	// - **VideoGreenScreenMatting**: image matting.
	//
	// - **MusicSegmentDetect**: chorus detection.
	//
	// - **AudioMixing**: audio mixing.
	//
	// - **AudioBeatDetection**: beat detection.
	//
	// - **ImageCartoonize**: 3D style and face stylization. To use the face stylization feature, contact the DingTalk account yuanzhigao1209.
	//
	// - **AudioQualityAssessment**: audio quality assessment.
	//
	//     > Audio quality assessment supports 16-bit quantized WAV audio files with mono or stereo channels and a sampling rate range of 8000 to 48000 Hz.
	//
	// example:
	//
	// ImageCartoonize
	FunctionName *string `json:"FunctionName,omitempty" xml:"FunctionName,omitempty"`
	// The OSS bucket of the input file.
	//
	// example:
	//
	// oss://example-****.oss-cn-hangzhou.aliyuncs.com/example.mp4
	Input *string `json:"Input,omitempty" xml:"Input,omitempty"`
	// The job ID.
	//
	// example:
	//
	// 88c6ca184c0e432bbf5b665e2a15****
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The algorithm job parameters.
	//
	// example:
	//
	// {mode:"gif"}
	JobParams *string `json:"JobParams,omitempty" xml:"JobParams,omitempty"`
	// The OSS bucket of the output file.
	//
	// example:
	//
	// oss://example-****.oss-cn-hangzhou.aliyuncs.com/iproduction/{source}-{timestamp}-{sequenceId}.srt
	Output *string `json:"Output,omitempty" xml:"Output,omitempty"`
	// The MPS queue ID.
	//
	// example:
	//
	// 39f8e0bc005e4f309379701645f4****
	PipelineId *string `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// D127C68E-F1A1-4CE5-A874-8FF724881A12
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The detailed information about the job result. For more information, see [Supplementary description of intelligent production operation parameters](https://help.aliyun.com/document_detail/352026.html).
	//
	// example:
	//
	// {"Code":"Success","Data":"{\"result\":[{\"file\":\"iproduction/test-result.jpg\"},{\"file\":\"iproduction/test-origin.jpg\"}]}","Message":"Successful."}
	Result *string `json:"Result,omitempty" xml:"Result,omitempty"`
	// The job status. Valid values:
	//
	// - Queuing: The job is queued.
	//
	// - Analysing: The job is being analyzed.
	//
	// - Fail: The job failed.
	//
	// - Success: The job succeeded.
	//
	// example:
	//
	// Success
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// The user business data.
	//
	// example:
	//
	// null
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s QueryIProductionJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryIProductionJobResponseBody) GoString() string {
	return s.String()
}

func (s *QueryIProductionJobResponseBody) GetFunctionName() *string {
	return s.FunctionName
}

func (s *QueryIProductionJobResponseBody) GetInput() *string {
	return s.Input
}

func (s *QueryIProductionJobResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *QueryIProductionJobResponseBody) GetJobParams() *string {
	return s.JobParams
}

func (s *QueryIProductionJobResponseBody) GetOutput() *string {
	return s.Output
}

func (s *QueryIProductionJobResponseBody) GetPipelineId() *string {
	return s.PipelineId
}

func (s *QueryIProductionJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryIProductionJobResponseBody) GetResult() *string {
	return s.Result
}

func (s *QueryIProductionJobResponseBody) GetState() *string {
	return s.State
}

func (s *QueryIProductionJobResponseBody) GetUserData() *string {
	return s.UserData
}

func (s *QueryIProductionJobResponseBody) SetFunctionName(v string) *QueryIProductionJobResponseBody {
	s.FunctionName = &v
	return s
}

func (s *QueryIProductionJobResponseBody) SetInput(v string) *QueryIProductionJobResponseBody {
	s.Input = &v
	return s
}

func (s *QueryIProductionJobResponseBody) SetJobId(v string) *QueryIProductionJobResponseBody {
	s.JobId = &v
	return s
}

func (s *QueryIProductionJobResponseBody) SetJobParams(v string) *QueryIProductionJobResponseBody {
	s.JobParams = &v
	return s
}

func (s *QueryIProductionJobResponseBody) SetOutput(v string) *QueryIProductionJobResponseBody {
	s.Output = &v
	return s
}

func (s *QueryIProductionJobResponseBody) SetPipelineId(v string) *QueryIProductionJobResponseBody {
	s.PipelineId = &v
	return s
}

func (s *QueryIProductionJobResponseBody) SetRequestId(v string) *QueryIProductionJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryIProductionJobResponseBody) SetResult(v string) *QueryIProductionJobResponseBody {
	s.Result = &v
	return s
}

func (s *QueryIProductionJobResponseBody) SetState(v string) *QueryIProductionJobResponseBody {
	s.State = &v
	return s
}

func (s *QueryIProductionJobResponseBody) SetUserData(v string) *QueryIProductionJobResponseBody {
	s.UserData = &v
	return s
}

func (s *QueryIProductionJobResponseBody) Validate() error {
	return dara.Validate(s)
}
