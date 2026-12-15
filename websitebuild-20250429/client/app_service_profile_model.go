// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAppServiceProfile interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *AppServiceProfile
	GetBizId() *string
	SetDesignDeliveryVersion(v string) *AppServiceProfile
	GetDesignDeliveryVersion() *string
	SetDesignType(v string) *AppServiceProfile
	GetDesignType() *string
	SetDesignTypeText(v string) *AppServiceProfile
	GetDesignTypeText() *string
	SetInstanceId(v string) *AppServiceProfile
	GetInstanceId() *string
	SetOrderId(v string) *AppServiceProfile
	GetOrderId() *string
	SetServiceSpec(v string) *AppServiceProfile
	GetServiceSpec() *string
	SetServiceSpecText(v string) *AppServiceProfile
	GetServiceSpecText() *string
}

type AppServiceProfile struct {
	// The business ID.
	//
	// example:
	//
	// WS20250801003834000003
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The delivery version recorded when the design service is ordered, such as V1.0 or V2.0. Subsequent changes to the site version do not change the original order record. Existing service orders that do not have this field recorded may not be returned.
	//
	// example:
	//
	// V2.0
	DesignDeliveryVersion *string `json:"DesignDeliveryVersion,omitempty" xml:"DesignDeliveryVersion,omitempty"`
	// The design type.
	//
	// example:
	//
	// Language_Pack
	DesignType *string `json:"DesignType,omitempty" xml:"DesignType,omitempty"`
	// The design type description.
	//
	// example:
	//
	// Language pack
	DesignTypeText *string `json:"DesignTypeText,omitempty" xml:"DesignTypeText,omitempty"`
	// The Lingxiao instance ID.
	//
	// example:
	//
	// lx-1
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The order ID.
	//
	// example:
	//
	// 256146659280026
	OrderId *string `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
	// The service specification.
	//
	// example:
	//
	// 8
	ServiceSpec *string `json:"ServiceSpec,omitempty" xml:"ServiceSpec,omitempty"`
	// The service specification description.
	//
	// example:
	//
	// Basic edition
	ServiceSpecText *string `json:"ServiceSpecText,omitempty" xml:"ServiceSpecText,omitempty"`
}

func (s AppServiceProfile) String() string {
	return dara.Prettify(s)
}

func (s AppServiceProfile) GoString() string {
	return s.String()
}

func (s *AppServiceProfile) GetBizId() *string {
	return s.BizId
}

func (s *AppServiceProfile) GetDesignDeliveryVersion() *string {
	return s.DesignDeliveryVersion
}

func (s *AppServiceProfile) GetDesignType() *string {
	return s.DesignType
}

func (s *AppServiceProfile) GetDesignTypeText() *string {
	return s.DesignTypeText
}

func (s *AppServiceProfile) GetInstanceId() *string {
	return s.InstanceId
}

func (s *AppServiceProfile) GetOrderId() *string {
	return s.OrderId
}

func (s *AppServiceProfile) GetServiceSpec() *string {
	return s.ServiceSpec
}

func (s *AppServiceProfile) GetServiceSpecText() *string {
	return s.ServiceSpecText
}

func (s *AppServiceProfile) SetBizId(v string) *AppServiceProfile {
	s.BizId = &v
	return s
}

func (s *AppServiceProfile) SetDesignDeliveryVersion(v string) *AppServiceProfile {
	s.DesignDeliveryVersion = &v
	return s
}

func (s *AppServiceProfile) SetDesignType(v string) *AppServiceProfile {
	s.DesignType = &v
	return s
}

func (s *AppServiceProfile) SetDesignTypeText(v string) *AppServiceProfile {
	s.DesignTypeText = &v
	return s
}

func (s *AppServiceProfile) SetInstanceId(v string) *AppServiceProfile {
	s.InstanceId = &v
	return s
}

func (s *AppServiceProfile) SetOrderId(v string) *AppServiceProfile {
	s.OrderId = &v
	return s
}

func (s *AppServiceProfile) SetServiceSpec(v string) *AppServiceProfile {
	s.ServiceSpec = &v
	return s
}

func (s *AppServiceProfile) SetServiceSpecText(v string) *AppServiceProfile {
	s.ServiceSpecText = &v
	return s
}

func (s *AppServiceProfile) Validate() error {
	return dara.Validate(s)
}
