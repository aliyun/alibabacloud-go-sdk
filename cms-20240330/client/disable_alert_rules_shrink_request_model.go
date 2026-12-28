// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableAlertRulesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertRuleIdsShrink(v string) *DisableAlertRulesShrinkRequest
	GetAlertRuleIdsShrink() *string
	SetPartitionKey(v string) *DisableAlertRulesShrinkRequest
	GetPartitionKey() *string
}

type DisableAlertRulesShrinkRequest struct {
	// The list of alert rule IDs.
	//
	// This parameter is required.
	AlertRuleIdsShrink *string `json:"alertRuleIds,omitempty" xml:"alertRuleIds,omitempty"`
	// The partition key of the target alert rules. If you specify a partition key, the operation searches for the rules to disable by alert rule ID and partition key. If you omit or leave this parameter empty, the operation searches for the rules by alert rule ID.
	//
	// example:
	//
	// it-pk-20261201T093000
	PartitionKey *string `json:"partitionKey,omitempty" xml:"partitionKey,omitempty"`
}

func (s DisableAlertRulesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableAlertRulesShrinkRequest) GoString() string {
	return s.String()
}

func (s *DisableAlertRulesShrinkRequest) GetAlertRuleIdsShrink() *string {
	return s.AlertRuleIdsShrink
}

func (s *DisableAlertRulesShrinkRequest) GetPartitionKey() *string {
	return s.PartitionKey
}

func (s *DisableAlertRulesShrinkRequest) SetAlertRuleIdsShrink(v string) *DisableAlertRulesShrinkRequest {
	s.AlertRuleIdsShrink = &v
	return s
}

func (s *DisableAlertRulesShrinkRequest) SetPartitionKey(v string) *DisableAlertRulesShrinkRequest {
	s.PartitionKey = &v
	return s
}

func (s *DisableAlertRulesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
