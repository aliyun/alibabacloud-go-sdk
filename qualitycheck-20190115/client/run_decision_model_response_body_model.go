// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRunDecisionModelResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *RunDecisionModelResponseBody
	GetCode() *string
	SetData(v interface{}) *RunDecisionModelResponseBody
	GetData() interface{}
	SetMessage(v string) *RunDecisionModelResponseBody
	GetMessage() *string
	SetRequestId(v string) *RunDecisionModelResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *RunDecisionModelResponseBody
	GetSuccess() *bool
}

type RunDecisionModelResponseBody struct {
	// The call result code. Returns the string `200` if the call is successful, or the corresponding error code if the call fails.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The structured results returned by the model. `model` indicates the model actually used, and `answers` stores the answers by question ID. For example, you can retrieve the refund status from `Data.answers.refund.choice`. `usage` indicates the token usage for the entire call, and `latency_ms` indicates the model processing duration in milliseconds.
	//
	// example:
	//
	// {"model":"lingque-decision-model-pro","request_id":"example-model-request-id","answers":{"refund":{"type":"choice","choice":"Refunded","confidence":0.98,"probabilities":{"Refunded":0.98,"Not refunded":0.02}}},"usage":{"input_tokens":82,"output_tokens":49},"latency_ms":90}
	Data interface{} `json:"Data,omitempty" xml:"Data,omitempty"`
	// The call result message. Returns `successful` if the call is successful, or the error details if the call fails.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID of the API call. Provide this value when troubleshooting call issues. `Data.request_id` is the model request ID.
	//
	// example:
	//
	// 63E8B702-7E3A-4E20-87F5-9091AD8C12B6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. `true` indicates success, and `false` indicates failure.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s RunDecisionModelResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RunDecisionModelResponseBody) GoString() string {
	return s.String()
}

func (s *RunDecisionModelResponseBody) GetCode() *string {
	return s.Code
}

func (s *RunDecisionModelResponseBody) GetData() interface{} {
	return s.Data
}

func (s *RunDecisionModelResponseBody) GetMessage() *string {
	return s.Message
}

func (s *RunDecisionModelResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RunDecisionModelResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *RunDecisionModelResponseBody) SetCode(v string) *RunDecisionModelResponseBody {
	s.Code = &v
	return s
}

func (s *RunDecisionModelResponseBody) SetData(v interface{}) *RunDecisionModelResponseBody {
	s.Data = v
	return s
}

func (s *RunDecisionModelResponseBody) SetMessage(v string) *RunDecisionModelResponseBody {
	s.Message = &v
	return s
}

func (s *RunDecisionModelResponseBody) SetRequestId(v string) *RunDecisionModelResponseBody {
	s.RequestId = &v
	return s
}

func (s *RunDecisionModelResponseBody) SetSuccess(v bool) *RunDecisionModelResponseBody {
	s.Success = &v
	return s
}

func (s *RunDecisionModelResponseBody) Validate() error {
	return dara.Validate(s)
}
