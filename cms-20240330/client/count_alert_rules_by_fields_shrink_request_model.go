// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCountAlertRulesByFieldsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizSource(v string) *CountAlertRulesByFieldsShrinkRequest
	GetBizSource() *string
	SetDatasourceType(v string) *CountAlertRulesByFieldsShrinkRequest
	GetDatasourceType() *string
	SetDisplayNameKeyWord(v string) *CountAlertRulesByFieldsShrinkRequest
	GetDisplayNameKeyWord() *string
	SetEnabled(v bool) *CountAlertRulesByFieldsShrinkRequest
	GetEnabled() *bool
	SetFieldListShrink(v string) *CountAlertRulesByFieldsShrinkRequest
	GetFieldListShrink() *string
	SetLabelFilterShrink(v string) *CountAlertRulesByFieldsShrinkRequest
	GetLabelFilterShrink() *string
	SetNotificationFilterShrink(v string) *CountAlertRulesByFieldsShrinkRequest
	GetNotificationFilterShrink() *string
	SetObserveResourceGlobalScope(v bool) *CountAlertRulesByFieldsShrinkRequest
	GetObserveResourceGlobalScope() *bool
	SetObserveResourceInstanceId(v string) *CountAlertRulesByFieldsShrinkRequest
	GetObserveResourceInstanceId() *string
	SetObserveResourceType(v string) *CountAlertRulesByFieldsShrinkRequest
	GetObserveResourceType() *string
	SetSeverityLevels(v string) *CountAlertRulesByFieldsShrinkRequest
	GetSeverityLevels() *string
	SetStatus(v string) *CountAlertRulesByFieldsShrinkRequest
	GetStatus() *string
	SetWorkspace(v string) *CountAlertRulesByFieldsShrinkRequest
	GetWorkspace() *string
}

type CountAlertRulesByFieldsShrinkRequest struct {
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
	FieldListShrink *string `json:"fieldList,omitempty" xml:"fieldList,omitempty"`
	// The filter condition for rule tags.
	LabelFilterShrink *string `json:"labelFilter,omitempty" xml:"labelFilter,omitempty"`
	// The filter list for notification recipients.
	NotificationFilterShrink *string `json:"notificationFilter,omitempty" xml:"notificationFilter,omitempty"`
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

func (s CountAlertRulesByFieldsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CountAlertRulesByFieldsShrinkRequest) GoString() string {
	return s.String()
}

func (s *CountAlertRulesByFieldsShrinkRequest) GetBizSource() *string {
	return s.BizSource
}

func (s *CountAlertRulesByFieldsShrinkRequest) GetDatasourceType() *string {
	return s.DatasourceType
}

func (s *CountAlertRulesByFieldsShrinkRequest) GetDisplayNameKeyWord() *string {
	return s.DisplayNameKeyWord
}

func (s *CountAlertRulesByFieldsShrinkRequest) GetEnabled() *bool {
	return s.Enabled
}

func (s *CountAlertRulesByFieldsShrinkRequest) GetFieldListShrink() *string {
	return s.FieldListShrink
}

func (s *CountAlertRulesByFieldsShrinkRequest) GetLabelFilterShrink() *string {
	return s.LabelFilterShrink
}

func (s *CountAlertRulesByFieldsShrinkRequest) GetNotificationFilterShrink() *string {
	return s.NotificationFilterShrink
}

func (s *CountAlertRulesByFieldsShrinkRequest) GetObserveResourceGlobalScope() *bool {
	return s.ObserveResourceGlobalScope
}

func (s *CountAlertRulesByFieldsShrinkRequest) GetObserveResourceInstanceId() *string {
	return s.ObserveResourceInstanceId
}

func (s *CountAlertRulesByFieldsShrinkRequest) GetObserveResourceType() *string {
	return s.ObserveResourceType
}

func (s *CountAlertRulesByFieldsShrinkRequest) GetSeverityLevels() *string {
	return s.SeverityLevels
}

func (s *CountAlertRulesByFieldsShrinkRequest) GetStatus() *string {
	return s.Status
}

func (s *CountAlertRulesByFieldsShrinkRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *CountAlertRulesByFieldsShrinkRequest) SetBizSource(v string) *CountAlertRulesByFieldsShrinkRequest {
	s.BizSource = &v
	return s
}

func (s *CountAlertRulesByFieldsShrinkRequest) SetDatasourceType(v string) *CountAlertRulesByFieldsShrinkRequest {
	s.DatasourceType = &v
	return s
}

func (s *CountAlertRulesByFieldsShrinkRequest) SetDisplayNameKeyWord(v string) *CountAlertRulesByFieldsShrinkRequest {
	s.DisplayNameKeyWord = &v
	return s
}

func (s *CountAlertRulesByFieldsShrinkRequest) SetEnabled(v bool) *CountAlertRulesByFieldsShrinkRequest {
	s.Enabled = &v
	return s
}

func (s *CountAlertRulesByFieldsShrinkRequest) SetFieldListShrink(v string) *CountAlertRulesByFieldsShrinkRequest {
	s.FieldListShrink = &v
	return s
}

func (s *CountAlertRulesByFieldsShrinkRequest) SetLabelFilterShrink(v string) *CountAlertRulesByFieldsShrinkRequest {
	s.LabelFilterShrink = &v
	return s
}

func (s *CountAlertRulesByFieldsShrinkRequest) SetNotificationFilterShrink(v string) *CountAlertRulesByFieldsShrinkRequest {
	s.NotificationFilterShrink = &v
	return s
}

func (s *CountAlertRulesByFieldsShrinkRequest) SetObserveResourceGlobalScope(v bool) *CountAlertRulesByFieldsShrinkRequest {
	s.ObserveResourceGlobalScope = &v
	return s
}

func (s *CountAlertRulesByFieldsShrinkRequest) SetObserveResourceInstanceId(v string) *CountAlertRulesByFieldsShrinkRequest {
	s.ObserveResourceInstanceId = &v
	return s
}

func (s *CountAlertRulesByFieldsShrinkRequest) SetObserveResourceType(v string) *CountAlertRulesByFieldsShrinkRequest {
	s.ObserveResourceType = &v
	return s
}

func (s *CountAlertRulesByFieldsShrinkRequest) SetSeverityLevels(v string) *CountAlertRulesByFieldsShrinkRequest {
	s.SeverityLevels = &v
	return s
}

func (s *CountAlertRulesByFieldsShrinkRequest) SetStatus(v string) *CountAlertRulesByFieldsShrinkRequest {
	s.Status = &v
	return s
}

func (s *CountAlertRulesByFieldsShrinkRequest) SetWorkspace(v string) *CountAlertRulesByFieldsShrinkRequest {
	s.Workspace = &v
	return s
}

func (s *CountAlertRulesByFieldsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
