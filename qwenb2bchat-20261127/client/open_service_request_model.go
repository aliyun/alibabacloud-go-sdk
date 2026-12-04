// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOpenServiceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOpenBenefits(v bool) *OpenServiceRequest
	GetOpenBenefits() *bool
	SetTenantName(v string) *OpenServiceRequest
	GetTenantName() *string
}

type OpenServiceRequest struct {
	// Specifies whether to actually activate the service. This is a required JSON Boolean value with no default value. `false` only verifies the interface, authentication, identity, and request parameters, and returns `TEST_OK` upon success without actual activation. `true` initiates service activation; if `OPENING` is returned, it is still being processed. Repeatedly sending `true` is still an activation operation, not a read-only status query. The strings `"true"` and `"false"` are invalid.
	//
	// This parameter is required.
	//
	// example:
	//
	// false
	OpenBenefits *bool `json:"openBenefits,omitempty" xml:"openBenefits,omitempty"`
	// The tenant name displayed in the management console during the initial self-service activation.
	//
	// example:
	//
	// Sample Technology
	TenantName *string `json:"tenantName,omitempty" xml:"tenantName,omitempty"`
}

func (s OpenServiceRequest) String() string {
	return dara.Prettify(s)
}

func (s OpenServiceRequest) GoString() string {
	return s.String()
}

func (s *OpenServiceRequest) GetOpenBenefits() *bool {
	return s.OpenBenefits
}

func (s *OpenServiceRequest) GetTenantName() *string {
	return s.TenantName
}

func (s *OpenServiceRequest) SetOpenBenefits(v bool) *OpenServiceRequest {
	s.OpenBenefits = &v
	return s
}

func (s *OpenServiceRequest) SetTenantName(v string) *OpenServiceRequest {
	s.TenantName = &v
	return s
}

func (s *OpenServiceRequest) Validate() error {
	return dara.Validate(s)
}
