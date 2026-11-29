// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMultiModalTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentSpace(v string) *CreateMultiModalTaskRequest
	GetAgentSpace() *string
	SetArgs(v map[string]interface{}) *CreateMultiModalTaskRequest
	GetArgs() map[string]interface{}
	SetArn(v string) *CreateMultiModalTaskRequest
	GetArn() *string
	SetEvaluatorRef(v string) *CreateMultiModalTaskRequest
	GetEvaluatorRef() *string
	SetOssRegion(v string) *CreateMultiModalTaskRequest
	GetOssRegion() *string
	SetPrompt(v string) *CreateMultiModalTaskRequest
	GetPrompt() *string
	SetTaskName(v string) *CreateMultiModalTaskRequest
	GetTaskName() *string
}

type CreateMultiModalTaskRequest struct {
	// The AgentSpace name. It must be 3 to 63 characters in length and can contain only lowercase letters, digits, and hyphens. It must start and end with a letter or a digit.
	//
	// This parameter is required.
	//
	// example:
	//
	// example-space
	AgentSpace *string `json:"agentSpace,omitempty" xml:"agentSpace,omitempty"`
	// The input parameters for the evaluator. The keys are defined by the evaluator specified by evaluatorRef. Example for national subsidy image inspection: {"imageUrl":"https://example.com/label.jpg"}.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"imageUrl":"https://example-bucket.oss-cn-hangzhou.aliyuncs.com/label.jpg"}
	Args map[string]interface{} `json:"args,omitempty" xml:"args,omitempty"`
	// The ARN of the role used to access OSS or SLS, such as acs:ram::<accountId>:role/<roleName>. It is used to derive the signature region.
	//
	// example:
	//
	// acs:ram::1234567890123456:role/media-reader
	Arn *string `json:"arn,omitempty" xml:"arn,omitempty"`
	// The name of the evaluator registered as a public API. If the evaluator is not registered, not exposed as a public API, or the current version is invalid, a 400 error is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// Builtin.subsidy_api
	EvaluatorRef *string `json:"evaluatorRef,omitempty" xml:"evaluatorRef,omitempty"`
	// The signature region when the media is stored in OSS or SLS, such as cn-hangzhou. This parameter is used only when the region cannot be determined from the URL itself.
	//
	// example:
	//
	// cn-hangzhou
	OssRegion *string `json:"ossRegion,omitempty" xml:"ossRegion,omitempty"`
	// The evaluation prompt. If omitted, it is processed as an empty string. The maximum length is 2,000 characters, counted by Unicode code points.
	//
	// example:
	//
	// Verify whether the image is complete
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// The task name, used to group multiple calls of the same business line in the console. If omitted or empty, agentloop-media-process is used. The maximum length is 128 characters. Control characters are not allowed.
	//
	// example:
	//
	// agentloop-media-process
	TaskName *string `json:"taskName,omitempty" xml:"taskName,omitempty"`
}

func (s CreateMultiModalTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateMultiModalTaskRequest) GoString() string {
	return s.String()
}

func (s *CreateMultiModalTaskRequest) GetAgentSpace() *string {
	return s.AgentSpace
}

func (s *CreateMultiModalTaskRequest) GetArgs() map[string]interface{} {
	return s.Args
}

func (s *CreateMultiModalTaskRequest) GetArn() *string {
	return s.Arn
}

func (s *CreateMultiModalTaskRequest) GetEvaluatorRef() *string {
	return s.EvaluatorRef
}

func (s *CreateMultiModalTaskRequest) GetOssRegion() *string {
	return s.OssRegion
}

func (s *CreateMultiModalTaskRequest) GetPrompt() *string {
	return s.Prompt
}

func (s *CreateMultiModalTaskRequest) GetTaskName() *string {
	return s.TaskName
}

func (s *CreateMultiModalTaskRequest) SetAgentSpace(v string) *CreateMultiModalTaskRequest {
	s.AgentSpace = &v
	return s
}

func (s *CreateMultiModalTaskRequest) SetArgs(v map[string]interface{}) *CreateMultiModalTaskRequest {
	s.Args = v
	return s
}

func (s *CreateMultiModalTaskRequest) SetArn(v string) *CreateMultiModalTaskRequest {
	s.Arn = &v
	return s
}

func (s *CreateMultiModalTaskRequest) SetEvaluatorRef(v string) *CreateMultiModalTaskRequest {
	s.EvaluatorRef = &v
	return s
}

func (s *CreateMultiModalTaskRequest) SetOssRegion(v string) *CreateMultiModalTaskRequest {
	s.OssRegion = &v
	return s
}

func (s *CreateMultiModalTaskRequest) SetPrompt(v string) *CreateMultiModalTaskRequest {
	s.Prompt = &v
	return s
}

func (s *CreateMultiModalTaskRequest) SetTaskName(v string) *CreateMultiModalTaskRequest {
	s.TaskName = &v
	return s
}

func (s *CreateMultiModalTaskRequest) Validate() error {
	return dara.Validate(s)
}
