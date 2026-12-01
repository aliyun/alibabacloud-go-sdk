// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMediaConvertJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJob(v *GetMediaConvertJobResponseBodyJob) *GetMediaConvertJobResponseBody
	GetJob() *GetMediaConvertJobResponseBodyJob
	SetRequestId(v string) *GetMediaConvertJobResponseBody
	GetRequestId() *string
}

type GetMediaConvertJobResponseBody struct {
	// The media transcoding job.
	Job *GetMediaConvertJobResponseBodyJob `json:"Job,omitempty" xml:"Job,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 4BAEA8E8-1C16-5CD3-AC50-CCBA81A53402
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetMediaConvertJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMediaConvertJobResponseBody) GoString() string {
	return s.String()
}

func (s *GetMediaConvertJobResponseBody) GetJob() *GetMediaConvertJobResponseBodyJob {
	return s.Job
}

func (s *GetMediaConvertJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMediaConvertJobResponseBody) SetJob(v *GetMediaConvertJobResponseBodyJob) *GetMediaConvertJobResponseBody {
	s.Job = v
	return s
}

func (s *GetMediaConvertJobResponseBody) SetRequestId(v string) *GetMediaConvertJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMediaConvertJobResponseBody) Validate() error {
	if s.Job != nil {
		if err := s.Job.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMediaConvertJobResponseBodyJob struct {
	// The idempotency parameter for the media transcoding job creation request.
	//
	// example:
	//
	// 780018cb-55ba-466d-8acc-946c0c319a0e
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The media transcoding failure code.
	//
	// example:
	//
	// InvalidParameter.ResourceContentBad
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The configuration of the media transcoding job.
	Config *GetMediaConvertJobResponseBodyJobConfig `json:"Config,omitempty" xml:"Config,omitempty" type:"Struct"`
	// The creation time of the job, in the yyyy-MM-ddTHH:mm:ssZ format (UTC).
	//
	// example:
	//
	// 2024-12-07T13:01:07Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The completion time of the job, in the yyyy-MM-ddTHH:mm:ssZ format (UTC).
	//
	// example:
	//
	// 2024-12-07T13:01:07Z
	FinishTime *string `json:"FinishTime,omitempty" xml:"FinishTime,omitempty"`
	// The ID of the media transcoding job, which is a 32-character string.
	//
	// example:
	//
	// ******4579b5e748b99a27f6d6******
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The detailed information about the media transcoding failure.
	//
	// example:
	//
	// The resource operated InputFile is bad
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The list of media transcoding output result details, which correspond to the execution results of the transcoding output list in the transcoding configuration.
	OutputDetails []*MediaConvertOutputDetail `json:"OutputDetails,omitempty" xml:"OutputDetails,omitempty" type:"Repeated"`
	// The list of media transcoding output group results, which correspond to the execution results of the transcoding output group list in the transcoding configuration.
	OutputGroupDetails []*MediaConvertOutputGroupDetail `json:"OutputGroupDetails,omitempty" xml:"OutputGroupDetails,omitempty" type:"Repeated"`
	// The completion percentage of the job.
	//
	// example:
	//
	// 0
	Percent *int32 `json:"Percent,omitempty" xml:"Percent,omitempty"`
	// The pipeline ID.
	//
	// example:
	//
	// 83500cb2a3b94fabb0956e38d64bd16d
	PipelineId *string `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
	// The request ID for creating the media transcoding job.
	//
	// example:
	//
	// ******11-DB8D-4A9A-875B-275798******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status of the media transcoding job. Valid values:
	//
	// - Inited: Initialized.
	//
	// - Running: Running.
	//
	// - Complete: Transcoding completed.
	//
	// - Error: Transcoding error.
	//
	// - Cancelled: Canceled.
	//
	// example:
	//
	// Complete
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// The user data.
	//
	// example:
	//
	// {"videoId":"ddd333"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s GetMediaConvertJobResponseBodyJob) String() string {
	return dara.Prettify(s)
}

func (s GetMediaConvertJobResponseBodyJob) GoString() string {
	return s.String()
}

func (s *GetMediaConvertJobResponseBodyJob) GetClientToken() *string {
	return s.ClientToken
}

func (s *GetMediaConvertJobResponseBodyJob) GetCode() *string {
	return s.Code
}

func (s *GetMediaConvertJobResponseBodyJob) GetConfig() *GetMediaConvertJobResponseBodyJobConfig {
	return s.Config
}

func (s *GetMediaConvertJobResponseBodyJob) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetMediaConvertJobResponseBodyJob) GetFinishTime() *string {
	return s.FinishTime
}

func (s *GetMediaConvertJobResponseBodyJob) GetJobId() *string {
	return s.JobId
}

func (s *GetMediaConvertJobResponseBodyJob) GetMessage() *string {
	return s.Message
}

func (s *GetMediaConvertJobResponseBodyJob) GetOutputDetails() []*MediaConvertOutputDetail {
	return s.OutputDetails
}

func (s *GetMediaConvertJobResponseBodyJob) GetOutputGroupDetails() []*MediaConvertOutputGroupDetail {
	return s.OutputGroupDetails
}

func (s *GetMediaConvertJobResponseBodyJob) GetPercent() *int32 {
	return s.Percent
}

func (s *GetMediaConvertJobResponseBodyJob) GetPipelineId() *string {
	return s.PipelineId
}

func (s *GetMediaConvertJobResponseBodyJob) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMediaConvertJobResponseBodyJob) GetState() *string {
	return s.State
}

func (s *GetMediaConvertJobResponseBodyJob) GetUserData() *string {
	return s.UserData
}

