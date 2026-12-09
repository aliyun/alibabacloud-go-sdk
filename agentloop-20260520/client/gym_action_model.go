// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGymAction interface {
	dara.Model
	String() string
	GoString() string
	SetAction(v string) *GymAction
	GetAction() *string
	SetFailureReason(v string) *GymAction
	GetFailureReason() *string
	SetParams(v map[string]interface{}) *GymAction
	GetParams() map[string]interface{}
	SetResult(v map[string]interface{}) *GymAction
	GetResult() map[string]interface{}
	SetStatus(v string) *GymAction
	GetStatus() *string
	SetTriggerId(v string) *GymAction
	GetTriggerId() *string
	SetUpdateTime(v string) *GymAction
	GetUpdateTime() *string
}

type GymAction struct {
	// The action type name, such as smoke.
	//
	// example:
	//
	// smoke
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// The reason for the action failure. This field is omitted when the action is not in a failed state.
	//
	// example:
	//
	// No trace found for the sample
	FailureReason *string `json:"failureReason,omitempty" xml:"failureReason,omitempty"`
	// The input parameters for the action. Sensitive information is filtered out. This field is optional and is omitted in ListGyms responses or when no parameters are provided.
	//
	// example:
	//
	// {"force":false}
	Params map[string]interface{} `json:"params,omitempty" xml:"params,omitempty"`
	// The extended results related to the action, such as verifiedAt and traceVerified for smoke. This field is omitted in ListGyms responses or when no results are available.
	//
	// example:
	//
	// {"verifiedAt":"2026-11-30T08:45:00Z","traceVerified":true}
	Result map[string]interface{} `json:"result,omitempty" xml:"result,omitempty"`
	// The action status. For example, for smoke, valid values are unverified, running, passed, or failed.
	//
	// example:
	//
	// passed
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The trigger ID of the latest action. This field is omitted during automatic runtime promotion.
	//
	// example:
	//
	// smoke-001
	TriggerId *string `json:"triggerId,omitempty" xml:"triggerId,omitempty"`
	// The last update time of the action status in ISO 8601 format. This field is omitted if the action has not been executed or has no timestamp.
	//
	// example:
	//
	// 2026-11-30T08:45:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
}

func (s GymAction) String() string {
	return dara.Prettify(s)
}

func (s GymAction) GoString() string {
	return s.String()
}

func (s *GymAction) GetAction() *string {
	return s.Action
}

func (s *GymAction) GetFailureReason() *string {
	return s.FailureReason
}

func (s *GymAction) GetParams() map[string]interface{} {
	return s.Params
}

func (s *GymAction) GetResult() map[string]interface{} {
	return s.Result
}

func (s *GymAction) GetStatus() *string {
	return s.Status
}

func (s *GymAction) GetTriggerId() *string {
	return s.TriggerId
}

func (s *GymAction) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *GymAction) SetAction(v string) *GymAction {
	s.Action = &v
	return s
}

func (s *GymAction) SetFailureReason(v string) *GymAction {
	s.FailureReason = &v
	return s
}

func (s *GymAction) SetParams(v map[string]interface{}) *GymAction {
	s.Params = v
	return s
}

func (s *GymAction) SetResult(v map[string]interface{}) *GymAction {
	s.Result = v
	return s
}

func (s *GymAction) SetStatus(v string) *GymAction {
	s.Status = &v
	return s
}

func (s *GymAction) SetTriggerId(v string) *GymAction {
	s.TriggerId = &v
	return s
}

func (s *GymAction) SetUpdateTime(v string) *GymAction {
	s.UpdateTime = &v
	return s
}

func (s *GymAction) Validate() error {
	return dara.Validate(s)
}
