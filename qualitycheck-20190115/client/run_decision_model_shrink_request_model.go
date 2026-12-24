// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRunDecisionModelShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInputShrink(v string) *RunDecisionModelShrinkRequest
	GetInputShrink() *string
	SetModelCode(v string) *RunDecisionModelShrinkRequest
	GetModelCode() *string
}

type RunDecisionModelShrinkRequest struct {
	// The model input. Specify a JSON object that contains the shared context `state` and the question set `questions`. You can submit 1 to 16 questions at a time. The example in the table only determines the refund status. For the combined usage of the three question types, refer to the supplementary description of request parameters below.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"state":"Agent: I have processed your refund, and the funds have been credited to your account.","questions":{"refund":{"type":"choice","instructions":"Has the agent completed the refund?","criteria":{"Refunded":"The refund has been credited to the account.","Not refunded":"The refund has not been completed."}}}}
	InputShrink *string `json:"Input,omitempty" xml:"Input,omitempty"`
	// The decision model specification. Explicitly specify `JEV_PLUS` or `JEV_TURBO` in the request.
	//
	// example:
	//
	// JEV_PLUS
	ModelCode *string `json:"ModelCode,omitempty" xml:"ModelCode,omitempty"`
}

func (s RunDecisionModelShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s RunDecisionModelShrinkRequest) GoString() string {
	return s.String()
}

func (s *RunDecisionModelShrinkRequest) GetInputShrink() *string {
	return s.InputShrink
}

func (s *RunDecisionModelShrinkRequest) GetModelCode() *string {
	return s.ModelCode
}

func (s *RunDecisionModelShrinkRequest) SetInputShrink(v string) *RunDecisionModelShrinkRequest {
	s.InputShrink = &v
	return s
}

func (s *RunDecisionModelShrinkRequest) SetModelCode(v string) *RunDecisionModelShrinkRequest {
	s.ModelCode = &v
	return s
}

func (s *RunDecisionModelShrinkRequest) Validate() error {
	return dara.Validate(s)
}
