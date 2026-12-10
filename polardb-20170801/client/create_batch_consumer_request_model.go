// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateBatchConsumerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateBatchConsumerRequest
	GetClientToken() *string
	SetConsumerGroupId(v string) *CreateBatchConsumerRequest
	GetConsumerGroupId() *string
	SetCount(v int32) *CreateBatchConsumerRequest
	GetCount() *int32
	SetCreditToken(v string) *CreateBatchConsumerRequest
	GetCreditToken() *string
	SetDescription(v string) *CreateBatchConsumerRequest
	GetDescription() *string
	SetGwClusterId(v string) *CreateBatchConsumerRequest
	GetGwClusterId() *string
	SetRegionId(v string) *CreateBatchConsumerRequest
	GetRegionId() *string
}

type CreateBatchConsumerRequest struct {
	// The client token that is used to ensure the idempotence of the request and prevent duplicate submissions. You can generate the value on the client side. The value must be unique across different requests, case-sensitive, and up to 64 ASCII characters in length.
	//
	// example:
	//
	// 6000170000591aed949d0f5********************
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The ID of the consumer group. The default auto-selection logic is currently inactive. You must call DescribeConsumerGroups by specifying GwClusterId and RegionId to obtain the ID and explicitly pass it in the request.
	//
	// example:
	//
	// cg-xxxxxx
	ConsumerGroupId *string `json:"ConsumerGroupId,omitempty" xml:"ConsumerGroupId,omitempty"`
	// The number of user API keys.
	//
	// example:
	//
	// 1
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The redemption credential. The standard path does not support omitting this parameter. You must first call CreateGwConsumerOrder to obtain a CreditToken and then pass it in the request.
	//
	// example:
	//
	// "9"
	CreditToken *string `json:"CreditToken,omitempty" xml:"CreditToken,omitempty"`
	// The description prefix of the consumer.
	//
	// example:
	//
	// myapp
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The gateway instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// pg-xxxxxxxx
	GwClusterId *string `json:"GwClusterId,omitempty" xml:"GwClusterId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s CreateBatchConsumerRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateBatchConsumerRequest) GoString() string {
	return s.String()
}

func (s *CreateBatchConsumerRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateBatchConsumerRequest) GetConsumerGroupId() *string {
	return s.ConsumerGroupId
}

func (s *CreateBatchConsumerRequest) GetCount() *int32 {
	return s.Count
}

func (s *CreateBatchConsumerRequest) GetCreditToken() *string {
	return s.CreditToken
}

func (s *CreateBatchConsumerRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateBatchConsumerRequest) GetGwClusterId() *string {
	return s.GwClusterId
}

func (s *CreateBatchConsumerRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateBatchConsumerRequest) SetClientToken(v string) *CreateBatchConsumerRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateBatchConsumerRequest) SetConsumerGroupId(v string) *CreateBatchConsumerRequest {
	s.ConsumerGroupId = &v
	return s
}

func (s *CreateBatchConsumerRequest) SetCount(v int32) *CreateBatchConsumerRequest {
	s.Count = &v
	return s
}

func (s *CreateBatchConsumerRequest) SetCreditToken(v string) *CreateBatchConsumerRequest {
	s.CreditToken = &v
	return s
}

func (s *CreateBatchConsumerRequest) SetDescription(v string) *CreateBatchConsumerRequest {
	s.Description = &v
	return s
}

func (s *CreateBatchConsumerRequest) SetGwClusterId(v string) *CreateBatchConsumerRequest {
	s.GwClusterId = &v
	return s
}

func (s *CreateBatchConsumerRequest) SetRegionId(v string) *CreateBatchConsumerRequest {
	s.RegionId = &v
	return s
}

func (s *CreateBatchConsumerRequest) Validate() error {
	return dara.Validate(s)
}
