// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAlertStrategyRelationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertName(v string) *DeleteAlertStrategyRelationRequest
	GetAlertName() *string
	SetRegionId(v string) *DeleteAlertStrategyRelationRequest
	GetRegionId() *string
}

type DeleteAlertStrategyRelationRequest struct {
	// The name of the alert to be dissociated from the notification policy.
	//
	// example:
	//
	// ecs-demo-cpu-001
	AlertName *string `json:"AlertName,omitempty" xml:"AlertName,omitempty"`
	RegionId  *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DeleteAlertStrategyRelationRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAlertStrategyRelationRequest) GoString() string {
	return s.String()
}

func (s *DeleteAlertStrategyRelationRequest) GetAlertName() *string {
	return s.AlertName
}

func (s *DeleteAlertStrategyRelationRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DeleteAlertStrategyRelationRequest) SetAlertName(v string) *DeleteAlertStrategyRelationRequest {
	s.AlertName = &v
	return s
}

func (s *DeleteAlertStrategyRelationRequest) SetRegionId(v string) *DeleteAlertStrategyRelationRequest {
	s.RegionId = &v
	return s
}

func (s *DeleteAlertStrategyRelationRequest) Validate() error {
	return dara.Validate(s)
}
