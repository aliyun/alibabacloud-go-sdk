// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEmbodiedOperatorTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCancelRequested(v bool) *GetEmbodiedOperatorTaskResponseBody
	GetCancelRequested() *bool
	SetCreatedAt(v int64) *GetEmbodiedOperatorTaskResponseBody
	GetCreatedAt() *int64
	SetErrorCode(v string) *GetEmbodiedOperatorTaskResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *GetEmbodiedOperatorTaskResponseBody
	GetErrorMessage() *string
	SetInput(v *GetEmbodiedOperatorTaskResponseBodyInput) *GetEmbodiedOperatorTaskResponseBody
	GetInput() *GetEmbodiedOperatorTaskResponseBodyInput
	SetName(v string) *GetEmbodiedOperatorTaskResponseBody
	GetName() *string
	SetOperatorId(v string) *GetEmbodiedOperatorTaskResponseBody
	GetOperatorId() *string
	SetOutputUri(v string) *GetEmbodiedOperatorTaskResponseBody
	GetOutputUri() *string
	SetParameters(v *GetEmbodiedOperatorTaskResponseBodyParameters) *GetEmbodiedOperatorTaskResponseBody
	GetParameters() *GetEmbodiedOperatorTaskResponseBodyParameters
	SetProgress(v *GetEmbodiedOperatorTaskResponseBodyProgress) *GetEmbodiedOperatorTaskResponseBody
	GetProgress() *GetEmbodiedOperatorTaskResponseBodyProgress
	SetRequestId(v string) *GetEmbodiedOperatorTaskResponseBody
	GetRequestId() *string
	SetResolvedVersion(v string) *GetEmbodiedOperatorTaskResponseBody
	GetResolvedVersion() *string
	SetResultErrorCode(v string) *GetEmbodiedOperatorTaskResponseBody
	GetResultErrorCode() *string
	SetResultStatus(v string) *GetEmbodiedOperatorTaskResponseBody
	GetResultStatus() *string
	SetState(v string) *GetEmbodiedOperatorTaskResponseBody
	GetState() *string
	SetSuccess(v bool) *GetEmbodiedOperatorTaskResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *GetEmbodiedOperatorTaskResponseBody
	GetTaskId() *string
	SetUpdatedAt(v int64) *GetEmbodiedOperatorTaskResponseBody
	GetUpdatedAt() *int64
}

