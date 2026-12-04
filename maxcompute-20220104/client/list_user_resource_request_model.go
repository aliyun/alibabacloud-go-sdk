// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUserResourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBillingMethod(v string) *ListUserResourceRequest
	GetBillingMethod() *string
	SetRegionId(v string) *ListUserResourceRequest
	GetRegionId() *string
}

type ListUserResourceRequest struct {
	// The billing method used for filtering. Valid values:
	//
	// - payasyougo: pay-as-you-go
	//
	// - subscription: subscription
	//
	// example:
	//
	// payasyougo
	BillingMethod *string `json:"billingMethod,omitempty" xml:"billingMethod,omitempty"`
	// The ID of the region where the resource resides.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
}

func (s ListUserResourceRequest) String() string {
	return dara.Prettify(s)
}

func (s ListUserResourceRequest) GoString() string {
	return s.String()
}

func (s *ListUserResourceRequest) GetBillingMethod() *string {
	return s.BillingMethod
}

func (s *ListUserResourceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListUserResourceRequest) SetBillingMethod(v string) *ListUserResourceRequest {
	s.BillingMethod = &v
	return s
}

func (s *ListUserResourceRequest) SetRegionId(v string) *ListUserResourceRequest {
	s.RegionId = &v
	return s
}

func (s *ListUserResourceRequest) Validate() error {
	return dara.Validate(s)
}
