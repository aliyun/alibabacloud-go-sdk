// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteQualityRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *DeleteQualityRuleRequest
	GetId() *int64
	SetInstanceId(v string) *DeleteQualityRuleRequest
	GetInstanceId() *string
}

type DeleteQualityRuleRequest struct {
	// The ID of the quality check rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// 5369
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Instance ID of the AICCS instance. You can obtain instance ID from the Artificial Intelligence Cloud Call Service console.
	//
	// This parameter is required.
	//
	// example:
	//
	// ccc_xp_pre***
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
}

func (s DeleteQualityRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteQualityRuleRequest) GoString() string {
	return s.String()
}

func (s *DeleteQualityRuleRequest) GetId() *int64 {
	return s.Id
}

func (s *DeleteQualityRuleRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DeleteQualityRuleRequest) SetId(v int64) *DeleteQualityRuleRequest {
	s.Id = &v
	return s
}

func (s *DeleteQualityRuleRequest) SetInstanceId(v string) *DeleteQualityRuleRequest {
	s.InstanceId = &v
	return s
}

func (s *DeleteQualityRuleRequest) Validate() error {
	return dara.Validate(s)
}
