// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iValidateResponseRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInputMode(v string) *ValidateResponseRuleRequest
	GetInputMode() *string
	SetLang(v string) *ValidateResponseRuleRequest
	GetLang() *string
	SetRegionId(v string) *ValidateResponseRuleRequest
	GetRegionId() *string
	SetResponseActionConfig(v string) *ValidateResponseRuleRequest
	GetResponseActionConfig() *string
	SetResponseActionType(v string) *ValidateResponseRuleRequest
	GetResponseActionType() *string
	SetResponseExecutionCondition(v string) *ValidateResponseRuleRequest
	GetResponseExecutionCondition() *string
	SetResponseExecutionMode(v string) *ValidateResponseRuleRequest
	GetResponseExecutionMode() *string
	SetResponseRuleId(v int64) *ValidateResponseRuleRequest
	GetResponseRuleId() *int64
	SetResponseTriggerType(v string) *ValidateResponseRuleRequest
	GetResponseTriggerType() *string
	SetReturnSamples(v bool) *ValidateResponseRuleRequest
	GetReturnSamples() *bool
	SetRoleFor(v int64) *ValidateResponseRuleRequest
	GetRoleFor() *int64
	SetRoleType(v int32) *ValidateResponseRuleRequest
	GetRoleType() *int32
	SetSamplesJson(v string) *ValidateResponseRuleRequest
	GetSamplesJson() *string
	SetSourceIdsJson(v string) *ValidateResponseRuleRequest
	GetSourceIdsJson() *string
	SetSourceType(v string) *ValidateResponseRuleRequest
	GetSourceType() *string
}

