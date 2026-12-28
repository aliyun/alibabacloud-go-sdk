// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableAlertRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertRuleIds(v []*string) *DisableAlertRulesRequest
	GetAlertRuleIds() []*string
	SetPartitionKey(v string) *DisableAlertRulesRequest
	GetPartitionKey() *string
}

type DisableAlertRulesRequest struct {
	// The list of alert rule IDs.
	//
	// This parameter is required.
	AlertRuleIds []*string `json:"alertRuleIds,omitempty" xml:"alertRuleIds,omitempty" type:"Repeated"`
	// The partition key of the target alert rules. If you specify a partition key, the operation searches for the rules to disable by alert rule ID and partition key. If you omit or leave this parameter empty, the operation searches for the rules by alert rule ID.
	//
	// example:
	//
	// it-pk-20261201T093000
	PartitionKey *string `json:"partitionKey,omitempty" xml:"partitionKey,omitempty"`
}

func (s DisableAlertRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableAlertRulesRequest) GoString() string {
	return s.String()
}

func (s *DisableAlertRulesRequest) GetAlertRuleIds() []*string {
	return s.AlertRuleIds
}

func (s *DisableAlertRulesRequest) GetPartitionKey() *string {
	return s.PartitionKey
}

func (s *DisableAlertRulesRequest) SetAlertRuleIds(v []*string) *DisableAlertRulesRequest {
	s.AlertRuleIds = v
	return s
}

func (s *DisableAlertRulesRequest) SetPartitionKey(v string) *DisableAlertRulesRequest {
	s.PartitionKey = &v
	return s
}

func (s *DisableAlertRulesRequest) Validate() error {
	return dara.Validate(s)
}