type GetEmbodiedOperatorTaskResponseBody struct {
	// Indicates whether a cancellation request has been accepted. A value of `true` does not mean that remote execution has stopped.
	//
	// This parameter is required.
	//
	// example:
	//
	// false
	CancelRequested *bool `json:"CancelRequested,omitempty" xml:"CancelRequested,omitempty"`
	// The time when the task was accepted. The value is a UNIX timestamp in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1797590000000
	CreatedAt *int64 `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// The public error code for the task failure cause. `null` is returned if no task error occurs.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// TaskTimeout
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The task error description and recovery suggestions. `null` is returned if no known description is available, which does not indicate a data quality conclusion.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// The task reached the 3,600-second time limit from acceptance (including input preparation and computing). Remote execution has been confirmed to stop
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The normalized frozen input object. For specific fields, refer to the additional response parameter descriptions.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"Type":"OSS_VIDEO","SourceId":"esrc_0123456789abcdef","VideoUri":"oss://example-bucket/videos/demo.mp4"}
	Input *GetEmbodiedOperatorTaskResponseBodyInput `json:"Input,omitempty" xml:"Input,omitempty" type:"Struct"`
	// The display name of the task. If Name is not specified during creation, TaskId is returned.
	//
	// example:
	//
	// qc-demo-task
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The unique identifier of the operator used by the task.
	//
	// This parameter is required.
	//
	// example:
	//
	// embodied_precheck_mc
	OperatorId *string `json:"OperatorId,omitempty" xml:"OperatorId,omitempty"`
	// Optional. For single-video quality inspection tasks, if `OutputUri` is explicitly specified, the directory where the report is located is returned (the report file name is `<TaskId>.json`). If no directory is specified or batch input is used, the actual result directory is returned. This field is omitted for tasks that use platform-managed storage.
	//
	// example:
	//
	// oss://example-bucket/operator-outputs/
	OutputUri *string `json:"OutputUri,omitempty" xml:"OutputUri,omitempty"`
	// The normalized business parameters of the task. For specific fields, refer to the additional response parameter descriptions.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"TimeoutSeconds":3600,"Options":{"DecisionThresholds":{"R01":{"Warning":0.05,"Fail":0.1}}}}
	Parameters *GetEmbodiedOperatorTaskResponseBodyParameters `json:"Parameters,omitempty" xml:"Parameters,omitempty" type:"Struct"`
	// Optional. The verified task progress after post-collection quality inspection. This field is omitted if the list is not frozen, the task is not `embodied_precheck_mc`, or the progress is unavailable. For specific fields, refer to the additional response parameter descriptions.
	//
	// example:
	//
	// {"Total":1,"Remaining":0,"Running":0,"Succeeded":1,"Failed":0}
	Progress *GetEmbodiedOperatorTaskResponseBodyProgress `json:"Progress,omitempty" xml:"Progress,omitempty" type:"Struct"`
	// The request ID, which is used for Tracing Analysis and troubleshooting.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The operator version fixed at the time of acceptance.
	//
	// This parameter is required.
	//
	// example:
	//
	// v1.0.0
	ResolvedVersion *string `json:"ResolvedVersion,omitempty" xml:"ResolvedVersion,omitempty"`
	// The independent error code for the artifact archiving or export failure cause. `null` is returned if no archiving error occurs.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// ResultExportFailed
	ResultErrorCode *string `json:"ResultErrorCode,omitempty" xml:"ResultErrorCode,omitempty"`
	// The readiness status of the artifact, which is independent of the execution status. Valid values: `pending` (waiting for results), `available` (readable), `unavailable` (no available artifacts), and `failed` (archiving failed).
	//
	// This parameter is required.
	//
	// example:
	//
	// available
	ResultStatus *string `json:"ResultStatus,omitempty" xml:"ResultStatus,omitempty"`
	// The execution status of the task. Valid values: `accepted`, `submitting`, `queued`, `running`, `cancelling`, `succeeded`, `failed`, `cancelled`, and `unknown`.
	//
	// This parameter is required.
	//
	// example:
	//
	// succeeded
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// Indicates whether the operation is successful. `true` is returned for a successful response, and an error response is returned upon failure.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The unique identifier of the task. The format is `opt_` followed by 32 lowercase hexadecimal characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// opt_0123456789abcdef0123456789abcdef
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The time when the task status was last updated. The value is a UNIX timestamp in milliseconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1797590120000
	UpdatedAt *int64 `json:"UpdatedAt,omitempty" xml:"UpdatedAt,omitempty"`
}

func (s GetEmbodiedOperatorTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetEmbodiedOperatorTaskResponseBody) GoString() string {
	return s.String()
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetCancelRequested() *bool {
	return s.CancelRequested
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetInput() *GetEmbodiedOperatorTaskResponseBodyInput {
	return s.Input
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetName() *string {
	return s.Name
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetOperatorId() *string {
	return s.OperatorId
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetOutputUri() *string {
	return s.OutputUri
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetParameters() *GetEmbodiedOperatorTaskResponseBodyParameters {
	return s.Parameters
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetProgress() *GetEmbodiedOperatorTaskResponseBodyProgress {
	return s.Progress
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetResolvedVersion() *string {
	return s.ResolvedVersion
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetResultErrorCode() *string {
	return s.ResultErrorCode
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetResultStatus() *string {
	return s.ResultStatus
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetState() *string {
	return s.State
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *GetEmbodiedOperatorTaskResponseBody) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetCancelRequested(v bool) *GetEmbodiedOperatorTaskResponseBody {
	s.CancelRequested = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetCreatedAt(v int64) *GetEmbodiedOperatorTaskResponseBody {
	s.CreatedAt = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetErrorCode(v string) *GetEmbodiedOperatorTaskResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetErrorMessage(v string) *GetEmbodiedOperatorTaskResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetInput(v *GetEmbodiedOperatorTaskResponseBodyInput) *GetEmbodiedOperatorTaskResponseBody {
	s.Input = v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetName(v string) *GetEmbodiedOperatorTaskResponseBody {
	s.Name = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetOperatorId(v string) *GetEmbodiedOperatorTaskResponseBody {
	s.OperatorId = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetOutputUri(v string) *GetEmbodiedOperatorTaskResponseBody {
	s.OutputUri = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetParameters(v *GetEmbodiedOperatorTaskResponseBodyParameters) *GetEmbodiedOperatorTaskResponseBody {
	s.Parameters = v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetProgress(v *GetEmbodiedOperatorTaskResponseBodyProgress) *GetEmbodiedOperatorTaskResponseBody {
	s.Progress = v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetRequestId(v string) *GetEmbodiedOperatorTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetResolvedVersion(v string) *GetEmbodiedOperatorTaskResponseBody {
	s.ResolvedVersion = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetResultErrorCode(v string) *GetEmbodiedOperatorTaskResponseBody {
	s.ResultErrorCode = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetResultStatus(v string) *GetEmbodiedOperatorTaskResponseBody {
	s.ResultStatus = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetState(v string) *GetEmbodiedOperatorTaskResponseBody {
	s.State = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetSuccess(v bool) *GetEmbodiedOperatorTaskResponseBody {
	s.Success = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetTaskId(v string) *GetEmbodiedOperatorTaskResponseBody {
	s.TaskId = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) SetUpdatedAt(v int64) *GetEmbodiedOperatorTaskResponseBody {
	s.UpdatedAt = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBody) Validate() error {
	if s.Input != nil {
		if err := s.Input.Validate(); err != nil {
			return err
		}
	}
	if s.Parameters != nil {
		if err := s.Parameters.Validate(); err != nil {
			return err
		}
	}
	if s.Progress != nil {
		if err := s.Progress.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetEmbodiedOperatorTaskResponseBodyInput struct {
	// Required for `DATASET_VERSION`. Specify the ID of the published embodied dataset.
	//
	// example:
	//
	// eds_0123456789abcdef
	DatasetId *string `json:"DatasetId,omitempty" xml:"DatasetId,omitempty"`
	// Required for `OSS_PATH`. Specify non-overlapping OSS directory URIs within the same authorized data source. `embodied_precheck_mc` accepts only a single complete collection directory and automatically identifies its format.
	//
	// example:
	//
	// ["oss://example-bucket/datasets/capture-001/"]
	DatasetUris []*string `json:"DatasetUris,omitempty" xml:"DatasetUris,omitempty" type:"Repeated"`
	// Required for `OSS_PATH` and for `OSS_VIDEO` that uses the `oss://` protocol. Do not pass this parameter for `OSS_VIDEO` that uses native OSS HTTPS signed links or for `DATASET_VERSION`.
	//
	// example:
	//
	// esrc_0123456789abcdef
	SourceId *string `json:"SourceId,omitempty" xml:"SourceId,omitempty"`
	// The input type, which corresponds to the input types supported by the operator version. Valid values: `OSS_VIDEO`, `OSS_PATH`, and `DATASET_VERSION`.
	//
	// This parameter is required.
	//
	// example:
	//
	// OSS_VIDEO
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// Optional for `DATASET_VERSION`. Specify an explicit immutable version ID. If this parameter is omitted or an empty string is passed, the acceptance phase automatically resolves and freezes the latest published version. GetEmbodiedOperatorTask echoes the actual frozen version ID.
	//
	// example:
	//
	// edv_0123456789abcdef
	VersionId *string `json:"VersionId,omitempty" xml:"VersionId,omitempty"`
	// Required for `OSS_VIDEO`. Supports an authorized `oss://` MP4 path with SourceId (up to 2,048 characters) or a native OSS HTTPS MP4 signed download link without SourceId (up to 1 GiB per file and up to 16,384 characters). You can use TargetSourceId to write the results to the customer\"s own OSS.
	//
	// example:
	//
	// oss://example-bucket/videos/demo.mp4
	VideoUri *string `json:"VideoUri,omitempty" xml:"VideoUri,omitempty"`
}

