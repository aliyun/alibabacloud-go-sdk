// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryIProductionJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCreateTime(v string) *QueryIProductionJobResponseBody
	GetCreateTime() *string
	SetFinishTime(v string) *QueryIProductionJobResponseBody
	GetFinishTime() *string
	SetFunctionName(v string) *QueryIProductionJobResponseBody
	GetFunctionName() *string
	SetInput(v *QueryIProductionJobResponseBodyInput) *QueryIProductionJobResponseBody
	GetInput() *QueryIProductionJobResponseBodyInput
	SetJobId(v string) *QueryIProductionJobResponseBody
	GetJobId() *string
	SetJobParams(v string) *QueryIProductionJobResponseBody
	GetJobParams() *string
	SetName(v string) *QueryIProductionJobResponseBody
	GetName() *string
	SetOutput(v *QueryIProductionJobResponseBodyOutput) *QueryIProductionJobResponseBody
	GetOutput() *QueryIProductionJobResponseBodyOutput
	SetOutputFiles(v []*string) *QueryIProductionJobResponseBody
	GetOutputFiles() []*string
	SetOutputMediaIds(v []*string) *QueryIProductionJobResponseBody
	GetOutputMediaIds() []*string
	SetOutputUrls(v []*string) *QueryIProductionJobResponseBody
	GetOutputUrls() []*string
	SetRequestId(v string) *QueryIProductionJobResponseBody
	GetRequestId() *string
	SetResult(v string) *QueryIProductionJobResponseBody
	GetResult() *string
	SetScheduleConfig(v *QueryIProductionJobResponseBodyScheduleConfig) *QueryIProductionJobResponseBody
	GetScheduleConfig() *QueryIProductionJobResponseBodyScheduleConfig
	SetStatus(v string) *QueryIProductionJobResponseBody
	GetStatus() *string
	SetTemplateId(v string) *QueryIProductionJobResponseBody
	GetTemplateId() *string
	SetUserData(v string) *QueryIProductionJobResponseBody
	GetUserData() *string
}

