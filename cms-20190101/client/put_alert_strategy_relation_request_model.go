// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPutAlertStrategyRelationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertName(v string) *PutAlertStrategyRelationRequest
	GetAlertName() *string
	SetRegionId(v string) *PutAlertStrategyRelationRequest
	GetRegionId() *string
	SetStrategyUuid(v string) *PutAlertStrategyRelationRequest
	GetStrategyUuid() *string
}

type PutAlertStrategyRelationRequest struct {
	// example:
	//
	// c2d519a4-82ef-4fa3-9b76-6d89e2af3147
	AlertName *string `json:"AlertName,omitempty" xml:"AlertName,omitempty"`
	RegionId  *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// example:
	//
	// a85cf0de7b5042cf91e368c97b026be4
	StrategyUuid *string `json:"StrategyUuid,omitempty" xml:"StrategyUuid,omitempty"`
}

func (s PutAlertStrategyRelationRequest) String() string {
	return dara.Prettify(s)
}

func (s PutAlertStrategyRelationRequest) GoString() string {
	return s.String()
}

func (s *PutAlertStrategyRelationRequest) GetAlertName() *string {
	return s.AlertName
}

func (s *PutAlertStrategyRelationRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *PutAlertStrategyRelationRequest) GetStrategyUuid() *string {
	return s.StrategyUuid
}

func (s *PutAlertStrategyRelationRequest) SetAlertName(v string) *PutAlertStrategyRelationRequest {
	s.AlertName = &v
	return s
}

func (s *PutAlertStrategyRelationRequest) SetRegionId(v string) *PutAlertStrategyRelationRequest {
	s.RegionId = &v
	return s
}

func (s *PutAlertStrategyRelationRequest) SetStrategyUuid(v string) *PutAlertStrategyRelationRequest {
	s.StrategyUuid = &v
	return s
}

func (s *PutAlertStrategyRelationRequest) Validate() error {
	return dara.Validate(s)
}