type ValidateResponseRuleRequest struct {
	// The sample input mode. You cannot use both modes at the same time.
	//
	// - **NORMALIZED**: Use the normalized samples in SamplesJson (default).
	//
	// - **SOURCE_IDS**: Read the current snapshot based on SourceType and SourceIdsJson to retrieve up to 100 samples.
	//
	// example:
	//
	// NORMALIZED
	InputMode *string `json:"InputMode,omitempty" xml:"InputMode,omitempty"`
	// The language of the response message.
	//
	// - **zh**: Chinese (default).
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The region where the data management center is located.
	//
	// - **cn-hangzhou**: Assets in the Chinese mainland and Hong Kong (China).
	//
	// - **ap-southeast-1**: Assets outside the Chinese mainland.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The JSON array string of the action configuration. When you add an alert tag, the value of eventTag is a JSON string of the tag array.
	//
	// example:
	//
	// [{"actionType":"addAlertTag","eventTag":"[\"needs-review\"]"}]
	ResponseActionConfig *string `json:"ResponseActionConfig,omitempty" xml:"ResponseActionConfig,omitempty"`
	// The action type. Separate multiple values with commas. If no action type is specified, the simulation result is UNKNOWN.
	//
	// - **doPlaybook**: Run a playbook.
	//
	// - **changeEventStatus**: Change the event status.
	//
	// - **changeThreatLevel**: Change the event threat level.
	//
	// - **addEventTag**: Add an event tag.
	//
	// - **deleteEventTag**: Delete an event tag.
	//
	// - **alertWhitelist**: Add an alert to the whitelist.
	//
	// - **changeAlertStatus**: Change the alert status.
	//
	// - **addAlertTag**: Add an alert tag.
	//
	// - **deleteAlertTag**: Delete an alert tag.
	//
	// example:
	//
	// addAlertTag
	ResponseActionType *string `json:"ResponseActionType,omitempty" xml:"ResponseActionType,omitempty"`
	// The JSON string of the matching condition. This parameter is required when you simulate a new rule. The maximum size is 64 KiB. The expression can contain up to 100 nodes. The depth of the root node is 0, and the maximum depth is 12.
	//
	// The logic parameter specifies how subconditions are combined.
	//
	// - **&**: All conditions are met.
	//
	// - **|**: At least one condition is met.
	//
	// example:
	//
	// {"logic":"&","conditions":[{"left":{"value":"alert_type"},"operator":"equals","right":{"value":"malware"}}]}
	ResponseExecutionCondition *string `json:"ResponseExecutionCondition,omitempty" xml:"ResponseExecutionCondition,omitempty"`
	// The rule execution mode. In simulation, neither mode executes actions.
	//
	// - **EXECUTE**: Formal execution.
	//
	// - **WATCH**: Records only the evaluation results and does not execute actions.
	//
	// example:
	//
	// EXECUTE
	ResponseExecutionMode *string `json:"ResponseExecutionMode,omitempty" xml:"ResponseExecutionMode,omitempty"`
	// The ID of the saved rule. This parameter is not required when you simulate a new rule.
	//
	// example:
	//
	// 100001
	ResponseRuleId *int64 `json:"ResponseRuleId,omitempty" xml:"ResponseRuleId,omitempty"`
	// The trigger type. This parameter is required when you simulate a new rule.
	//
	// - **alert**: Alert generated.
	//
	// - **event**: Event generated.
	//
	// - **event_update**: Event updated.
	//
	// - **event_modify**: Compatible value for event update.
	//
	// example:
	//
	// alert
	ResponseTriggerType *string `json:"ResponseTriggerType,omitempty" xml:"ResponseTriggerType,omitempty"`
	// Specifies whether to return the simulated samples.
	//
	// - **true**: Returns the samples. The total size of the samples and source information does not exceed 50 KiB.
	//
	// - **false**: Does not return the samples (default).
	//
	// example:
	//
	// false
	ReturnSamples *bool `json:"ReturnSamples,omitempty" xml:"ReturnSamples,omitempty"`
	// The ID of the member accounts specified when an administrator views member data.
	//
	// example:
	//
	// 113091674488****
	RoleFor *int64 `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
	// The view type.
	//
	// - **0**: Current Alibaba Cloud account.
	//
	// - **1**: All accounts in the enterprise.
	//
	// example:
	//
	// 1
	RoleType *int32 `json:"RoleType,omitempty" xml:"RoleType,omitempty"`
	// The JSON array string of normalized samples. This parameter is required in NORMALIZED mode. The array must contain 1 to 100 objects, and the maximum size is 256 KiB. Samples must contain the fields referenced in the condition. For the event type, the data_type field must also be provided.
	//
	// example:
	//
	// [{"alert_type":"malware"},{"alert_type":"other"}]
	SamplesJson *string `json:"SamplesJson,omitempty" xml:"SamplesJson,omitempty"`
	// The JSON array string of source IDs. This parameter is required in SOURCE_IDS mode. The array must contain 1 to 20 IDs, and the maximum size is 4,096 bytes. Each ID must be 1 to 128 characters in length, start with a letter or a digit, and can contain letters, digits, underscores (_), periods (.), colons (:), and hyphens (-). If duplicate IDs exist, only the first occurrence is retained.
	//
	// example:
	//
	// ["siem_0123456789abcdef0123456789abcdef"]
	SourceIdsJson *string `json:"SourceIdsJson,omitempty" xml:"SourceIdsJson,omitempty"`
	// The source type. This parameter is required in SOURCE_IDS mode.
	//
	// - **alert**: Alert.
	//
	// - **incident**: Event.
	//
	// example:
	//
	// alert
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
}

func (s ValidateResponseRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s ValidateResponseRuleRequest) GoString() string {
	return s.String()
}

func (s *ValidateResponseRuleRequest) GetInputMode() *string {
	return s.InputMode
}

func (s *ValidateResponseRuleRequest) GetLang() *string {
	return s.Lang
}

func (s *ValidateResponseRuleRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ValidateResponseRuleRequest) GetResponseActionConfig() *string {
	return s.ResponseActionConfig
}

func (s *ValidateResponseRuleRequest) GetResponseActionType() *string {
	return s.ResponseActionType
}

func (s *ValidateResponseRuleRequest) GetResponseExecutionCondition() *string {
	return s.ResponseExecutionCondition
}

func (s *ValidateResponseRuleRequest) GetResponseExecutionMode() *string {
	return s.ResponseExecutionMode
}

func (s *ValidateResponseRuleRequest) GetResponseRuleId() *int64 {
	return s.ResponseRuleId
}

func (s *ValidateResponseRuleRequest) GetResponseTriggerType() *string {
	return s.ResponseTriggerType
}

func (s *ValidateResponseRuleRequest) GetReturnSamples() *bool {
	return s.ReturnSamples
}

func (s *ValidateResponseRuleRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *ValidateResponseRuleRequest) GetRoleType() *int32 {
	return s.RoleType
}

func (s *ValidateResponseRuleRequest) GetSamplesJson() *string {
	return s.SamplesJson
}

func (s *ValidateResponseRuleRequest) GetSourceIdsJson() *string {
	return s.SourceIdsJson
}

func (s *ValidateResponseRuleRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *ValidateResponseRuleRequest) SetInputMode(v string) *ValidateResponseRuleRequest {
	s.InputMode = &v
	return s
}

func (s *ValidateResponseRuleRequest) SetLang(v string) *ValidateResponseRuleRequest {
	s.Lang = &v
	return s
}

func (s *ValidateResponseRuleRequest) SetRegionId(v string) *ValidateResponseRuleRequest {
	s.RegionId = &v
	return s
}

func (s *ValidateResponseRuleRequest) SetResponseActionConfig(v string) *ValidateResponseRuleRequest {
	s.ResponseActionConfig = &v
	return s
}

func (s *ValidateResponseRuleRequest) SetResponseActionType(v string) *ValidateResponseRuleRequest {
	s.ResponseActionType = &v
	return s
}

func (s *ValidateResponseRuleRequest) SetResponseExecutionCondition(v string) *ValidateResponseRuleRequest {
	s.ResponseExecutionCondition = &v
	return s
}

func (s *ValidateResponseRuleRequest) SetResponseExecutionMode(v string) *ValidateResponseRuleRequest {
	s.ResponseExecutionMode = &v
	return s
}

func (s *ValidateResponseRuleRequest) SetResponseRuleId(v int64) *ValidateResponseRuleRequest {
	s.ResponseRuleId = &v
	return s
}

func (s *ValidateResponseRuleRequest) SetResponseTriggerType(v string) *ValidateResponseRuleRequest {
	s.ResponseTriggerType = &v
	return s
}

func (s *ValidateResponseRuleRequest) SetReturnSamples(v bool) *ValidateResponseRuleRequest {
	s.ReturnSamples = &v
	return s
}

func (s *ValidateResponseRuleRequest) SetRoleFor(v int64) *ValidateResponseRuleRequest {
	s.RoleFor = &v
	return s
}

func (s *ValidateResponseRuleRequest) SetRoleType(v int32) *ValidateResponseRuleRequest {
	s.RoleType = &v
	return s
}

func (s *ValidateResponseRuleRequest) SetSamplesJson(v string) *ValidateResponseRuleRequest {
	s.SamplesJson = &v
	return s
}

func (s *ValidateResponseRuleRequest) SetSourceIdsJson(v string) *ValidateResponseRuleRequest {
	s.SourceIdsJson = &v
	return s
}

func (s *ValidateResponseRuleRequest) SetSourceType(v string) *ValidateResponseRuleRequest {
	s.SourceType = &v
	return s
}

func (s *ValidateResponseRuleRequest) Validate() error {
	return dara.Validate(s)
}