type QueryIProductionJobResponseBody struct {
	// The creation time in GMT.
	//
	// example:
	//
	// 2022-07-07T07:16:11Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The completion time in GMT.
	//
	// example:
	//
	// 2021-11-26T14:50:25Z
	FinishTime *string `json:"FinishTime,omitempty" xml:"FinishTime,omitempty"`
	// The name of the algorithm feature to use. Valid values:
	//
	// - **Cover**: Intelligent cover
	//
	// - **VideoClip**: Video synopsis
	//
	// - **VideoDelogo**: Video icon removal
	//
	// - **VideoDetext**: Video subtitle removal
	//
	// - **CaptionExtraction**: Subtitle fetch
	//
	// - **VideoGreenScreenMatting**: Image matting
	//
	// - **FaceBeauty**: Video face beautification
	//
	// - **VideoH2V**: Video landscape-to-portrait conversion
	//
	// - **MusicSegmentDetect**: Chorus detection
	//
	// - **AudioBeatDetection**: Beat detection
	//
	// - **AudioQualityAssessment**: Audio quality assessment
	//
	// - **SpeechDenoise**: Speech noise reduction
	//
	// - **AudioMixing**: Audio mixing
	//
	// - **MusicDemix**: Vocal and accompaniment separation
	//
	// example:
	//
	// Cover
	FunctionName *string `json:"FunctionName,omitempty" xml:"FunctionName,omitempty"`
	// The input media.
	Input *QueryIProductionJobResponseBodyInput `json:"Input,omitempty" xml:"Input,omitempty" type:"Struct"`
	// The job ID.
	//
	// example:
	//
	// ****20b48fb04483915d4f2cd8ac****
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The algorithm job parameters. This is a JSON object. The parameters vary based on the algorithm.
	//
	// example:
	//
	// {"Model":"gif"}
	JobParams *string `json:"JobParams,omitempty" xml:"JobParams,omitempty"`
	// The job name.
	//
	// example:
	//
	// Test task
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The output media.
	Output *QueryIProductionJobResponseBodyOutput `json:"Output,omitempty" xml:"Output,omitempty" type:"Struct"`
	// The output file array.
	OutputFiles []*string `json:"OutputFiles,omitempty" xml:"OutputFiles,omitempty" type:"Repeated"`
	// The list of media asset IDs output by the job.
	OutputMediaIds []*string `json:"OutputMediaIds,omitempty" xml:"OutputMediaIds,omitempty" type:"Repeated"`
	// The output file URL array.
	OutputUrls []*string `json:"OutputUrls,omitempty" xml:"OutputUrls,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// 01A0E5D1-4B3C-599D-8017-2DA186EA1053
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The result information output by the algorithm. The output varies based on FunctionName and is in JSON format. For more information, see the following sections.
	//
	// example:
	//
	// {}
	Result *string `json:"Result,omitempty" xml:"Result,omitempty"`
	// The job configuration information.
	ScheduleConfig *QueryIProductionJobResponseBodyScheduleConfig `json:"ScheduleConfig,omitempty" xml:"ScheduleConfig,omitempty" type:"Struct"`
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
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The template ID.
	//
	// example:
	//
	// ****96e8864746a0b6f3****
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The user-defined data. This data is returned as-is when the result is retrieved.
	//
	// example:
	//
	// {"test":1}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s QueryIProductionJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryIProductionJobResponseBody) GoString() string {
	return s.String()
}

func (s *QueryIProductionJobResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *QueryIProductionJobResponseBody) GetFinishTime() *string {
	return s.FinishTime
}

func (s *QueryIProductionJobResponseBody) GetFunctionName() *string {
	return s.FunctionName
}

func (s *QueryIProductionJobResponseBody) GetInput() *QueryIProductionJobResponseBodyInput {
	return s.Input
}

func (s *QueryIProductionJobResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *QueryIProductionJobResponseBody) GetJobParams() *string {
	return s.JobParams
}

func (s *QueryIProductionJobResponseBody) GetName() *string {
	return s.Name
}

func (s *QueryIProductionJobResponseBody) GetOutput() *QueryIProductionJobResponseBodyOutput {
	return s.Output
}

func (s *QueryIProductionJobResponseBody) GetOutputFiles() []*string {
	return s.OutputFiles
}

func (s *QueryIProductionJobResponseBody) GetOutputMediaIds() []*string {
	return s.OutputMediaIds
}

func (s *QueryIProductionJobResponseBody) GetOutputUrls() []*string {
	return s.OutputUrls
}

func (s *QueryIProductionJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryIProductionJobResponseBody) GetResult() *string {
	return s.Result
}

func (s *QueryIProductionJobResponseBody) GetScheduleConfig() *QueryIProductionJobResponseBodyScheduleConfig {
	return s.ScheduleConfig
}

func (s *QueryIProductionJobResponseBody) GetStatus() *string {
	return s.Status
}

func (s *QueryIProductionJobResponseBody) GetTemplateId() *string {
	return s.TemplateId
}

func (s *QueryIProductionJobResponseBody) GetUserData() *string {
	return s.UserData
}

func (s *QueryIProductionJobResponseBody) SetCreateTime(v string) *QueryIProductionJobResponseBody {
	s.CreateTime = &v
	return s
}

func (s *QueryIProductionJobResponseBody) SetFinishTime(v string) *QueryIProductionJobResponseBody {
	s.FinishTime = &v
	return s
}

func (s *QueryIProductionJobResponseBody) SetFunctionName(v string) *QueryIProductionJobResponseBody {
	s.FunctionName = &v
	return s
}

func (s *QueryIProductionJobResponseBody) SetInput(v *QueryIProductionJobResponseBodyInput) *QueryIProductionJobResponseBody {
	s.Input = v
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

func (s *QueryIProductionJobResponseBody) SetName(v string) *QueryIProductionJobResponseBody {
	s.Name = &v
	return s
}

func (s *QueryIProductionJobResponseBody) SetOutput(v *QueryIProductionJobResponseBodyOutput) *QueryIProductionJobResponseBody {
	s.Output = v
	return s
}

func (s *QueryIProductionJobResponseBody) SetOutputFiles(v []*string) *QueryIProductionJobResponseBody {
	s.OutputFiles = v
	return s
}

func (s *QueryIProductionJobResponseBody) SetOutputMediaIds(v []*string) *QueryIProductionJobResponseBody {
	s.OutputMediaIds = v
	return s
}

func (s *QueryIProductionJobResponseBody) SetOutputUrls(v []*string) *QueryIProductionJobResponseBody {
	s.OutputUrls = v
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

func (s *QueryIProductionJobResponseBody) SetScheduleConfig(v *QueryIProductionJobResponseBodyScheduleConfig) *QueryIProductionJobResponseBody {
	s.ScheduleConfig = v
	return s
}

func (s *QueryIProductionJobResponseBody) SetStatus(v string) *QueryIProductionJobResponseBody {
	s.Status = &v
	return s
}

func (s *QueryIProductionJobResponseBody) SetTemplateId(v string) *QueryIProductionJobResponseBody {
	s.TemplateId = &v
	return s
}

func (s *QueryIProductionJobResponseBody) SetUserData(v string) *QueryIProductionJobResponseBody {
	s.UserData = &v
	return s
}

func (s *QueryIProductionJobResponseBody) Validate() error {
	if s.Input != nil {
		if err := s.Input.Validate(); err != nil {
			return err
		}
	}
	if s.Output != nil {
		if err := s.Output.Validate(); err != nil {
			return err
		}
	}
	if s.ScheduleConfig != nil {
		if err := s.ScheduleConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryIProductionJobResponseBodyInput struct {
	// The input media. If Type is set to OSS, enter the OSS URL. If Type is set to Media, enter the media asset ID.
	//
	// The OSS URL must be in one of the following formats:
	//
	// - oss://bucket/object
	//
	// - http(s)://bucket.oss-[RegionId].aliyuncs.com/object
	//
	// where bucket is the name of the OSS bucket that resides in the same region as the current project, and object is the file path.
	//
	// example:
	//
	// oss://bucket/object
	Media *string `json:"Media,omitempty" xml:"Media,omitempty"`
	// The input type. Valid values:
	//
	// - OSS: OSS file URL.
	//
	// - Media: media asset ID.
	//
	// example:
	//
	// OSS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s QueryIProductionJobResponseBodyInput) String() string {
	return dara.Prettify(s)
}

func (s QueryIProductionJobResponseBodyInput) GoString() string {
	return s.String()
}

func (s *QueryIProductionJobResponseBodyInput) GetMedia() *string {
	return s.Media
}

func (s *QueryIProductionJobResponseBodyInput) GetType() *string {
	return s.Type
}

func (s *QueryIProductionJobResponseBodyInput) SetMedia(v string) *QueryIProductionJobResponseBodyInput {
	s.Media = &v
	return s
}

func (s *QueryIProductionJobResponseBodyInput) SetType(v string) *QueryIProductionJobResponseBodyInput {
	s.Type = &v
	return s
}

func (s *QueryIProductionJobResponseBodyInput) Validate() error {
	return dara.Validate(s)
}

type QueryIProductionJobResponseBodyOutput struct {
	// The business to which the media asset belongs.
	//
	// example:
	//
	// IMS
	Biz *string `json:"Biz,omitempty" xml:"Biz,omitempty"`
	// The output media. If Type is set to OSS, the OSS URL is returned. If Type is set to Media, the specified media asset ID or a newly generated media asset ID is returned.
	//
	// The OSS URL must be in one of the following formats:
	//
	// - oss://bucket/object
	//
	// - http(s)://bucket.oss-[RegionId].aliyuncs.com/object
	//
	// where bucket is the name of the OSS bucket that resides in the same region as the current project, and object is the file path.
	//
	// example:
	//
	// oss://bucket/object
	Media *string `json:"Media,omitempty" xml:"Media,omitempty"`
	// The OSS URL of the specified output file when Type is set to Media.
	//
	// example:
	//
	// http(s)://bucket.oss-[RegionId].aliyuncs.com/object
	OutputUrl *string `json:"OutputUrl,omitempty" xml:"OutputUrl,omitempty"`
	// The media type. Valid values:
	//
	// - OSS: OSS path.
	//
	// - Media: media asset ID.
	//
	// example:
	//
	// OSS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s QueryIProductionJobResponseBodyOutput) String() string {
	return dara.Prettify(s)
}

func (s QueryIProductionJobResponseBodyOutput) GoString() string {
	return s.String()
}

func (s *QueryIProductionJobResponseBodyOutput) GetBiz() *string {
	return s.Biz
}

func (s *QueryIProductionJobResponseBodyOutput) GetMedia() *string {
	return s.Media
}

func (s *QueryIProductionJobResponseBodyOutput) GetOutputUrl() *string {
	return s.OutputUrl
}

func (s *QueryIProductionJobResponseBodyOutput) GetType() *string {
	return s.Type
}

func (s *QueryIProductionJobResponseBodyOutput) SetBiz(v string) *QueryIProductionJobResponseBodyOutput {
	s.Biz = &v
	return s
}

func (s *QueryIProductionJobResponseBodyOutput) SetMedia(v string) *QueryIProductionJobResponseBodyOutput {
	s.Media = &v
	return s
}

func (s *QueryIProductionJobResponseBodyOutput) SetOutputUrl(v string) *QueryIProductionJobResponseBodyOutput {
	s.OutputUrl = &v
	return s
}

func (s *QueryIProductionJobResponseBodyOutput) SetType(v string) *QueryIProductionJobResponseBodyOutput {
	s.Type = &v
	return s
}

func (s *QueryIProductionJobResponseBodyOutput) Validate() error {
	return dara.Validate(s)
}

type QueryIProductionJobResponseBodyScheduleConfig struct {
	// The pipeline ID.
	//
	// example:
	//
	// a54fdc9c9aab413caef0d1150f565e86
	PipelineId *string `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
	// The priority of the job in its corresponding pipeline.
	//
	// - Highest priority: 10.
	//
	// - Default value: **6**.
	//
	// example:
	//
	// 6
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
}

func (s QueryIProductionJobResponseBodyScheduleConfig) String() string {
	return dara.Prettify(s)
}

func (s QueryIProductionJobResponseBodyScheduleConfig) GoString() string {
	return s.String()
}

func (s *QueryIProductionJobResponseBodyScheduleConfig) GetPipelineId() *string {
	return s.PipelineId
}

func (s *QueryIProductionJobResponseBodyScheduleConfig) GetPriority() *int32 {
	return s.Priority
}

func (s *QueryIProductionJobResponseBodyScheduleConfig) SetPipelineId(v string) *QueryIProductionJobResponseBodyScheduleConfig {
	s.PipelineId = &v
	return s
}

func (s *QueryIProductionJobResponseBodyScheduleConfig) SetPriority(v int32) *QueryIProductionJobResponseBodyScheduleConfig {
	s.Priority = &v
	return s
}

func (s *QueryIProductionJobResponseBodyScheduleConfig) Validate() error {
	return dara.Validate(s)
}
