// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDynamicImageJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDynamicImageJob(v *GetDynamicImageJobResponseBodyDynamicImageJob) *GetDynamicImageJobResponseBody
	GetDynamicImageJob() *GetDynamicImageJobResponseBodyDynamicImageJob
	SetRequestId(v string) *GetDynamicImageJobResponseBody
	GetRequestId() *string
}

type GetDynamicImageJobResponseBody struct {
	// The dynamic image task information.
	DynamicImageJob *GetDynamicImageJobResponseBodyDynamicImageJob `json:"DynamicImageJob,omitempty" xml:"DynamicImageJob,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// ******36-3C1E-4417-BDB2-1E034F******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetDynamicImageJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDynamicImageJobResponseBody) GoString() string {
	return s.String()
}

func (s *GetDynamicImageJobResponseBody) GetDynamicImageJob() *GetDynamicImageJobResponseBodyDynamicImageJob {
	return s.DynamicImageJob
}

func (s *GetDynamicImageJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDynamicImageJobResponseBody) SetDynamicImageJob(v *GetDynamicImageJobResponseBodyDynamicImageJob) *GetDynamicImageJobResponseBody {
	s.DynamicImageJob = v
	return s
}

func (s *GetDynamicImageJobResponseBody) SetRequestId(v string) *GetDynamicImageJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDynamicImageJobResponseBody) Validate() error {
	if s.DynamicImageJob != nil {
		if err := s.DynamicImageJob.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDynamicImageJobResponseBodyDynamicImageJob struct {
	// The error code.
	//
	// example:
	//
	// ResourceNotFound
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The creation time. The time is in the ISO 8601 format and UTC, ending with Z.
	//
	// example:
	//
	// 2022-07-12T16:17:54Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The time when the task was completed. The time is in the ISO 8601 format and UTC, ending with Z.
	//
	// example:
	//
	// 2022-07-12T16:30:54Z
	FinishTime *string `json:"FinishTime,omitempty" xml:"FinishTime,omitempty"`
	// The input of the task.
	Input *GetDynamicImageJobResponseBodyDynamicImageJobInput `json:"Input,omitempty" xml:"Input,omitempty" type:"Struct"`
	// The ID of the task.
	//
	// example:
	//
	// ****d80e4e4044975745c14b****
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The error message.
	//
	// example:
	//
	// The specified resource for "CustomTemplate" could not be found.
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The last modification time. The time is in the ISO 8601 format and UTC, ending with Z.
	//
	// example:
	//
	// 2022-07-12T16:30:54Z
	ModifiedTime *string `json:"ModifiedTime,omitempty" xml:"ModifiedTime,omitempty"`
	// The name of the task.
	//
	// example:
	//
	// SampleJob
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The output of the task.
	Output *GetDynamicImageJobResponseBodyDynamicImageJobOutput `json:"Output,omitempty" xml:"Output,omitempty" type:"Struct"`
	// The URL of the output dynamic image.
	//
	// example:
	//
	// http://test-bucket.oss-cn-shanghai.aliyuncs.com/output.gif
	OutputUrl *string `json:"OutputUrl,omitempty" xml:"OutputUrl,omitempty"`
	// The ID of the pipeline.
	//
	// example:
	//
	// ****d80e4e4044975745c14b****
	PipelineId *string `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
	// The status of the task.
	//
	// example:
	//
	// Success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The time when the task was submitted. The time is in the ISO 8601 format and UTC, ending with Z.
	//
	// example:
	//
	// 2022-07-12T16:17:54Z
	SubmitTime *string `json:"SubmitTime,omitempty" xml:"SubmitTime,omitempty"`
	// The dynamic image template configuration.
	//
	// example:
	//
	// {"Format":"gif","Fps":5,"Height":1080,"Width":1920}
	TemplateConfig *string `json:"TemplateConfig,omitempty" xml:"TemplateConfig,omitempty"`
	// The ID of the template.
	//
	// example:
	//
	// ****d80e4e4044975745c14b****
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The trigger source of the request.
	//
	// example:
	//
	// API
	TriggerSource *string `json:"TriggerSource,omitempty" xml:"TriggerSource,omitempty"`
	// The custom user data.
	//
	// example:
	//
	// {"sampleParam": "sampleValue"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s GetDynamicImageJobResponseBodyDynamicImageJob) String() string {
	return dara.Prettify(s)
}