func (s GetEmbodiedOperatorTaskResponseBodyInput) String() string {
	return dara.Prettify(s)
}

func (s GetEmbodiedOperatorTaskResponseBodyInput) GoString() string {
	return s.String()
}

func (s *GetEmbodiedOperatorTaskResponseBodyInput) GetDatasetId() *string {
	return s.DatasetId
}

func (s *GetEmbodiedOperatorTaskResponseBodyInput) GetDatasetUris() []*string {
	return s.DatasetUris
}

func (s *GetEmbodiedOperatorTaskResponseBodyInput) GetSourceId() *string {
	return s.SourceId
}

func (s *GetEmbodiedOperatorTaskResponseBodyInput) GetType() *string {
	return s.Type
}

func (s *GetEmbodiedOperatorTaskResponseBodyInput) GetVersionId() *string {
	return s.VersionId
}

func (s *GetEmbodiedOperatorTaskResponseBodyInput) GetVideoUri() *string {
	return s.VideoUri
}

func (s *GetEmbodiedOperatorTaskResponseBodyInput) SetDatasetId(v string) *GetEmbodiedOperatorTaskResponseBodyInput {
	s.DatasetId = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBodyInput) SetDatasetUris(v []*string) *GetEmbodiedOperatorTaskResponseBodyInput {
	s.DatasetUris = v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBodyInput) SetSourceId(v string) *GetEmbodiedOperatorTaskResponseBodyInput {
	s.SourceId = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBodyInput) SetType(v string) *GetEmbodiedOperatorTaskResponseBodyInput {
	s.Type = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBodyInput) SetVersionId(v string) *GetEmbodiedOperatorTaskResponseBodyInput {
	s.VersionId = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBodyInput) SetVideoUri(v string) *GetEmbodiedOperatorTaskResponseBodyInput {
	s.VideoUri = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBodyInput) Validate() error {
	return dara.Validate(s)
}

