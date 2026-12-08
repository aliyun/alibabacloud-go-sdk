// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateModelOperatorServiceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCu(v int32) *CreateModelOperatorServiceRequest
	GetCu() *int32
	SetPayType(v string) *CreateModelOperatorServiceRequest
	GetPayType() *string
	SetPeriod(v string) *CreateModelOperatorServiceRequest
	GetPeriod() *string
	SetRegionId(v string) *CreateModelOperatorServiceRequest
	GetRegionId() *string
	SetUsedTime(v string) *CreateModelOperatorServiceRequest
	GetUsedTime() *string
}

type CreateModelOperatorServiceRequest struct {
	// The number of compute resource CUs for the model creation operator sub-service. The value must be an integer greater than 0. The available specifications and prices are subject to the actual sales configurations in the target region.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Cu *int32 `json:"Cu,omitempty" xml:"Cu,omitempty"`
	// The billing method. Valid values:
	//
	// - PostPay: pay-as-you-go. This is the default value.
	//
	// - PrePay: subscription. If you set this parameter to PrePay, you must also specify UsedTime and Period.
	//
	// example:
	//
	// PostPay
	PayType *string `json:"PayType,omitempty" xml:"PayType,omitempty"`
	// The unit of the subscription duration. This parameter is required when PayType is set to PrePay. Valid values: Month and Year. This parameter is used together with UsedTime. This parameter is not required for pay-as-you-go services.
	//
	// example:
	//
	// Month
	Period *string `json:"Period,omitempty" xml:"Period,omitempty"`
	// The ID of the region where the service resides. This parameter is required and must be consistent with the request endpoint and the purchase region.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The subscription duration. This parameter is required when PayType is set to PrePay. The value must be a string of a positive integer, and the unit is specified by Period. The actual available subscription duration is subject to the sales configurations. This parameter is not required for pay-as-you-go services.
	//
	// example:
	//
	// 1
	UsedTime *string `json:"UsedTime,omitempty" xml:"UsedTime,omitempty"`
}

func (s CreateModelOperatorServiceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateModelOperatorServiceRequest) GoString() string {
	return s.String()
}

func (s *CreateModelOperatorServiceRequest) GetCu() *int32 {
	return s.Cu
}

func (s *CreateModelOperatorServiceRequest) GetPayType() *string {
	return s.PayType
}

func (s *CreateModelOperatorServiceRequest) GetPeriod() *string {
	return s.Period
}

func (s *CreateModelOperatorServiceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateModelOperatorServiceRequest) GetUsedTime() *string {
	return s.UsedTime
}

func (s *CreateModelOperatorServiceRequest) SetCu(v int32) *CreateModelOperatorServiceRequest {
	s.Cu = &v
	return s
}

func (s *CreateModelOperatorServiceRequest) SetPayType(v string) *CreateModelOperatorServiceRequest {
	s.PayType = &v
	return s
}

func (s *CreateModelOperatorServiceRequest) SetPeriod(v string) *CreateModelOperatorServiceRequest {
	s.Period = &v
	return s
}

func (s *CreateModelOperatorServiceRequest) SetRegionId(v string) *CreateModelOperatorServiceRequest {
	s.RegionId = &v
	return s
}

func (s *CreateModelOperatorServiceRequest) SetUsedTime(v string) *CreateModelOperatorServiceRequest {
	s.UsedTime = &v
	return s
}

func (s *CreateModelOperatorServiceRequest) Validate() error {
	return dara.Validate(s)
}
