// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitEmbodiedOperatorTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *SubmitEmbodiedOperatorTaskRequest
	GetClientToken() *string
	SetInput(v *SubmitEmbodiedOperatorTaskRequestInput) *SubmitEmbodiedOperatorTaskRequest
	GetInput() *SubmitEmbodiedOperatorTaskRequestInput
	SetName(v string) *SubmitEmbodiedOperatorTaskRequest
	GetName() *string
	SetOperatorId(v string) *SubmitEmbodiedOperatorTaskRequest
	GetOperatorId() *string
	SetOperatorVersion(v string) *SubmitEmbodiedOperatorTaskRequest
	GetOperatorVersion() *string
	SetOutputUri(v string) *SubmitEmbodiedOperatorTaskRequest
	GetOutputUri() *string
	SetParameters(v *SubmitEmbodiedOperatorTaskRequestParameters) *SubmitEmbodiedOperatorTaskRequest
	GetParameters() *SubmitEmbodiedOperatorTaskRequestParameters
	SetTargetSourceId(v string) *SubmitEmbodiedOperatorTaskRequest
	GetTargetSourceId() *string
}

type SubmitEmbodiedOperatorTaskRequest struct {
	// The creator-scoped idempotency token. It must be 1 to 128 characters in length and can contain letters, digits, periods, underscores, colons, and hyphens. Identical requests return the original task, while different requests return 409 EmbodiedOperator.IdempotencyConflict.
	//
	// This parameter is required.
	//
	// example:
	//
	// client-token-20261218-001
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The task input object. Pass the corresponding fields based on `Input.Type`: `OSS_VIDEO` (an `oss://` MP4 path with `SourceId` or a native OSS HTTPS MP4 signed URL without `SourceId`), `OSS_PATH` (a single collection directory with `SourceId`), or `DATASET_VERSION` (a published dataset, where `VersionId` can be omitted). For specific fields, refer to the supplementary request parameter descriptions.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"Type":"OSS_VIDEO","SourceId":"esrc_0123456789abcdef","VideoUri":"oss://example-bucket/videos/demo.mp4"}
	Input *SubmitEmbodiedOperatorTaskRequestInput `json:"Input,omitempty" xml:"Input,omitempty" type:"Struct"`
	// Optional. The name must be 1 to 128 characters in length, cannot be empty after leading and trailing spaces are removed, and cannot contain control characters.
	//
	// example:
	//
	// qc-demo-task
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The unique identifier of the operator. It must be 1 to 128 characters in length and can contain letters, digits, underscores, and hyphens. Currently, only `embodied_precheck_mc` is available.
	//
	// This parameter is required.
	//
	// example:
	//
	// embodied_precheck_mc
	OperatorId *string `json:"OperatorId,omitempty" xml:"OperatorId,omitempty"`
	// Optional. The explicit semantic version (for example, `v1.0.0` for `embodied_precheck_mc`). If omitted, the current default version is automatically fixed during the acceptance phase. For idempotent retries, this parameter must be omitted or match the initially fixed version.
	//
	// example:
	//
	// v1.0.0
	OperatorVersion *string `json:"OperatorVersion,omitempty" xml:"OperatorVersion,omitempty"`
	// The optional OSS result output directory. It must be within the scope of a customer-authorized writable data source. For a single-video quality check task (`OSS_VIDEO`), if explicitly specified, the report is written to this directory with the file name `<TaskId>.json`. If not specified or for batch input, refer to the actual result directory returned by `GetEmbodiedOperatorTask`.
	//
	// example:
	//
	// oss://example-bucket/operator-outputs/
	OutputUri *string `json:"OutputUri,omitempty" xml:"OutputUri,omitempty"`
	// Optional. The unified task parameter object, which includes the timeout period `TimeoutSeconds` and the extended operator dictionary `Options`. If omitted, default values are used. For specific fields, refer to the supplementary request parameter descriptions.
	//
	// example:
	//
	// {"TimeoutSeconds":3600,"Options":{"DecisionThresholds":{"R01":{"Warning":0.05,"Fail":0.1}}}}
	Parameters *SubmitEmbodiedOperatorTaskRequestParameters `json:"Parameters,omitempty" xml:"Parameters,omitempty" type:"Struct"`
	// The optional target write data source ID. It is used to write task results to a specified customer-owned OSS data source for read-only public datasets or native OSS HTTPS `VideoUri` without `SourceId`. If this parameter is not passed, the customer `OutputUri` cannot be specified; otherwise, `403 Forbidden` is returned. After this parameter is specified, the platform temporarily stores the input video in the target customer OSS.
	//
	// example:
	//
	// esrc_0123456789abcdef
	TargetSourceId *string `json:"TargetSourceId,omitempty" xml:"TargetSourceId,omitempty"`
}

func (s SubmitEmbodiedOperatorTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitEmbodiedOperatorTaskRequest) GoString() string {
	return s.String()
}

func (s *SubmitEmbodiedOperatorTaskRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *SubmitEmbodiedOperatorTaskRequest) GetInput() *SubmitEmbodiedOperatorTaskRequestInput {
	return s.Input
}

func (s *SubmitEmbodiedOperatorTaskRequest) GetName() *string {
	return s.Name
}

func (s *SubmitEmbodiedOperatorTaskRequest) GetOperatorId() *string {
	return s.OperatorId
}

func (s *SubmitEmbodiedOperatorTaskRequest) GetOperatorVersion() *string {
	return s.OperatorVersion
}

func (s *SubmitEmbodiedOperatorTaskRequest) GetOutputUri() *string {
	return s.OutputUri
}

func (s *SubmitEmbodiedOperatorTaskRequest) GetParameters() *SubmitEmbodiedOperatorTaskRequestParameters {
	return s.Parameters
}

func (s *SubmitEmbodiedOperatorTaskRequest) GetTargetSourceId() *string {
	return s.TargetSourceId
}

func (s *SubmitEmbodiedOperatorTaskRequest) SetClientToken(v string) *SubmitEmbodiedOperatorTaskRequest {
	s.ClientToken = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskRequest) SetInput(v *SubmitEmbodiedOperatorTaskRequestInput) *SubmitEmbodiedOperatorTaskRequest {
	s.Input = v
	return s
}

func (s *SubmitEmbodiedOperatorTaskRequest) SetName(v string) *SubmitEmbodiedOperatorTaskRequest {
	s.Name = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskRequest) SetOperatorId(v string) *SubmitEmbodiedOperatorTaskRequest {
	s.OperatorId = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskRequest) SetOperatorVersion(v string) *SubmitEmbodiedOperatorTaskRequest {
	s.OperatorVersion = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskRequest) SetOutputUri(v string) *SubmitEmbodiedOperatorTaskRequest {
	s.OutputUri = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskRequest) SetParameters(v *SubmitEmbodiedOperatorTaskRequestParameters) *SubmitEmbodiedOperatorTaskRequest {
	s.Parameters = v
	return s
}

func (s *SubmitEmbodiedOperatorTaskRequest) SetTargetSourceId(v string) *SubmitEmbodiedOperatorTaskRequest {
	s.TargetSourceId = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskRequest) Validate() error {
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
	return nil
}

type SubmitEmbodiedOperatorTaskRequestInput struct {
	// Required for `DATASET_VERSION`. The ID of the published embodied dataset.
	//
	// example:
	//
	// eds_0123456789abcdef
	DatasetId *string `json:"DatasetId,omitempty" xml:"DatasetId,omitempty"`
	// Required for `OSS_PATH`. The non-overlapping OSS directory URIs within the same authorized data source. `embodied_precheck_mc` accepts only a single complete collection directory and automatically identifies its format.
	//
	// example:
	//
	// ["oss://example-bucket/datasets/capture-001/"]
	DatasetUris []*string `json:"DatasetUris,omitempty" xml:"DatasetUris,omitempty" type:"Repeated"`
	// Required for `OSS_PATH` and `OSS_VIDEO` that uses the `oss://` protocol. Do not pass this parameter for `OSS_VIDEO` that uses native OSS HTTPS signed URLs or for `DATASET_VERSION`.
	//
	// example:
	//
	// esrc_0123456789abcdef
	SourceId *string `json:"SourceId,omitempty" xml:"SourceId,omitempty"`
	// The input type supported by the operator version. Valid values: `OSS_VIDEO`, `OSS_PATH`, and `DATASET_VERSION`.
	//
	// This parameter is required.
	//
	// example:
	//
	// OSS_VIDEO
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// Optional for `DATASET_VERSION`. The explicit immutable version ID. If omitted or an empty string is passed, the acceptance phase automatically resolves and freezes the latest published version. `GetEmbodiedOperatorTask` echoes the actually frozen version ID.
	//
	// example:
	//
	// edv_0123456789abcdef
	VersionId *string `json:"VersionId,omitempty" xml:"VersionId,omitempty"`
	// Required for `OSS_VIDEO`. Supports an authorized `oss://` MP4 path with `SourceId` (up to 2,048 characters) or a native OSS HTTPS MP4 signed download URL without `SourceId` (up to 1 GiB per file, up to 16,384 characters. Can be used with `TargetSourceId` to write results to the customer\"s own OSS).
	//
	// example:
	//
	// oss://example-bucket/videos/demo.mp4
	VideoUri *string `json:"VideoUri,omitempty" xml:"VideoUri,omitempty"`
}

