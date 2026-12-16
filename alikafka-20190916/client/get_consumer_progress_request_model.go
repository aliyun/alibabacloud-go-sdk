// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetConsumerProgressRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConsumerId(v string) *GetConsumerProgressRequest
	GetConsumerId() *string
	SetHideLastTimestamp(v bool) *GetConsumerProgressRequest
	GetHideLastTimestamp() *bool
	SetInstanceId(v string) *GetConsumerProgressRequest
	GetInstanceId() *string
	SetRegionId(v string) *GetConsumerProgressRequest
	GetRegionId() *string
}

type GetConsumerProgressRequest struct {
	// The name of the consumer group.
	//
	// This parameter is required.
	//
	// example:
	//
	// kafka-test
	ConsumerId *string `json:"ConsumerId,omitempty" xml:"ConsumerId,omitempty"`
	// Specifies whether to hide LastTimestamp. Default value: false. Set this parameter to true.
	//
	//
	// >
	//
	// > - If this parameter is set to true, the LastTimestamp parameter in the response is returned as -1. Otherwise, the actual value is returned. This parameter is supported only for topics of the cloud storage type in reserved instances.
	//
	// > - This operation processes a large amount of data and consumes significant resources. Set this parameter to true to accelerate processing.
	//
	// example:
	//
	// true
	HideLastTimestamp *bool `json:"HideLastTimestamp,omitempty" xml:"HideLastTimestamp,omitempty"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// alikafka_pre-cn-mp919o4v****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region ID of the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s GetConsumerProgressRequest) String() string {
	return dara.Prettify(s)
}

func (s GetConsumerProgressRequest) GoString() string {
	return s.String()
}

func (s *GetConsumerProgressRequest) GetConsumerId() *string {
	return s.ConsumerId
}

func (s *GetConsumerProgressRequest) GetHideLastTimestamp() *bool {
	return s.HideLastTimestamp
}

func (s *GetConsumerProgressRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetConsumerProgressRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetConsumerProgressRequest) SetConsumerId(v string) *GetConsumerProgressRequest {
	s.ConsumerId = &v
	return s
}

func (s *GetConsumerProgressRequest) SetHideLastTimestamp(v bool) *GetConsumerProgressRequest {
	s.HideLastTimestamp = &v
	return s
}

func (s *GetConsumerProgressRequest) SetInstanceId(v string) *GetConsumerProgressRequest {
	s.InstanceId = &v
	return s
}

func (s *GetConsumerProgressRequest) SetRegionId(v string) *GetConsumerProgressRequest {
	s.RegionId = &v
	return s
}

func (s *GetConsumerProgressRequest) Validate() error {
	return dara.Validate(s)
}
