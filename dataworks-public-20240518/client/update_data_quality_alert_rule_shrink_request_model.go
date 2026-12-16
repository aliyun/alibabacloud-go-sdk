// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDataQualityAlertRuleShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCondition(v string) *UpdateDataQualityAlertRuleShrinkRequest
	GetCondition() *string
	SetId(v int64) *UpdateDataQualityAlertRuleShrinkRequest
	GetId() *int64
	SetNotificationShrink(v string) *UpdateDataQualityAlertRuleShrinkRequest
	GetNotificationShrink() *string
	SetProjectId(v int64) *UpdateDataQualityAlertRuleShrinkRequest
	GetProjectId() *int64
	SetTargetShrink(v string) *UpdateDataQualityAlertRuleShrinkRequest
	GetTargetShrink() *string
}

type UpdateDataQualityAlertRuleShrinkRequest struct {
	// The alert condition of the data quality monitoring alert rule.
	//
	// example:
	//
	// results.any { r -> r.status == \"fail\" && r.rule.severity == \"High\" }
	Condition *string `json:"Condition,omitempty" xml:"Condition,omitempty"`
	// The ID of the data quality monitoring alert rule. You can obtain the ID from the `PageInfo.DataQualityAlertRules[].Id` parameter returned by the [ListDataQualityAlertRules](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListDataQualityAlertRules) operation.
	//
	// example:
	//
	// 105412
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The alert notification configuration.
	NotificationShrink *string `json:"Notification,omitempty" xml:"Notification,omitempty"`
	// The ID of the DataWorks workspace.
	//
	// example:
	//
	// 1000
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The target of the data quality monitoring alert rule.
	TargetShrink *string `json:"Target,omitempty" xml:"Target,omitempty"`
}

func (s UpdateDataQualityAlertRuleShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataQualityAlertRuleShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateDataQualityAlertRuleShrinkRequest) GetCondition() *string {
	return s.Condition
}

func (s *UpdateDataQualityAlertRuleShrinkRequest) GetId() *int64 {
	return s.Id
}

func (s *UpdateDataQualityAlertRuleShrinkRequest) GetNotificationShrink() *string {
	return s.NotificationShrink
}

func (s *UpdateDataQualityAlertRuleShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *UpdateDataQualityAlertRuleShrinkRequest) GetTargetShrink() *string {
	return s.TargetShrink
}

func (s *UpdateDataQualityAlertRuleShrinkRequest) SetCondition(v string) *UpdateDataQualityAlertRuleShrinkRequest {
	s.Condition = &v
	return s
}

func (s *UpdateDataQualityAlertRuleShrinkRequest) SetId(v int64) *UpdateDataQualityAlertRuleShrinkRequest {
	s.Id = &v
	return s
}

func (s *UpdateDataQualityAlertRuleShrinkRequest) SetNotificationShrink(v string) *UpdateDataQualityAlertRuleShrinkRequest {
	s.NotificationShrink = &v
	return s
}

func (s *UpdateDataQualityAlertRuleShrinkRequest) SetProjectId(v int64) *UpdateDataQualityAlertRuleShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *UpdateDataQualityAlertRuleShrinkRequest) SetTargetShrink(v string) *UpdateDataQualityAlertRuleShrinkRequest {
	s.TargetShrink = &v
	return s
}

func (s *UpdateDataQualityAlertRuleShrinkRequest) Validate() error {
	return dara.Validate(s)
}
