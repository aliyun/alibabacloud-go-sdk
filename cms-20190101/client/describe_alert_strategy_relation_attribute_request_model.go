// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAlertStrategyRelationAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertName(v string) *DescribeAlertStrategyRelationAttributeRequest
	GetAlertName() *string
	SetRegionId(v string) *DescribeAlertStrategyRelationAttributeRequest
	GetRegionId() *string
}

type DescribeAlertStrategyRelationAttributeRequest struct {
	// The name of the alert rule for which to query the association.
	//
	// example:
	//
	// ecs-demo-cpu-001
	AlertName *string `json:"AlertName,omitempty" xml:"AlertName,omitempty"`
	RegionId  *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DescribeAlertStrategyRelationAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAlertStrategyRelationAttributeRequest) GoString() string {
	return s.String()
}

func (s *DescribeAlertStrategyRelationAttributeRequest) GetAlertName() *string {
	return s.AlertName
}

func (s *DescribeAlertStrategyRelationAttributeRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeAlertStrategyRelationAttributeRequest) SetAlertName(v string) *DescribeAlertStrategyRelationAttributeRequest {
	s.AlertName = &v
	return s
}

func (s *DescribeAlertStrategyRelationAttributeRequest) SetRegionId(v string) *DescribeAlertStrategyRelationAttributeRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeAlertStrategyRelationAttributeRequest) Validate() error {
	return dara.Validate(s)
}
