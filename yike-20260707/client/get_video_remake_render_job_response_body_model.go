// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVideoRemakeRenderJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJob(v *GetVideoRemakeRenderJobResponseBodyJob) *GetVideoRemakeRenderJobResponseBody
	GetJob() *GetVideoRemakeRenderJobResponseBodyJob
	SetRequestId(v string) *GetVideoRemakeRenderJobResponseBody
	GetRequestId() *string
}

type GetVideoRemakeRenderJobResponseBody struct {
	// The job details. The results are returned incrementally as the job progresses through stages. Artifacts that are not yet generated may be empty.
	Job *GetVideoRemakeRenderJobResponseBodyJob `json:"Job,omitempty" xml:"Job,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 12345678-1234-4321-ABCD-123456789012
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetVideoRemakeRenderJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetVideoRemakeRenderJobResponseBody) GoString() string {
	return s.String()
}

func (s *GetVideoRemakeRenderJobResponseBody) GetJob() *GetVideoRemakeRenderJobResponseBodyJob {
	return s.Job
}

func (s *GetVideoRemakeRenderJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetVideoRemakeRenderJobResponseBody) SetJob(v *GetVideoRemakeRenderJobResponseBodyJob) *GetVideoRemakeRenderJobResponseBody {
	s.Job = v
	return s
}

func (s *GetVideoRemakeRenderJobResponseBody) SetRequestId(v string) *GetVideoRemakeRenderJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetVideoRemakeRenderJobResponseBody) Validate() error {
	if s.Job != nil {
		if err := s.Job.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetVideoRemakeRenderJobResponseBodyJob struct {
	// The error code. This field is empty if the job is successful.
	//
	// example:
	//
	// InvalidMediaDuration
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message. This field is empty if the job is successful.
	//
	// example:
	//
	// Video remake preparing failed
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The ID of the viral video remake job.
	//
	// example:
	//
	// 0123456789abcdef0123456789abcdef
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The task result of the node, which includes partially or fully generated artifacts. Artifacts that are not yet generated are empty.
	JobResult *GetVideoRemakeRenderJobResponseBodyJobJobResult `json:"JobResult,omitempty" xml:"JobResult,omitempty" type:"Struct"`
	// The remake type specified when the job was submitted. Valid values: structure-remake (structure remake) and element-remake (element remake).
	//
	// example:
	//
	// element-remake
	RemakeType *string `json:"RemakeType,omitempty" xml:"RemakeType,omitempty"`
	// The current generation stage. Valid values: Preparing (preparation), Analyzing (content comprehension), Generating (creative script generation), and Rendering (rendering).
	//
	// example:
	//
	// Rendering
	Stage *string `json:"Stage,omitempty" xml:"Stage,omitempty"`
	// The job status.
	//
	// example:
	//
	// Executing
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The user-defined data. The user data specified when the job was submitted is returned as is.
	//
	// example:
	//
	// {
	//
	//   "NotifyAddress": "https://example.com/callback"
	//
	// }
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s GetVideoRemakeRenderJobResponseBodyJob) String() string {
	return dara.Prettify(s)
}

func (s GetVideoRemakeRenderJobResponseBodyJob) GoString() string {
	return s.String()
}

func (s *GetVideoRemakeRenderJobResponseBodyJob) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetVideoRemakeRenderJobResponseBodyJob) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetVideoRemakeRenderJobResponseBodyJob) GetJobId() *string {
	return s.JobId
}

func (s *GetVideoRemakeRenderJobResponseBodyJob) GetJobResult() *GetVideoRemakeRenderJobResponseBodyJobJobResult {
	return s.JobResult
}

func (s *GetVideoRemakeRenderJobResponseBodyJob) GetRemakeType() *string {
	return s.RemakeType
}

func (s *GetVideoRemakeRenderJobResponseBodyJob) GetStage() *string {
	return s.Stage
}

func (s *GetVideoRemakeRenderJobResponseBodyJob) GetStatus() *string {
	return s.Status
}

func (s *GetVideoRemakeRenderJobResponseBodyJob) GetUserData() *string {
	return s.UserData
}

func (s *GetVideoRemakeRenderJobResponseBodyJob) SetErrorCode(v string) *GetVideoRemakeRenderJobResponseBodyJob {
	s.ErrorCode = &v
	return s
}

func (s *GetVideoRemakeRenderJobResponseBodyJob) SetErrorMessage(v string) *GetVideoRemakeRenderJobResponseBodyJob {
	s.ErrorMessage = &v
	return s
}

func (s *GetVideoRemakeRenderJobResponseBodyJob) SetJobId(v string) *GetVideoRemakeRenderJobResponseBodyJob {
	s.JobId = &v
	return s
}

func (s *GetVideoRemakeRenderJobResponseBodyJob) SetJobResult(v *GetVideoRemakeRenderJobResponseBodyJobJobResult) *GetVideoRemakeRenderJobResponseBodyJob {
	s.JobResult = v
	return s
}

func (s *GetVideoRemakeRenderJobResponseBodyJob) SetRemakeType(v string) *GetVideoRemakeRenderJobResponseBodyJob {
	s.RemakeType = &v
	return s
}

func (s *GetVideoRemakeRenderJobResponseBodyJob) SetStage(v string) *GetVideoRemakeRenderJobResponseBodyJob {
	s.Stage = &v
	return s
}

func (s *GetVideoRemakeRenderJobResponseBodyJob) SetStatus(v string) *GetVideoRemakeRenderJobResponseBodyJob {
	s.Status = &v
	return s
}

func (s *GetVideoRemakeRenderJobResponseBodyJob) SetUserData(v string) *GetVideoRemakeRenderJobResponseBodyJob {
	s.UserData = &v
	return s
}

func (s *GetVideoRemakeRenderJobResponseBodyJob) Validate() error {
	if s.JobResult != nil {
		if err := s.JobResult.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetVideoRemakeRenderJobResponseBodyJobJobResult struct {
	// The download URL of the JSON file for the content comprehension result.
	//
	// example:
	//
	// https://example-bucket.oss-cn-shanghai.aliyuncs.com/comprehension-result.json
	ComprehensionResult *string `json:"ComprehensionResult,omitempty" xml:"ComprehensionResult,omitempty"`
	// The rendered video result. This field is empty if no valid video is generated.
	Output *GetVideoRemakeRenderJobResponseBodyJobJobResultOutput `json:"Output,omitempty" xml:"Output,omitempty" type:"Struct"`
	// The download URL of the JSON file for the creative script.
	//
	// example:
	//
	// https://example.com/creative-script.json
	ScriptResult *string `json:"ScriptResult,omitempty" xml:"ScriptResult,omitempty"`
}

func (s GetVideoRemakeRenderJobResponseBodyJobJobResult) String() string {
	return dara.Prettify(s)
}

func (s GetVideoRemakeRenderJobResponseBodyJobJobResult) GoString() string {
	return s.String()
}

func (s *GetVideoRemakeRenderJobResponseBodyJobJobResult) GetComprehensionResult() *string {
	return s.ComprehensionResult
}

func (s *GetVideoRemakeRenderJobResponseBodyJobJobResult) GetOutput() *GetVideoRemakeRenderJobResponseBodyJobJobResultOutput {
	return s.Output
}

func (s *GetVideoRemakeRenderJobResponseBodyJobJobResult) GetScriptResult() *string {
	return s.ScriptResult
}

func (s *GetVideoRemakeRenderJobResponseBodyJobJobResult) SetComprehensionResult(v string) *GetVideoRemakeRenderJobResponseBodyJobJobResult {
	s.ComprehensionResult = &v
	return s
}

func (s *GetVideoRemakeRenderJobResponseBodyJobJobResult) SetOutput(v *GetVideoRemakeRenderJobResponseBodyJobJobResultOutput) *GetVideoRemakeRenderJobResponseBodyJobJobResult {
	s.Output = v
	return s
}

func (s *GetVideoRemakeRenderJobResponseBodyJobJobResult) SetScriptResult(v string) *GetVideoRemakeRenderJobResponseBodyJobJobResult {
	s.ScriptResult = &v
	return s
}

func (s *GetVideoRemakeRenderJobResponseBodyJobJobResult) Validate() error {
	if s.Output != nil {
		if err := s.Output.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetVideoRemakeRenderJobResponseBodyJobJobResultOutput struct {
	// The ID of the online editing project. You can use this ID to perform secondary editing on the rendered video. This field may be empty.
	//
	// example:
	//
	// 8239345231244512***
	EditingProjectId *string `json:"EditingProjectId,omitempty" xml:"EditingProjectId,omitempty"`
	// The voiceover language of the rendered video.
	//
	// example:
	//
	// zh
	Language *string `json:"Language,omitempty" xml:"Language,omitempty"`
	// The download URL of the rendered video.
	//
	// example:
	//
	// https://xxxx.mp4
	MediaUrl *string `json:"MediaUrl,omitempty" xml:"MediaUrl,omitempty"`
}

func (s GetVideoRemakeRenderJobResponseBodyJobJobResultOutput) String() string {
	return dara.Prettify(s)
}

func (s GetVideoRemakeRenderJobResponseBodyJobJobResultOutput) GoString() string {
	return s.String()
}

func (s *GetVideoRemakeRenderJobResponseBodyJobJobResultOutput) GetEditingProjectId() *string {
	return s.EditingProjectId
}

func (s *GetVideoRemakeRenderJobResponseBodyJobJobResultOutput) GetLanguage() *string {
	return s.Language
}

func (s *GetVideoRemakeRenderJobResponseBodyJobJobResultOutput) GetMediaUrl() *string {
	return s.MediaUrl
}

func (s *GetVideoRemakeRenderJobResponseBodyJobJobResultOutput) SetEditingProjectId(v string) *GetVideoRemakeRenderJobResponseBodyJobJobResultOutput {
	s.EditingProjectId = &v
	return s
}

func (s *GetVideoRemakeRenderJobResponseBodyJobJobResultOutput) SetLanguage(v string) *GetVideoRemakeRenderJobResponseBodyJobJobResultOutput {
	s.Language = &v
	return s
}

func (s *GetVideoRemakeRenderJobResponseBodyJobJobResultOutput) SetMediaUrl(v string) *GetVideoRemakeRenderJobResponseBodyJobJobResultOutput {
	s.MediaUrl = &v
	return s
}

func (s *GetVideoRemakeRenderJobResponseBodyJobJobResultOutput) Validate() error {
	return dara.Validate(s)
}