func (s GetDynamicImageJobResponseBodyDynamicImageJob) GoString() string {
	return s.String()
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) GetCode() *string {
	return s.Code
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) GetFinishTime() *string {
	return s.FinishTime
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) GetInput() *GetDynamicImageJobResponseBodyDynamicImageJobInput {
	return s.Input
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) GetJobId() *string {
	return s.JobId
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) GetMessage() *string {
	return s.Message
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) GetModifiedTime() *string {
	return s.ModifiedTime
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) GetName() *string {
	return s.Name
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) GetOutput() *GetDynamicImageJobResponseBodyDynamicImageJobOutput {
	return s.Output
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) GetOutputUrl() *string {
	return s.OutputUrl
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) GetPipelineId() *string {
	return s.PipelineId
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) GetStatus() *string {
	return s.Status
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) GetSubmitTime() *string {
	return s.SubmitTime
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) GetTemplateConfig() *string {
	return s.TemplateConfig
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) GetTemplateId() *string {
	return s.TemplateId
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) GetTriggerSource() *string {
	return s.TriggerSource
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) GetUserData() *string {
	return s.UserData
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) SetCode(v string) *GetDynamicImageJobResponseBodyDynamicImageJob {
	s.Code = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) SetCreateTime(v string) *GetDynamicImageJobResponseBodyDynamicImageJob {
	s.CreateTime = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) SetFinishTime(v string) *GetDynamicImageJobResponseBodyDynamicImageJob {
	s.FinishTime = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) SetInput(v *GetDynamicImageJobResponseBodyDynamicImageJobInput) *GetDynamicImageJobResponseBodyDynamicImageJob {
	s.Input = v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) SetJobId(v string) *GetDynamicImageJobResponseBodyDynamicImageJob {
	s.JobId = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) SetMessage(v string) *GetDynamicImageJobResponseBodyDynamicImageJob {
	s.Message = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) SetModifiedTime(v string) *GetDynamicImageJobResponseBodyDynamicImageJob {
	s.ModifiedTime = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) SetName(v string) *GetDynamicImageJobResponseBodyDynamicImageJob {
	s.Name = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) SetOutput(v *GetDynamicImageJobResponseBodyDynamicImageJobOutput) *GetDynamicImageJobResponseBodyDynamicImageJob {
	s.Output = v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) SetOutputUrl(v string) *GetDynamicImageJobResponseBodyDynamicImageJob {
	s.OutputUrl = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) SetPipelineId(v string) *GetDynamicImageJobResponseBodyDynamicImageJob {
	s.PipelineId = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) SetStatus(v string) *GetDynamicImageJobResponseBodyDynamicImageJob {
	s.Status = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) SetSubmitTime(v string) *GetDynamicImageJobResponseBodyDynamicImageJob {
	s.SubmitTime = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) SetTemplateConfig(v string) *GetDynamicImageJobResponseBodyDynamicImageJob {
	s.TemplateConfig = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) SetTemplateId(v string) *GetDynamicImageJobResponseBodyDynamicImageJob {
	s.TemplateId = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) SetTriggerSource(v string) *GetDynamicImageJobResponseBodyDynamicImageJob {
	s.TriggerSource = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) SetUserData(v string) *GetDynamicImageJobResponseBodyDynamicImageJob {
	s.UserData = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJob) Validate() error {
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
	return nil
}

type GetDynamicImageJobResponseBodyDynamicImageJobInput struct {
	// The input media. If Type is set to OSS, enter the URL of the OSS object. If Type is set to Media, enter the ID of the media asset.
	//
	// The URL of the OSS object must be in one of the following formats:
	//
	// - oss://bucket/object
	//
	// - http(s)://bucket.oss-[RegionId].aliyuncs.com/object
	//
	// In the formats, bucket is the name of the OSS bucket that resides in the same region as the current project, and object is the file path.
	//
	// example:
	//
	// oss://test-bucket/sample-input.mp4
	Media *string `json:"Media,omitempty" xml:"Media,omitempty"`
	// The OSS triplet.
	OssFile *GetDynamicImageJobResponseBodyDynamicImageJobInputOssFile `json:"OssFile,omitempty" xml:"OssFile,omitempty" type:"Struct"`
	// The input type. Valid values:
	//
	// - OSS: the URL of an OSS object.
	//
	// - Media: the ID of a media asset.
	//
	// example:
	//
	// OSS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetDynamicImageJobResponseBodyDynamicImageJobInput) String() string {
	return dara.Prettify(s)
}

