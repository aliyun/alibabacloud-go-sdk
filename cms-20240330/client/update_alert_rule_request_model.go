// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAlertRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnnotations(v map[string]*string) *UpdateAlertRuleRequest
	GetAnnotations() map[string]*string
	SetCondition(v *AlertRuleCondition) *UpdateAlertRuleRequest
	GetCondition() *AlertRuleCondition
	SetDisplayName(v string) *UpdateAlertRuleRequest
	GetDisplayName() *string
	SetInterval(v int64) *UpdateAlertRuleRequest
	GetInterval() *int64
	SetLabels(v map[string]*string) *UpdateAlertRuleRequest
	GetLabels() map[string]*string
	SetLevel(v string) *UpdateAlertRuleRequest
	GetLevel() *string
	SetMessage(v string) *UpdateAlertRuleRequest
	GetMessage() *string
	SetQuery(v *AlertRuleQuery) *UpdateAlertRuleRequest
	GetQuery() *AlertRuleQuery
	SetSend(v *AlertRuleSend) *UpdateAlertRuleRequest
	GetSend() *AlertRuleSend
	SetPartitionKey(v string) *UpdateAlertRuleRequest
	GetPartitionKey() *string
}

type UpdateAlertRuleRequest struct {
	// The rule annotations.
	//
	// example:
	//
	// {"owner":"integration-test"}
	Annotations map[string]*string `json:"annotations,omitempty" xml:"annotations,omitempty"`
	// The alert condition.
	Condition *AlertRuleCondition `json:"condition,omitempty" xml:"condition,omitempty"`
	// The display name of the rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// CrashLooping exception in cluster pod
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The alert check interval, in seconds.
	//
	// example:
	//
	// 60
	Interval *int64 `json:"interval,omitempty" xml:"interval,omitempty"`
	// The labels.
	//
	// example:
	//
	// {"env":"integration"}
	Labels map[string]*string `json:"labels,omitempty" xml:"labels,omitempty"`
	// The alert level.
	//
	// example:
	//
	// INFO
	Level *string `json:"level,omitempty" xml:"level,omitempty"`
	// The notification message content of the alert rule.
	//
	// example:
	//
	// The number of zombie child processes for the process {{$tags.comm}} [Username: {{$tags.user}}, PID: {{$tags.pid}}] running on instance {{$tags.instanceId}} is greater than 128. Current value: {{ printf "%.0f" $value }}
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The query configuration.
	//
	// This parameter is required.
	Query *AlertRuleQuery `json:"query,omitempty" xml:"query,omitempty"`
	// The alert sending configuration. If you do not specify this parameter, only alert events are generated.
	Send *AlertRuleSend `json:"send,omitempty" xml:"send,omitempty"`
	// The partition key of the alert rule. When specified, it is used together with `alertRuleId` to locate the rule to be updated. Use the existing partition key of the rule.
	//
	// example:
	//
	// it-pk-20260101T093000
	PartitionKey *string `json:"partitionKey,omitempty" xml:"partitionKey,omitempty"`
}

func (s UpdateAlertRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAlertRuleRequest) GoString() string {
	return s.String()
}

func (s *UpdateAlertRuleRequest) GetAnnotations() map[string]*string {
	return s.Annotations
}

func (s *UpdateAlertRuleRequest) GetCondition() *AlertRuleCondition {
	return s.Condition
}

func (s *UpdateAlertRuleRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateAlertRuleRequest) GetInterval() *int64 {
	return s.Interval
}

func (s *UpdateAlertRuleRequest) GetLabels() map[string]*string {
	return s.Labels
}

func (s *UpdateAlertRuleRequest) GetLevel() *string {
	return s.Level
}

func (s *UpdateAlertRuleRequest) GetMessage() *string {
	return s.Message
}

func (s *UpdateAlertRuleRequest) GetQuery() *AlertRuleQuery {
	return s.Query
}

func (s *UpdateAlertRuleRequest) GetSend() *AlertRuleSend {
	return s.Send
}

func (s *UpdateAlertRuleRequest) GetPartitionKey() *string {
	return s.PartitionKey
}

func (s *UpdateAlertRuleRequest) SetAnnotations(v map[string]*string) *UpdateAlertRuleRequest {
	s.Annotations = v
	return s
}

func (s *UpdateAlertRuleRequest) SetCondition(v *AlertRuleCondition) *UpdateAlertRuleRequest {
	s.Condition = v
	return s
}

func (s *UpdateAlertRuleRequest) SetDisplayName(v string) *UpdateAlertRuleRequest {
	s.DisplayName = &v
	return s
}

func (s *UpdateAlertRuleRequest) SetInterval(v int64) *UpdateAlertRuleRequest {
	s.Interval = &v
	return s
}

func (s *UpdateAlertRuleRequest) SetLabels(v map[string]*string) *UpdateAlertRuleRequest {
	s.Labels = v
	return s
}

func (s *UpdateAlertRuleRequest) SetLevel(v string) *UpdateAlertRuleRequest {
	s.Level = &v
	return s
}

func (s *UpdateAlertRuleRequest) SetMessage(v string) *UpdateAlertRuleRequest {
	s.Message = &v
	return s
}

func (s *UpdateAlertRuleRequest) SetQuery(v *AlertRuleQuery) *UpdateAlertRuleRequest {
	s.Query = v
	return s
}

func (s *UpdateAlertRuleRequest) SetSend(v *AlertRuleSend) *UpdateAlertRuleRequest {
	s.Send = v
	return s
}

func (s *UpdateAlertRuleRequest) SetPartitionKey(v string) *UpdateAlertRuleRequest {
	s.PartitionKey = &v
	return s
}

func (s *UpdateAlertRuleRequest) Validate() error {
	if s.Condition != nil {
		if err := s.Condition.Validate(); err != nil {
			return err
		}
	}
	if s.Query != nil {
		if err := s.Query.Validate(); err != nil {
			return err
		}
	}
	if s.Send != nil {
		if err := s.Send.Validate(); err != nil {
			return err
		}
	}
	return nil
}
