// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSyncAlertRulesByGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizSource(v string) *SyncAlertRulesByGroupRequest
	GetBizSource() *string
	SetDatasource(v *AlertRuleDataSource) *SyncAlertRulesByGroupRequest
	GetDatasource() *AlertRuleDataSource
	SetGroup(v string) *SyncAlertRulesByGroupRequest
	GetGroup() *string
	SetRules(v []*SyncAlertRulesByGroupRequestRules) *SyncAlertRulesByGroupRequest
	GetRules() []*SyncAlertRulesByGroupRequestRules
	SetWorkspace(v string) *SyncAlertRulesByGroupRequest
	GetWorkspace() *string
}

type SyncAlertRulesByGroupRequest struct {
	// The business source (monitoring type) and the identifier of the rule business source. This value is consistent with the app code in CloudMonitor 2.0. If you do not specify this parameter, the system attempts to obtain the value from labels._cms_app_name.
	//
	// example:
	//
	// managed_service_for_prometheus
	BizSource *string `json:"bizSource,omitempty" xml:"bizSource,omitempty"`
	// Rules in the rules list often share the same data source. In this case, you can specify the datasource config in the top-level datasource field instead of specifying it in each rule. This is an object type. For details about each field, see the datasource.	- field descriptions.
	Datasource *AlertRuleDataSource `json:"datasource,omitempty" xml:"datasource,omitempty"`
	// The group to which the rules belong. A group is the minimum unit for batch rule synchronization. The displayName of an alert rule must be unique within the same group under the same userId. The API uses userId+group+rule.displayName to determine whether each rule provided in the rules parameter should be created, updated, or deleted.
	//
	// This parameter is required.
	//
	// example:
	//
	// demo-cpu
	Group *string `json:"group,omitempty" xml:"group,omitempty"`
	// The list of alert rule objects for the batch synchronization operation. These alert rules must belong to the same group. The API compares all rules under the group with the rules list parameter to ensure that after the call, the rule configurations in the group under the userId are synchronized with the rules parameter:
	//
	// ● Create: If a rule exists in the rules list but not in the database, it is created.
	//
	// ● Update: If a rule exists in both the rules list and the database, it is updated.
	//
	// ● Delete: If a rule does not exist in the rules list but exists in the database, it is deleted.
	//
	// The preceding actions use the passed userId+group+rule.displayName as the unique identifier of the rule.
	//
	// rules is a list of objects. For detailed properties of the rule objects, see the rule.	- field descriptions.
	//
	// The number of rules in a group cannot exceed 50.
	Rules []*SyncAlertRulesByGroupRequestRules `json:"rules,omitempty" xml:"rules,omitempty" type:"Repeated"`
	// The ID of the workspace to which the rules belong. If you do not specify this parameter, the default workspace is used. The naming convention for the default workspace is default-cms-userId-regionId.
	//
	// example:
	//
	// default-cms-1234567890123456-ap-southeast-1
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s SyncAlertRulesByGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s SyncAlertRulesByGroupRequest) GoString() string {
	return s.String()
}

func (s *SyncAlertRulesByGroupRequest) GetBizSource() *string {
	return s.BizSource
}

func (s *SyncAlertRulesByGroupRequest) GetDatasource() *AlertRuleDataSource {
	return s.Datasource
}

func (s *SyncAlertRulesByGroupRequest) GetGroup() *string {
	return s.Group
}

func (s *SyncAlertRulesByGroupRequest) GetRules() []*SyncAlertRulesByGroupRequestRules {
	return s.Rules
}

func (s *SyncAlertRulesByGroupRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *SyncAlertRulesByGroupRequest) SetBizSource(v string) *SyncAlertRulesByGroupRequest {
	s.BizSource = &v
	return s
}

func (s *SyncAlertRulesByGroupRequest) SetDatasource(v *AlertRuleDataSource) *SyncAlertRulesByGroupRequest {
	s.Datasource = v
	return s
}

func (s *SyncAlertRulesByGroupRequest) SetGroup(v string) *SyncAlertRulesByGroupRequest {
	s.Group = &v
	return s
}

func (s *SyncAlertRulesByGroupRequest) SetRules(v []*SyncAlertRulesByGroupRequestRules) *SyncAlertRulesByGroupRequest {
	s.Rules = v
	return s
}

func (s *SyncAlertRulesByGroupRequest) SetWorkspace(v string) *SyncAlertRulesByGroupRequest {
	s.Workspace = &v
	return s
}

