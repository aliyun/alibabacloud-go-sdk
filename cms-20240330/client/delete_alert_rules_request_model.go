// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAlertRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertRuleIds(v []*string) *DeleteAlertRulesRequest
	GetAlertRuleIds() []*string
	SetPartitionKey(v string) *DeleteAlertRulesRequest
	GetPartitionKey() *string
}

type DeleteAlertRulesRequest struct {
	// The list of alert rule IDs.
	//
	// This parameter is required.
	AlertRuleIds []*string `json:"alertRuleIds,omitempty" xml:"alertRuleIds,omitempty" type:"Repeated"`
	// The partition key of the alert rules to delete. If you specify a partition key, the operation searches for and deletes the rules within the partition based on the alertRuleIds parameter. If you omit this parameter, the operation searches for the rules to delete based on the alertRuleIds parameter.
	//
	// example:
	//
	// it-pk-20260115T093000
	PartitionKey *string `json:"partitionKey,omitempty" xml:"partitionKey,omitempty"`
}

func (s DeleteAlertRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAlertRulesRequest) GoString() string {
	return s.String()
}

func (s *DeleteAlertRulesRequest) GetAlertRuleIds() []*string {
	return s.AlertRuleIds
}

func (s *DeleteAlertRulesRequest) GetPartitionKey() *string {
	return s.PartitionKey
}

func (s *DeleteAlertRulesRequest) SetAlertRuleIds(v []*string) *DeleteAlertRulesRequest {
	s.AlertRuleIds = v
	return s
}

func (s *DeleteAlertRulesRequest) SetPartitionKey(v string) *DeleteAlertRulesRequest {
	s.PartitionKey = &v
	return s
}

func (s *DeleteAlertRulesRequest) Validate() error {
	return dara.Validate(s)
}
