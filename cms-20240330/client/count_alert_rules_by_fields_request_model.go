// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCountAlertRulesByFieldsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizSource(v string) *CountAlertRulesByFieldsRequest
	GetBizSource() *string
	SetDatasourceType(v string) *CountAlertRulesByFieldsRequest
	GetDatasourceType() *string
	SetDisplayNameKeyWord(v string) *CountAlertRulesByFieldsRequest
	GetDisplayNameKeyWord() *string
	SetEnabled(v bool) *CountAlertRulesByFieldsRequest
	GetEnabled() *bool
	SetFieldList(v []*string) *CountAlertRulesByFieldsRequest
	GetFieldList() []*string
	SetLabelFilter(v *AlertRuleLabelFilter) *CountAlertRulesByFieldsRequest
	GetLabelFilter() *AlertRuleLabelFilter
	SetNotificationFilter(v *AlertRuleNotificationFilter) *CountAlertRulesByFieldsRequest
	GetNotificationFilter() *AlertRuleNotificationFilter
	SetObserveResourceGlobalScope(v bool) *CountAlertRulesByFieldsRequest
	GetObserveResourceGlobalScope() *bool
	SetObserveResourceInstanceId(v string) *CountAlertRulesByFieldsRequest
	GetObserveResourceInstanceId() *string
	SetObserveResourceType(v string) *CountAlertRulesByFieldsRequest
	GetObserveResourceType() *string
	SetSeverityLevels(v string) *CountAlertRulesByFieldsRequest
	GetSeverityLevels() *string
	SetStatus(v string) *CountAlertRulesByFieldsRequest
	GetStatus() *string
	SetWorkspace(v string) *CountAlertRulesByFieldsRequest
	GetWorkspace() *string
}

type CountAlertRulesByFieldsRequest struct {
	// The business source, which is the monitoring type. The valid values are the same as the app codes in CloudMonitor 2.0.
	//
	// example:
	//
	// CMS_ENT
	BizSource *string `json:"bizSource,omitempty" xml:"bizSource,omitempty"`
	// Filters alert rules by data source type. For example, `ENTITY_DS` indicates an entity data source.
	//
	// example:
	//
	// ENTITY_DS
	DatasourceType *string `json:"datasourceType,omitempty" xml:"datasourceType,omitempty"`
	// The keyword contained in the display name of the rule.
	//
	// example:
	//
	// Container
	DisplayNameKeyWord *string `json:"displayNameKeyWord,omitempty" xml:"displayNameKeyWord,omitempty"`
	// Specifies whether the rule is enabled.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The names of the fields used for aggregation. Valid values: status, level, workspace, enabled, and bizSource.
	FieldList []*string `json:"fieldList,omitempty" xml:"fieldList,omitempty" type:"Repeated"`
	// The filter condition for rule tags.
	LabelFilter *AlertRuleLabelFilter `json:"labelFilter,omitempty" xml:"labelFilter,omitempty"`
	// The filter list for notification recipients.
	NotificationFilter *AlertRuleNotificationFilter `json:"notificationFilter,omitempty" xml:"notificationFilter,omitempty"`
	// Filters alert rules by the scope of monitored resources. A value of `true` includes only rules that monitor all resources. A value of `false` includes only rules that monitor specific resources, and you must also specify observeResourceInstanceId. If observeResourceInstanceId is specified, this parameter is processed as `false`.
	ObserveResourceGlobalScope *bool `json:"observeResourceGlobalScope,omitempty" xml:"observeResourceGlobalScope,omitempty"`
	// Filters alert rules by resource instance ID. If specified, only rules that do not monitor all resources and include this ID in the monitored resource list are included in the statistics.
	//
	// example:
	//
	// pc-j6ca1b2c3d4e5f6g7
	ObserveResourceInstanceId *string `json:"observeResourceInstanceId,omitempty" xml:"observeResourceInstanceId,omitempty"`
	// Filters alert rules by the type of monitored resources. For example, `acs.polardb.cluster` indicates a PolarDB cluster.
	//
	// example:
	//
	// acs.polardb.cluster
	ObserveResourceType *string `json:"observeResourceType,omitempty" xml:"observeResourceType,omitempty"`
	// Filters alert rules by the configured severity levels. Valid values: `CRITICAL`, `ERROR`, `WARNING`, and `INFO`. Separate multiple levels with commas (`,`). Rules that match any of the specified levels are included in the statistics.
	//
	// example:
	//
	// CRITICAL,ERROR
	SeverityLevels *string `json:"severityLevels,omitempty" xml:"severityLevels,omitempty"`
	// The status used to filter alert rules. Valid values: OK, ALARM, and NODATA.
	//
	// example:
	//
	// Ok
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The name of the workspace.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s CountAlertRulesByFieldsRequest) String() string {
	return dara.Prettify(s)
}