func (s *SyncAlertRulesByGroupRequest) Validate() error {
	if s.Datasource != nil {
		if err := s.Datasource.Validate(); err != nil {
			return err
		}
	}
	if s.Rules != nil {
		for _, item := range s.Rules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SyncAlertRulesByGroupRequestRules struct {
	// The annotations of the rule. The key is the annotation key and the value is the annotation value.
	//
	// example:
	//
	// {"description":"The CPU usage remains high"}
	Annotations map[string]*string `json:"annotations,omitempty" xml:"annotations,omitempty"`
	// The cause of the alert rule.
	Condition *AlertRuleCondition `json:"condition,omitempty" xml:"condition,omitempty"`
	// The datasource config used by this rule. If no separate data source is configured for the rule, the shared data source provided in the request body is used.
	Datasource *AlertRuleDataSource `json:"datasource,omitempty" xml:"datasource,omitempty"`
	// The display name of the alert rule, which is used to match existing rules in the same group during synchronization.
	//
	// This parameter is required.
	//
	// example:
	//
	// cpu-usage-high
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Specifies whether to enable the alert rule. A value of `true` indicates that the rule is enabled. A value of `false` indicates that the rule is disabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The alert check interval. Unit: seconds.
	//
	// example:
	//
	// 60
	Interval *int64 `json:"interval,omitempty" xml:"interval,omitempty"`
	// The labels of the rule. The key is the label key and the value is the label value. When you query rules, you can use labels to filter the rule list.
	//
	// example:
	//
	// {"env":"prod"}
	Labels map[string]*string `json:"labels,omitempty" xml:"labels,omitempty"`
	// The severity level of the alert. Common values include `CRITICAL`, `ERROR`, `WARNING`, and `INFO`.
	//
	// example:
	//
	// WARNING
	Level *string `json:"level,omitempty" xml:"level,omitempty"`
	// The alert message used when the alert rule is triggered.
	//
	// example:
	//
	// The CPU usage remains high
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The query configuration of the rule, which is used to obtain the data required to determine whether to trigger the alert.
	//
	// This parameter is required.
	Query *AlertRuleQuery `json:"query,omitempty" xml:"query,omitempty"`
	// The alert notification configuration of the rule.
	Send *AlertRuleSend `json:"send,omitempty" xml:"send,omitempty"`
}

func (s SyncAlertRulesByGroupRequestRules) String() string {
	return dara.Prettify(s)
}

func (s SyncAlertRulesByGroupRequestRules) GoString() string {
	return s.String()
}

func (s *SyncAlertRulesByGroupRequestRules) GetAnnotations() map[string]*string {
	return s.Annotations
}

func (s *SyncAlertRulesByGroupRequestRules) GetCondition() *AlertRuleCondition {
	return s.Condition
}

func (s *SyncAlertRulesByGroupRequestRules) GetDatasource() *AlertRuleDataSource {
	return s.Datasource
}

func (s *SyncAlertRulesByGroupRequestRules) GetDisplayName() *string {
	return s.DisplayName
}

func (s *SyncAlertRulesByGroupRequestRules) GetEnabled() *bool {
	return s.Enabled
}

func (s *SyncAlertRulesByGroupRequestRules) GetInterval() *int64 {
	return s.Interval
}

func (s *SyncAlertRulesByGroupRequestRules) GetLabels() map[string]*string {
	return s.Labels
}

func (s *SyncAlertRulesByGroupRequestRules) GetLevel() *string {
	return s.Level
}

func (s *SyncAlertRulesByGroupRequestRules) GetMessage() *string {
	return s.Message
}

func (s *SyncAlertRulesByGroupRequestRules) GetQuery() *AlertRuleQuery {
	return s.Query
}

func (s *SyncAlertRulesByGroupRequestRules) GetSend() *AlertRuleSend {
	return s.Send
}

func (s *SyncAlertRulesByGroupRequestRules) SetAnnotations(v map[string]*string) *SyncAlertRulesByGroupRequestRules {
	s.Annotations = v
	return s
}

func (s *SyncAlertRulesByGroupRequestRules) SetCondition(v *AlertRuleCondition) *SyncAlertRulesByGroupRequestRules {
	s.Condition = v
	return s
}

func (s *SyncAlertRulesByGroupRequestRules) SetDatasource(v *AlertRuleDataSource) *SyncAlertRulesByGroupRequestRules {
	s.Datasource = v
	return s
}

func (s *SyncAlertRulesByGroupRequestRules) SetDisplayName(v string) *SyncAlertRulesByGroupRequestRules {
	s.DisplayName = &v
	return s
}

func (s *SyncAlertRulesByGroupRequestRules) SetEnabled(v bool) *SyncAlertRulesByGroupRequestRules {
	s.Enabled = &v
	return s
}

func (s *SyncAlertRulesByGroupRequestRules) SetInterval(v int64) *SyncAlertRulesByGroupRequestRules {
	s.Interval = &v
	return s
}

func (s *SyncAlertRulesByGroupRequestRules) SetLabels(v map[string]*string) *SyncAlertRulesByGroupRequestRules {
	s.Labels = v
	return s
}

func (s *SyncAlertRulesByGroupRequestRules) SetLevel(v string) *SyncAlertRulesByGroupRequestRules {
	s.Level = &v
	return s
}

func (s *SyncAlertRulesByGroupRequestRules) SetMessage(v string) *SyncAlertRulesByGroupRequestRules {
	s.Message = &v
	return s
}

func (s *SyncAlertRulesByGroupRequestRules) SetQuery(v *AlertRuleQuery) *SyncAlertRulesByGroupRequestRules {
	s.Query = v
	return s
}

func (s *SyncAlertRulesByGroupRequestRules) SetSend(v *AlertRuleSend) *SyncAlertRulesByGroupRequestRules {
	s.Send = v
	return s
}

func (s *SyncAlertRulesByGroupRequestRules) Validate() error {
	if s.Condition != nil {
		if err := s.Condition.Validate(); err != nil {
			return err
		}
	}
	if s.Datasource != nil {
		if err := s.Datasource.Validate(); err != nil {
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