type GetEmbodiedOperatorTaskResponseBodyParameters struct {
	// The dictionary of operator extension parameters, which retains inner key names and original JSON types. Optional for `embodied_precheck_mc`. You can use `DecisionThresholds` to adjust the judgment thresholds for `R01` to `R12`. For specific fields, refer to the supplementary request parameter descriptions.
	//
	// example:
	//
	// {"DecisionThresholds":{"R01":{"Warning":0.05,"Fail":0.1}}}
	Options map[string]interface{} `json:"Options,omitempty" xml:"Options,omitempty"`
	// The maximum allowed runtime duration in seconds for a single task, calculated from the acceptance time (`CreatedAt`). This includes queuing, input preparation, and remote computing. Valid values: 60 to 259200 (72 hours). The actual maximum upper limit is subject to the region configuration. If omitted, the default value of the current region is used. The default value for `embodied_precheck_mc` is 259200 seconds. After a timeout, the platform automatically triggers cancellation and sets `ErrorCode` to `TaskTimeout`. There may be a short delay in cancellation convergence.
	//
	// example:
	//
	// 3600
	TimeoutSeconds *int32 `json:"TimeoutSeconds,omitempty" xml:"TimeoutSeconds,omitempty"`
}

func (s GetEmbodiedOperatorTaskResponseBodyParameters) String() string {
	return dara.Prettify(s)
}

func (s GetEmbodiedOperatorTaskResponseBodyParameters) GoString() string {
	return s.String()
}

func (s *GetEmbodiedOperatorTaskResponseBodyParameters) GetOptions() map[string]interface{} {
	return s.Options
}

func (s *GetEmbodiedOperatorTaskResponseBodyParameters) GetTimeoutSeconds() *int32 {
	return s.TimeoutSeconds
}

func (s *GetEmbodiedOperatorTaskResponseBodyParameters) SetOptions(v map[string]interface{}) *GetEmbodiedOperatorTaskResponseBodyParameters {
	s.Options = v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBodyParameters) SetTimeoutSeconds(v int32) *GetEmbodiedOperatorTaskResponseBodyParameters {
	s.TimeoutSeconds = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBodyParameters) Validate() error {
	return dara.Validate(s)
}

type GetEmbodiedOperatorTaskResponseBodyProgress struct {
	// The number of logical details that failed to be processed.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	Failed *int64 `json:"Failed,omitempty" xml:"Failed,omitempty"`
	// The number of logical details that have not started or remain incomplete after task termination.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	Remaining *int64 `json:"Remaining,omitempty" xml:"Remaining,omitempty"`
	// The number of logical details currently being processed.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	Running *int64 `json:"Running,omitempty" xml:"Running,omitempty"`
	// The number of logical details for which valid evaluation results have been generated, including details identified with quality issues.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Succeeded *int64 `json:"Succeeded,omitempty" xml:"Succeeded,omitempty"`
	// The total number of frozen logical details, which is equal to the sum of Remaining, Running, Succeeded, and Failed.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Total *int64 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s GetEmbodiedOperatorTaskResponseBodyProgress) String() string {
	return dara.Prettify(s)
}

func (s GetEmbodiedOperatorTaskResponseBodyProgress) GoString() string {
	return s.String()
}

func (s *GetEmbodiedOperatorTaskResponseBodyProgress) GetFailed() *int64 {
	return s.Failed
}

func (s *GetEmbodiedOperatorTaskResponseBodyProgress) GetRemaining() *int64 {
	return s.Remaining
}

func (s *GetEmbodiedOperatorTaskResponseBodyProgress) GetRunning() *int64 {
	return s.Running
}

func (s *GetEmbodiedOperatorTaskResponseBodyProgress) GetSucceeded() *int64 {
	return s.Succeeded
}

func (s *GetEmbodiedOperatorTaskResponseBodyProgress) GetTotal() *int64 {
	return s.Total
}

func (s *GetEmbodiedOperatorTaskResponseBodyProgress) SetFailed(v int64) *GetEmbodiedOperatorTaskResponseBodyProgress {
	s.Failed = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBodyProgress) SetRemaining(v int64) *GetEmbodiedOperatorTaskResponseBodyProgress {
	s.Remaining = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBodyProgress) SetRunning(v int64) *GetEmbodiedOperatorTaskResponseBodyProgress {
	s.Running = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBodyProgress) SetSucceeded(v int64) *GetEmbodiedOperatorTaskResponseBodyProgress {
	s.Succeeded = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBodyProgress) SetTotal(v int64) *GetEmbodiedOperatorTaskResponseBodyProgress {
	s.Total = &v
	return s
}

func (s *GetEmbodiedOperatorTaskResponseBodyProgress) Validate() error {
	return dara.Validate(s)
}
