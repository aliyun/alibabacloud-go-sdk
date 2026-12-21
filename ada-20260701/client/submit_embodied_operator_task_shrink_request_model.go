// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitEmbodiedOperatorTaskShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *SubmitEmbodiedOperatorTaskShrinkRequest
	GetClientToken() *string
	SetInputShrink(v string) *SubmitEmbodiedOperatorTaskShrinkRequest
	GetInputShrink() *string
	SetName(v string) *SubmitEmbodiedOperatorTaskShrinkRequest
	GetName() *string
	SetOperatorId(v string) *SubmitEmbodiedOperatorTaskShrinkRequest
	GetOperatorId() *string
	SetOperatorVersion(v string) *SubmitEmbodiedOperatorTaskShrinkRequest
	GetOperatorVersion() *string
	SetOutputUri(v string) *SubmitEmbodiedOperatorTaskShrinkRequest
	GetOutputUri() *string
	SetParametersShrink(v string) *SubmitEmbodiedOperatorTaskShrinkRequest
	GetParametersShrink() *string
	SetTargetSourceId(v string) *SubmitEmbodiedOperatorTaskShrinkRequest
	GetTargetSourceId() *string
}

type SubmitEmbodiedOperatorTaskShrinkRequest struct {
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
	InputShrink *string `json:"Input,omitempty" xml:"Input,omitempty"`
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
	ParametersShrink *string `json:"Parameters,omitempty" xml:"Parameters,omitempty"`
	// The optional target write data source ID. It is used to write task results to a specified customer-owned OSS data source for read-only public datasets or native OSS HTTPS `VideoUri` without `SourceId`. If this parameter is not passed, the customer `OutputUri` cannot be specified; otherwise, `403 Forbidden` is returned. After this parameter is specified, the platform temporarily stores the input video in the target customer OSS.
	//
	// example:
	//
	// esrc_0123456789abcdef
	TargetSourceId *string `json:"TargetSourceId,omitempty" xml:"TargetSourceId,omitempty"`
}

func (s SubmitEmbodiedOperatorTaskShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitEmbodiedOperatorTaskShrinkRequest) GoString() string {
	return s.String()
}

func (s *SubmitEmbodiedOperatorTaskShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *SubmitEmbodiedOperatorTaskShrinkRequest) GetInputShrink() *string {
	return s.InputShrink
}

func (s *SubmitEmbodiedOperatorTaskShrinkRequest) GetName() *string {
	return s.Name
}

func (s *SubmitEmbodiedOperatorTaskShrinkRequest) GetOperatorId() *string {
	return s.OperatorId
}

func (s *SubmitEmbodiedOperatorTaskShrinkRequest) GetOperatorVersion() *string {
	return s.OperatorVersion
}

func (s *SubmitEmbodiedOperatorTaskShrinkRequest) GetOutputUri() *string {
	return s.OutputUri
}

func (s *SubmitEmbodiedOperatorTaskShrinkRequest) GetParametersShrink() *string {
	return s.ParametersShrink
}

func (s *SubmitEmbodiedOperatorTaskShrinkRequest) GetTargetSourceId() *string {
	return s.TargetSourceId
}

func (s *SubmitEmbodiedOperatorTaskShrinkRequest) SetClientToken(v string) *SubmitEmbodiedOperatorTaskShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskShrinkRequest) SetInputShrink(v string) *SubmitEmbodiedOperatorTaskShrinkRequest {
	s.InputShrink = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskShrinkRequest) SetName(v string) *SubmitEmbodiedOperatorTaskShrinkRequest {
	s.Name = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskShrinkRequest) SetOperatorId(v string) *SubmitEmbodiedOperatorTaskShrinkRequest {
	s.OperatorId = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskShrinkRequest) SetOperatorVersion(v string) *SubmitEmbodiedOperatorTaskShrinkRequest {
	s.OperatorVersion = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskShrinkRequest) SetOutputUri(v string) *SubmitEmbodiedOperatorTaskShrinkRequest {
	s.OutputUri = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskShrinkRequest) SetParametersShrink(v string) *SubmitEmbodiedOperatorTaskShrinkRequest {
	s.ParametersShrink = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskShrinkRequest) SetTargetSourceId(v string) *SubmitEmbodiedOperatorTaskShrinkRequest {
	s.TargetSourceId = &v
	return s
}

func (s *SubmitEmbodiedOperatorTaskShrinkRequest) Validate() error {
	return dara.Validate(s)
}