func (s *GetMediaConvertJobResponseBodyJob) SetClientToken(v string) *GetMediaConvertJobResponseBodyJob {
	s.ClientToken = &v
	return s
}

func (s *GetMediaConvertJobResponseBodyJob) SetCode(v string) *GetMediaConvertJobResponseBodyJob {
	s.Code = &v
	return s
}

func (s *GetMediaConvertJobResponseBodyJob) SetConfig(v *GetMediaConvertJobResponseBodyJobConfig) *GetMediaConvertJobResponseBodyJob {
	s.Config = v
	return s
}

func (s *GetMediaConvertJobResponseBodyJob) SetCreateTime(v string) *GetMediaConvertJobResponseBodyJob {
	s.CreateTime = &v
	return s
}

func (s *GetMediaConvertJobResponseBodyJob) SetFinishTime(v string) *GetMediaConvertJobResponseBodyJob {
	s.FinishTime = &v
	return s
}

func (s *GetMediaConvertJobResponseBodyJob) SetJobId(v string) *GetMediaConvertJobResponseBodyJob {
	s.JobId = &v
	return s
}

func (s *GetMediaConvertJobResponseBodyJob) SetMessage(v string) *GetMediaConvertJobResponseBodyJob {
	s.Message = &v
	return s
}

func (s *GetMediaConvertJobResponseBodyJob) SetOutputDetails(v []*MediaConvertOutputDetail) *GetMediaConvertJobResponseBodyJob {
	s.OutputDetails = v
	return s
}

func (s *GetMediaConvertJobResponseBodyJob) SetOutputGroupDetails(v []*MediaConvertOutputGroupDetail) *GetMediaConvertJobResponseBodyJob {
	s.OutputGroupDetails = v
	return s
}

func (s *GetMediaConvertJobResponseBodyJob) SetPercent(v int32) *GetMediaConvertJobResponseBodyJob {
	s.Percent = &v
	return s
}

func (s *GetMediaConvertJobResponseBodyJob) SetPipelineId(v string) *GetMediaConvertJobResponseBodyJob {
	s.PipelineId = &v
	return s
}

func (s *GetMediaConvertJobResponseBodyJob) SetRequestId(v string) *GetMediaConvertJobResponseBodyJob {
	s.RequestId = &v
	return s
}

func (s *GetMediaConvertJobResponseBodyJob) SetState(v string) *GetMediaConvertJobResponseBodyJob {
	s.State = &v
	return s
}

func (s *GetMediaConvertJobResponseBodyJob) SetUserData(v string) *GetMediaConvertJobResponseBodyJob {
	s.UserData = &v
	return s
}

func (s *GetMediaConvertJobResponseBodyJob) Validate() error {
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	if s.OutputDetails != nil {
		for _, item := range s.OutputDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.OutputGroupDetails != nil {
		for _, item := range s.OutputGroupDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetMediaConvertJobResponseBodyJobConfig struct {
	// The list of inputs for the media transcoding job.
	Inputs []*MediaConvertInput `json:"Inputs,omitempty" xml:"Inputs,omitempty" type:"Repeated"`
	// The name of the job.
	//
	// example:
	//
	// job-1-20241205-102045
	JobName *string `json:"JobName,omitempty" xml:"JobName,omitempty"`
	// The list of output group configurations for the media transcoding job.
	OutputGroups []*MediaConvertOutputGroup `json:"OutputGroups,omitempty" xml:"OutputGroups,omitempty" type:"Repeated"`
	// The list of output configurations for the media transcoding job.
	Outputs []*MediaConvertOutput `json:"Outputs,omitempty" xml:"Outputs,omitempty" type:"Repeated"`
}

func (s GetMediaConvertJobResponseBodyJobConfig) String() string {
	return dara.Prettify(s)
}

func (s GetMediaConvertJobResponseBodyJobConfig) GoString() string {
	return s.String()
}

func (s *GetMediaConvertJobResponseBodyJobConfig) GetInputs() []*MediaConvertInput {
	return s.Inputs
}

func (s *GetMediaConvertJobResponseBodyJobConfig) GetJobName() *string {
	return s.JobName
}

func (s *GetMediaConvertJobResponseBodyJobConfig) GetOutputGroups() []*MediaConvertOutputGroup {
	return s.OutputGroups
}

func (s *GetMediaConvertJobResponseBodyJobConfig) GetOutputs() []*MediaConvertOutput {
	return s.Outputs
}

func (s *GetMediaConvertJobResponseBodyJobConfig) SetInputs(v []*MediaConvertInput) *GetMediaConvertJobResponseBodyJobConfig {
	s.Inputs = v
	return s
}

func (s *GetMediaConvertJobResponseBodyJobConfig) SetJobName(v string) *GetMediaConvertJobResponseBodyJobConfig {
	s.JobName = &v
	return s
}

func (s *GetMediaConvertJobResponseBodyJobConfig) SetOutputGroups(v []*MediaConvertOutputGroup) *GetMediaConvertJobResponseBodyJobConfig {
	s.OutputGroups = v
	return s
}

func (s *GetMediaConvertJobResponseBodyJobConfig) SetOutputs(v []*MediaConvertOutput) *GetMediaConvertJobResponseBodyJobConfig {
	s.Outputs = v
	return s
}

func (s *GetMediaConvertJobResponseBodyJobConfig) Validate() error {
	if s.Inputs != nil {
		for _, item := range s.Inputs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.OutputGroups != nil {
		for _, item := range s.OutputGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Outputs != nil {
		for _, item := range s.Outputs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
