// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAlertRulesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertRuleIdsShrink(v string) *DeleteAlertRulesShrinkRequest
	GetAlertRuleIdsShrink() *string
	SetPartitionKey(v string) *DeleteAlertRulesShrinkRequest
	GetPartitionKey() *string
}

type DeleteAlertRulesShrinkRequest struct {
	// The list of alert rule IDs.
	//
	// This parameter is required.
	AlertRuleIdsShrink *string `json:"alertRuleIds,omitempty" xml:"alertRuleIds,omitempty"`
	// The partition key of the alert rules to delete. If you specify a partition key, the operation searches for and deletes the rules within the partition based on the alertRuleIds parameter. If you omit this parameter, the operation searches for the rules to delete based on the alertRuleIds parameter.
	//
	// example:
	//
	// it-pk-20260115T093000
	PartitionKey *string `json:"partitionKey,omitempty" xml:"partitionKey,omitempty"`
}

func (s DeleteAlertRulesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAlertRulesShrinkRequest) GoString() string {
	return s.String()
}

func (s *DeleteAlertRulesShrinkRequest) GetAlertRuleIdsShrink() *string {
	return s.AlertRuleIdsShrink
}

func (s *DeleteAlertRulesShrinkRequest) GetPartitionKey() *string {
	return s.PartitionKey
}

func (s *DeleteAlertRulesShrinkRequest) SetAlertRuleIdsShrink(v string) *DeleteAlertRulesShrinkRequest {
	s.AlertRuleIdsShrink = &v
	return s
}

func (s *DeleteAlertRulesShrinkRequest) SetPartitionKey(v string) *DeleteAlertRulesShrinkRequest {
	s.PartitionKey = &v
	return s
}

func (s *DeleteAlertRulesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