func (s SubmitEmbodiedOperatorTaskRequestInput) String() string {
	return dara.Prettify(s)
}

func (s SubmitEmbodiedOperatorTaskRequestInput) GoString() string {
	return s.String()
}

func (s *SubmitEmbodiedOperatorTaskRequestInput) GetDatasetId() *string {
	return s.DatasetId
}

func (s *SubmitEmbodiedOperatorTaskRequestInput) GetDatasetUris() []*string {
	return s.DatasetUris
}

func (s *SubmitEmbodiedOperatorTaskRequestInput) GetSourceId() *string {
	return s.SourceId
}

func (s *SubmitEmbodiedOperatorTaskRequestInput) GetType() *string {
	return s.Type
}

func (s *SubmitEmbodiedOperatorTaskRequestInput) GetVersionId() *string {
	return s.VersionId
}

func (s *SubmitEmbodiedOperatorTaskRequestInput) GetVideoUri() *string {
	return s.VideoUri
}

func (s *SubmitEmbodiedOperatorTaskRequestInput) SetDatasetId(v string) *SubmitEmbodiedOperatorTaskRequestInput {
	s.DatasetId = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskRequestInput) SetDatasetUris(v []*string) *SubmitEmbodiedOperatorTaskRequestInput {
	s.DatasetUris = v
	return s
}

func (s *SubmitEmbodiedOperatorTaskRequestInput) SetSourceId(v string) *SubmitEmbodiedOperatorTaskRequestInput {
	s.SourceId = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskRequestInput) SetType(v string) *SubmitEmbodiedOperatorTaskRequestInput {
	s.Type = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskRequestInput) SetVersionId(v string) *SubmitEmbodiedOperatorTaskRequestInput {
	s.VersionId = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskRequestInput) SetVideoUri(v string) *SubmitEmbodiedOperatorTaskRequestInput {
	s.VideoUri = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskRequestInput) Validate() error {
	return dara.Validate(s)
}

type SubmitEmbodiedOperatorTaskRequestParameters struct {
	// The dictionary of extended operator parameters, which retains inner key names and original JSON types. Optional for `embodied_precheck_mc`. Supports adjusting the decision thresholds for `R01` to `R12` through `DecisionThresholds`. For specific fields, refer to the supplementary request parameter descriptions.
	//
	// example:
	//
	// {"DecisionThresholds":{"R01":{"Warning":0.05,"Fail":0.1}}}
	Options map[string]interface{} `json:"Options,omitempty" xml:"Options,omitempty"`
	// The maximum allowed runtime in seconds for a single task, calculated from the acceptance time (`CreatedAt`). This includes queuing, input preparation, and remote computing. Valid values: 60 to 259200 (72 hours). The actual maximum limit is subject to the region configuration. If omitted, the default value of the current region is used (259200 seconds for `embodied_precheck_mc`). Upon timeout, the platform automatically triggers a cancellation and sets `ErrorCode` to `TaskTimeout`. A short delay may occur during cancellation convergence.
	//
	// example:
	//
	// 3600
	TimeoutSeconds *int32 `json:"TimeoutSeconds,omitempty" xml:"TimeoutSeconds,omitempty"`
}

func (s SubmitEmbodiedOperatorTaskRequestParameters) String() string {
	return dara.Prettify(s)
}

func (s SubmitEmbodiedOperatorTaskRequestParameters) GoString() string {
	return s.String()
}

func (s *SubmitEmbodiedOperatorTaskRequestParameters) GetOptions() map[string]interface{} {
	return s.Options
}

func (s *SubmitEmbodiedOperatorTaskRequestParameters) GetTimeoutSeconds() *int32 {
	return s.TimeoutSeconds
}

func (s *SubmitEmbodiedOperatorTaskRequestParameters) SetOptions(v map[string]interface{}) *SubmitEmbodiedOperatorTaskRequestParameters {
	s.Options = v
	return s
}

func (s *SubmitEmbodiedOperatorTaskRequestParameters) SetTimeoutSeconds(v int32) *SubmitEmbodiedOperatorTaskRequestParameters {
	s.TimeoutSeconds = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskRequestParameters) Validate() error {
	return dara.Validate(s)
}
