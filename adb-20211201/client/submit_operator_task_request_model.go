// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitOperatorTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *SubmitOperatorTaskRequest
	GetDBClusterId() *string
	SetIdempotencyKey(v string) *SubmitOperatorTaskRequest
	GetIdempotencyKey() *string
	SetInputs(v string) *SubmitOperatorTaskRequest
	GetInputs() *string
	SetOperator(v string) *SubmitOperatorTaskRequest
	GetOperator() *string
	SetOutput(v string) *SubmitOperatorTaskRequest
	GetOutput() *string
	SetParameters(v string) *SubmitOperatorTaskRequest
	GetParameters() *string
	SetVersion(v string) *SubmitOperatorTaskRequest
	GetVersion() *string
}

type SubmitOperatorTaskRequest struct {
	// The ID of the database cluster, which is the AnalyticDB for MySQL Data Lakehouse Edition instance to which the online operator service belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// am-bp19aaaaaa****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The idempotency key. The value must be 1 to 128 characters in length. If this parameter is omitted, the server generates a random value. When the same key and identical request parameters are used, strict idempotent deduplication is applied. A resubmitted request directly returns the latest snapshot of the existing task without duplicate processing or billing. If the same key is used but the parameters are different, the IDEMPOTENCY_CONFLICT business error is returned.
	//
	// example:
	//
	// resize-20261222-0001
	IdempotencyKey *string `json:"IdempotencyKey,omitempty" xml:"IdempotencyKey,omitempty"`
	// The JSON string of the input item array. The array must contain 1 to 50 items. Undeclared fields are not accepted. Each item can optionally include id (unique within the batch, must match ^[a-zA-Z0-9_-]{1,64}$; if omitted, item_0, item_1, and so on are generated in input order), uri (a managed internal lake path or an authorized customer-owned oss:// path, 1 to 4,096 characters in length; or a customer-signed internal network HTTPS GET input URL that hits the allowed_http_hosts whitelist in pure tagging read-only mode), text (plain text input, up to 32,768 characters), payload (an operator-specific structured input object, up to 32 KB), and source_version (the ETag or VersionId lock of the source object, 1 to 256 characters). The total JSON size of inputs and parameters must not exceed 256 KB.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"uri":"oss://bucket/img/a.png"},{"id":"item_b","uri":"oss://bucket/img/b.png"}]
	Inputs *string `json:"Inputs,omitempty" xml:"Inputs,omitempty"`
	// The name of the operator. The value must be 1 to 64 characters in length. By default, the current cluster enables the resize_image and redact_image operators. The actual available operators are subject to the cluster version and the hot configuration whitelist. If the operator is not supported or enabled, the HTTP 200 business error OPERATOR_NOT_FOUND or OPERATOR_DISABLED is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// resize_image
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// The JSON string of the output configuration object. It only contains prefix (1 to 1,024 characters), which points to a managed internal lake or an authorized customer-owned oss:// non-root subdirectory prefix. Pointing to internal private directories is prohibited. This parameter is required for operators that need to write files. Otherwise, items that generate file artifacts will fail. It can be omitted for pure tagging read-only operators.
	//
	// example:
	//
	// {"prefix":"oss://bucket/mmkb-out/"}
	Output *string `json:"Output,omitempty" xml:"Output,omitempty"`
	// The JSON string of the operator-specific parameter object. The size must not exceed 32 KB. It is dynamically validated by mmops.online manifest.parameters_schema. If omitted, it is equivalent to an empty object. resize_image supports parameters such as width and output_format. redact_image supports targets, output_mode, and engine_profile. engine_profile only allows vlm and vlm_max. If the value is not in the allowed list of the operator or cluster, the ENGINE_PROFILE_FORBIDDEN business error is returned.
	//
	// example:
	//
	// {"width":150,"output_format":"png"}
	Parameters *string `json:"Parameters,omitempty" xml:"Parameters,omitempty"`
	// example:
	//
	// v1
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s SubmitOperatorTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitOperatorTaskRequest) GoString() string {
	return s.String()
}

func (s *SubmitOperatorTaskRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *SubmitOperatorTaskRequest) GetIdempotencyKey() *string {
	return s.IdempotencyKey
}

func (s *SubmitOperatorTaskRequest) GetInputs() *string {
	return s.Inputs
}

func (s *SubmitOperatorTaskRequest) GetOperator() *string {
	return s.Operator
}

func (s *SubmitOperatorTaskRequest) GetOutput() *string {
	return s.Output
}

func (s *SubmitOperatorTaskRequest) GetParameters() *string {
	return s.Parameters
}

func (s *SubmitOperatorTaskRequest) GetVersion() *string {
	return s.Version
}

func (s *SubmitOperatorTaskRequest) SetDBClusterId(v string) *SubmitOperatorTaskRequest {
	s.DBClusterId = &v
	return s
}

func (s *SubmitOperatorTaskRequest) SetIdempotencyKey(v string) *SubmitOperatorTaskRequest {
	s.IdempotencyKey = &v
	return s
}

func (s *SubmitOperatorTaskRequest) SetInputs(v string) *SubmitOperatorTaskRequest {
	s.Inputs = &v
	return s
}

func (s *SubmitOperatorTaskRequest) SetOperator(v string) *SubmitOperatorTaskRequest {
	s.Operator = &v
	return s
}

func (s *SubmitOperatorTaskRequest) SetOutput(v string) *SubmitOperatorTaskRequest {
	s.Output = &v
	return s
}

func (s *SubmitOperatorTaskRequest) SetParameters(v string) *SubmitOperatorTaskRequest {
	s.Parameters = &v
	return s
}

func (s *SubmitOperatorTaskRequest) SetVersion(v string) *SubmitOperatorTaskRequest {
	s.Version = &v
	return s
}

func (s *SubmitOperatorTaskRequest) Validate() error {
	return dara.Validate(s)
}
