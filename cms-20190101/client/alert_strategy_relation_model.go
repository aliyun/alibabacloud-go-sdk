// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertStrategyRelation interface {
	dara.Model
	String() string
	GoString() string
	SetAlertName(v string) *AlertStrategyRelation
	GetAlertName() *string
	SetStrategyUuid(v string) *AlertStrategyRelation
	GetStrategyUuid() *string
}

type AlertStrategyRelation struct {
	// The name of the alert rule.
	//
	// example:
	//
	// ecs-demo-cpu-001
	AlertName *string `json:"AlertName,omitempty" xml:"AlertName,omitempty"`
	// The UUID of the notification policy.
	//
	// example:
	//
	// a85cf0de7b5042cf91e368c97b026be4
	StrategyUuid *string `json:"StrategyUuid,omitempty" xml:"StrategyUuid,omitempty"`
}

func (s AlertStrategyRelation) String() string {
	return dara.Prettify(s)
}

func (s AlertStrategyRelation) GoString() string {
	return s.String()
}

func (s *AlertStrategyRelation) GetAlertName() *string {
	return s.AlertName
}

func (s *AlertStrategyRelation) GetStrategyUuid() *string {
	return s.StrategyUuid
}

func (s *AlertStrategyRelation) SetAlertName(v string) *AlertStrategyRelation {
	s.AlertName = &v
	return s
}

func (s *AlertStrategyRelation) SetStrategyUuid(v string) *AlertStrategyRelation {
	s.StrategyUuid = &v
	return s
}

func (s *AlertStrategyRelation) Validate() error {
	return dara.Validate(s)
}
