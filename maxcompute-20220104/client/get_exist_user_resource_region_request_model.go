// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetExistUserResourceRegionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBillingMethod(v string) *GetExistUserResourceRegionRequest
	GetBillingMethod() *string
	SetRegionId(v string) *GetExistUserResourceRegionRequest
	GetRegionId() *string
}

type GetExistUserResourceRegionRequest struct {
	// Filters by billing method. Valid values: payasyougo for pay-as-you-go, and subscription for subscription.
	//
	// example:
	//
	// payasyougo
	BillingMethod *string `json:"billingMethod,omitempty" xml:"billingMethod,omitempty"`
	// The region ID used to filter user resources.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
}

func (s GetExistUserResourceRegionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetExistUserResourceRegionRequest) GoString() string {
	return s.String()
}

func (s *GetExistUserResourceRegionRequest) GetBillingMethod() *string {
	return s.BillingMethod
}

func (s *GetExistUserResourceRegionRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetExistUserResourceRegionRequest) SetBillingMethod(v string) *GetExistUserResourceRegionRequest {
	s.BillingMethod = &v
	return s
}

func (s *GetExistUserResourceRegionRequest) SetRegionId(v string) *GetExistUserResourceRegionRequest {
	s.RegionId = &v
	return s
}

func (s *GetExistUserResourceRegionRequest) Validate() error {
	return dara.Validate(s)
}