func (s CountAlertRulesByFieldsRequest) GoString() string {
	return s.String()
}

func (s *CountAlertRulesByFieldsRequest) GetBizSource() *string {
	return s.BizSource
}

func (s *CountAlertRulesByFieldsRequest) GetDatasourceType() *string {
	return s.DatasourceType
}

func (s *CountAlertRulesByFieldsRequest) GetDisplayNameKeyWord() *string {
	return s.DisplayNameKeyWord
}

func (s *CountAlertRulesByFieldsRequest) GetEnabled() *bool {
	return s.Enabled
}

func (s *CountAlertRulesByFieldsRequest) GetFieldList() []*string {
	return s.FieldList
}

func (s *CountAlertRulesByFieldsRequest) GetLabelFilter() *AlertRuleLabelFilter {
	return s.LabelFilter
}

func (s *CountAlertRulesByFieldsRequest) GetNotificationFilter() *AlertRuleNotificationFilter {
	return s.NotificationFilter
}

func (s *CountAlertRulesByFieldsRequest) GetObserveResourceGlobalScope() *bool {
	return s.ObserveResourceGlobalScope
}

func (s *CountAlertRulesByFieldsRequest) GetObserveResourceInstanceId() *string {
	return s.ObserveResourceInstanceId
}

func (s *CountAlertRulesByFieldsRequest) GetObserveResourceType() *string {
	return s.ObserveResourceType
}

func (s *CountAlertRulesByFieldsRequest) GetSeverityLevels() *string {
	return s.SeverityLevels
}

func (s *CountAlertRulesByFieldsRequest) GetStatus() *string {
	return s.Status
}

func (s *CountAlertRulesByFieldsRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *CountAlertRulesByFieldsRequest) SetBizSource(v string) *CountAlertRulesByFieldsRequest {
	s.BizSource = &v
	return s
}

func (s *CountAlertRulesByFieldsRequest) SetDatasourceType(v string) *CountAlertRulesByFieldsRequest {
	s.DatasourceType = &v
	return s
}

func (s *CountAlertRulesByFieldsRequest) SetDisplayNameKeyWord(v string) *CountAlertRulesByFieldsRequest {
	s.DisplayNameKeyWord = &v
	return s
}

func (s *CountAlertRulesByFieldsRequest) SetEnabled(v bool) *CountAlertRulesByFieldsRequest {
	s.Enabled = &v
	return s
}

func (s *CountAlertRulesByFieldsRequest) SetFieldList(v []*string) *CountAlertRulesByFieldsRequest {
	s.FieldList = v
	return s
}

func (s *CountAlertRulesByFieldsRequest) SetLabelFilter(v *AlertRuleLabelFilter) *CountAlertRulesByFieldsRequest {
	s.LabelFilter = v
	return s
}

func (s *CountAlertRulesByFieldsRequest) SetNotificationFilter(v *AlertRuleNotificationFilter) *CountAlertRulesByFieldsRequest {
	s.NotificationFilter = v
	return s
}

func (s *CountAlertRulesByFieldsRequest) SetObserveResourceGlobalScope(v bool) *CountAlertRulesByFieldsRequest {
	s.ObserveResourceGlobalScope = &v
	return s
}

func (s *CountAlertRulesByFieldsRequest) SetObserveResourceInstanceId(v string) *CountAlertRulesByFieldsRequest {
	s.ObserveResourceInstanceId = &v
	return s
}

func (s *CountAlertRulesByFieldsRequest) SetObserveResourceType(v string) *CountAlertRulesByFieldsRequest {
	s.ObserveResourceType = &v
	return s
}

func (s *CountAlertRulesByFieldsRequest) SetSeverityLevels(v string) *CountAlertRulesByFieldsRequest {
	s.SeverityLevels = &v
	return s
}

func (s *CountAlertRulesByFieldsRequest) SetStatus(v string) *CountAlertRulesByFieldsRequest {
	s.Status = &v
	return s
}

func (s *CountAlertRulesByFieldsRequest) SetWorkspace(v string) *CountAlertRulesByFieldsRequest {
	s.Workspace = &v
	return s
}

func (s *CountAlertRulesByFieldsRequest) Validate() error {
	if s.LabelFilter != nil {
		if err := s.LabelFilter.Validate(); err != nil {
			return err
		}
	}
	if s.NotificationFilter != nil {
		if err := s.NotificationFilter.Validate(); err != nil {
			return err
		}
	}
	return nil
}
