// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSyncAlertRulesByGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*SyncAlertRulesByGroupResponseBodyData) *SyncAlertRulesByGroupResponseBody
	GetData() []*SyncAlertRulesByGroupResponseBodyData
	SetRequestId(v string) *SyncAlertRulesByGroupResponseBody
	GetRequestId() *string
}

type SyncAlertRulesByGroupResponseBody struct {
	// The list of alert rules that are created or updated in the current synchronization.
	Data []*SyncAlertRulesByGroupResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// Id of the request
	//
	// example:
	//
	// C9A183F2-8B73-4216-A6B3-5AD21F679B40
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s SyncAlertRulesByGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SyncAlertRulesByGroupResponseBody) GoString() string {
	return s.String()
}

func (s *SyncAlertRulesByGroupResponseBody) GetData() []*SyncAlertRulesByGroupResponseBodyData {
	return s.Data
}

func (s *SyncAlertRulesByGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SyncAlertRulesByGroupResponseBody) SetData(v []*SyncAlertRulesByGroupResponseBodyData) *SyncAlertRulesByGroupResponseBody {
	s.Data = v
	return s
}

func (s *SyncAlertRulesByGroupResponseBody) SetRequestId(v string) *SyncAlertRulesByGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *SyncAlertRulesByGroupResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SyncAlertRulesByGroupResponseBodyData struct {
	// The unique identifier of the alert rule.
	//
	// example:
	//
	// 3b78c862-a4d9-4e68-9e05-1c6d8ef29837
	AlertRuleId *string `json:"alertRuleId,omitempty" xml:"alertRuleId,omitempty"`
	// The display name of the alert rule in the synchronization result.
	//
	// example:
	//
	// cpu-usage-high
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The enabling status of the alert rule after synchronization. A value of `true` indicates that the rule is enabled. A value of `false` indicates that the rule is disabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The name of the group to which the alert rule belongs.
	//
	// example:
	//
	// demo-cpu
	Group *string `json:"group,omitempty" xml:"group,omitempty"`
	// The severity level of the alert rule. For example, `WARNING` indicates a warning alert.
	//
	// example:
	//
	// WARNING
	Level *string `json:"level,omitempty" xml:"level,omitempty"`
	// The status of the alert rule. The initial status of a newly created rule is `Ok`.
	//
	// example:
	//
	// Ok
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s SyncAlertRulesByGroupResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s SyncAlertRulesByGroupResponseBodyData) GoString() string {
	return s.String()
}

func (s *SyncAlertRulesByGroupResponseBodyData) GetAlertRuleId() *string {
	return s.AlertRuleId
}

func (s *SyncAlertRulesByGroupResponseBodyData) GetDisplayName() *string {
	return s.DisplayName
}

func (s *SyncAlertRulesByGroupResponseBodyData) GetEnabled() *bool {
	return s.Enabled
}

func (s *SyncAlertRulesByGroupResponseBodyData) GetGroup() *string {
	return s.Group
}

func (s *SyncAlertRulesByGroupResponseBodyData) GetLevel() *string {
	return s.Level
}

func (s *SyncAlertRulesByGroupResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *SyncAlertRulesByGroupResponseBodyData) SetAlertRuleId(v string) *SyncAlertRulesByGroupResponseBodyData {
	s.AlertRuleId = &v
	return s
}

func (s *SyncAlertRulesByGroupResponseBodyData) SetDisplayName(v string) *SyncAlertRulesByGroupResponseBodyData {
	s.DisplayName = &v
	return s
}

func (s *SyncAlertRulesByGroupResponseBodyData) SetEnabled(v bool) *SyncAlertRulesByGroupResponseBodyData {
	s.Enabled = &v
	return s
}

func (s *SyncAlertRulesByGroupResponseBodyData) SetGroup(v string) *SyncAlertRulesByGroupResponseBodyData {
	s.Group = &v
	return s
}

func (s *SyncAlertRulesByGroupResponseBodyData) SetLevel(v string) *SyncAlertRulesByGroupResponseBodyData {
	s.Level = &v
	return s
}

func (s *SyncAlertRulesByGroupResponseBodyData) SetStatus(v string) *SyncAlertRulesByGroupResponseBodyData {
	s.Status = &v
	return s
}

func (s *SyncAlertRulesByGroupResponseBodyData) Validate() error {
	return dara.Validate(s)
}