func (s GetDynamicImageJobResponseBodyDynamicImageJobInput) GoString() string {
	return s.String()
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobInput) GetMedia() *string {
	return s.Media
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobInput) GetOssFile() *GetDynamicImageJobResponseBodyDynamicImageJobInputOssFile {
	return s.OssFile
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobInput) GetType() *string {
	return s.Type
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobInput) SetMedia(v string) *GetDynamicImageJobResponseBodyDynamicImageJobInput {
	s.Media = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobInput) SetOssFile(v *GetDynamicImageJobResponseBodyDynamicImageJobInputOssFile) *GetDynamicImageJobResponseBodyDynamicImageJobInput {
	s.OssFile = v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobInput) SetType(v string) *GetDynamicImageJobResponseBodyDynamicImageJobInput {
	s.Type = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobInput) Validate() error {
	if s.OssFile != nil {
		if err := s.OssFile.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDynamicImageJobResponseBodyDynamicImageJobInputOssFile struct {
	// OSS Bucket
	//
	// example:
	//
	// test-bucket
	Bucket *string `json:"Bucket,omitempty" xml:"Bucket,omitempty"`
	// OSS Location
	//
	// example:
	//
	// oss-cn-shanghai
	Location *string `json:"Location,omitempty" xml:"Location,omitempty"`
	// OSS Object
	//
	// example:
	//
	// sample-input.mp4
	Object *string `json:"Object,omitempty" xml:"Object,omitempty"`
}

func (s GetDynamicImageJobResponseBodyDynamicImageJobInputOssFile) String() string {
	return dara.Prettify(s)
}

func (s GetDynamicImageJobResponseBodyDynamicImageJobInputOssFile) GoString() string {
	return s.String()
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobInputOssFile) GetBucket() *string {
	return s.Bucket
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobInputOssFile) GetLocation() *string {
	return s.Location
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobInputOssFile) GetObject() *string {
	return s.Object
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobInputOssFile) SetBucket(v string) *GetDynamicImageJobResponseBodyDynamicImageJobInputOssFile {
	s.Bucket = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobInputOssFile) SetLocation(v string) *GetDynamicImageJobResponseBodyDynamicImageJobInputOssFile {
	s.Location = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobInputOssFile) SetObject(v string) *GetDynamicImageJobResponseBodyDynamicImageJobInputOssFile {
	s.Object = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobInputOssFile) Validate() error {
	return dara.Validate(s)
}

type GetDynamicImageJobResponseBodyDynamicImageJobOutput struct {
	// The output media. If Type is set to OSS, enter the URL of the OSS object. If Type is set to Media, enter the ID of the media asset.
	//
	// The URL of the OSS object must be in one of the following formats:
	//
	// - oss://bucket/object
	//
	// - http(s)://bucket.oss-[RegionId].aliyuncs.com/object
	//
	// In the formats, bucket is the name of the OSS bucket that resides in the same region as the current project, and object is the file path.
	//
	// example:
	//
	// ****d80e4e4044975745c14b****
	Media *string `json:"Media,omitempty" xml:"Media,omitempty"`
	// The OSS triplet.
	OssFile *GetDynamicImageJobResponseBodyDynamicImageJobOutputOssFile `json:"OssFile,omitempty" xml:"OssFile,omitempty" type:"Struct"`
	// The output type. Valid values:
	//
	// - OSS: the URL of an OSS object.
	//
	// - Media: the ID of a media asset.
	//
	// example:
	//
	// Media
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetDynamicImageJobResponseBodyDynamicImageJobOutput) String() string {
	return dara.Prettify(s)
}

func (s GetDynamicImageJobResponseBodyDynamicImageJobOutput) GoString() string {
	return s.String()
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobOutput) GetMedia() *string {
	return s.Media
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobOutput) GetOssFile() *GetDynamicImageJobResponseBodyDynamicImageJobOutputOssFile {
	return s.OssFile
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobOutput) GetType() *string {
	return s.Type
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobOutput) SetMedia(v string) *GetDynamicImageJobResponseBodyDynamicImageJobOutput {
	s.Media = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobOutput) SetOssFile(v *GetDynamicImageJobResponseBodyDynamicImageJobOutputOssFile) *GetDynamicImageJobResponseBodyDynamicImageJobOutput {
	s.OssFile = v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobOutput) SetType(v string) *GetDynamicImageJobResponseBodyDynamicImageJobOutput {
	s.Type = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobOutput) Validate() error {
	if s.OssFile != nil {
		if err := s.OssFile.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDynamicImageJobResponseBodyDynamicImageJobOutputOssFile struct {
	// OSS Bucket
	//
	// example:
	//
	// sample-bucket
	Bucket *string `json:"Bucket,omitempty" xml:"Bucket,omitempty"`
	// OSS Location
	//
	// example:
	//
	// oss-cn-shanghai
	Location *string `json:"Location,omitempty" xml:"Location,omitempty"`
	// OSS Object
	//
	// example:
	//
	// path/to/object
	Object *string `json:"Object,omitempty" xml:"Object,omitempty"`
}

func (s GetDynamicImageJobResponseBodyDynamicImageJobOutputOssFile) String() string {
	return dara.Prettify(s)
}

func (s GetDynamicImageJobResponseBodyDynamicImageJobOutputOssFile) GoString() string {
	return s.String()
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobOutputOssFile) GetBucket() *string {
	return s.Bucket
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobOutputOssFile) GetLocation() *string {
	return s.Location
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobOutputOssFile) GetObject() *string {
	return s.Object
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobOutputOssFile) SetBucket(v string) *GetDynamicImageJobResponseBodyDynamicImageJobOutputOssFile {
	s.Bucket = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobOutputOssFile) SetLocation(v string) *GetDynamicImageJobResponseBodyDynamicImageJobOutputOssFile {
	s.Location = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobOutputOssFile) SetObject(v string) *GetDynamicImageJobResponseBodyDynamicImageJobOutputOssFile {
	s.Object = &v
	return s
}

func (s *GetDynamicImageJobResponseBodyDynamicImageJobOutputOssFile) Validate() error {
	return dara.Validate(s)
}
