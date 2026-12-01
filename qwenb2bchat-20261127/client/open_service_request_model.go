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
}

type OpenServiceRequest struct {
	// Specifies whether to activate the service. This is a required JSON boolean value with no default value. Set to `false` to validate the API, authentication, identity, and request parameters only. A successful validation returns `TEST_OK` without actual activation. Set to `true` to initiate service activation. If `OPENING` is returned, the activation is still in progress. Repeatedly sending `true` still triggers an activation operation and is not a read-only status query. String values such as `true` or `false` are invalid.
	//
	// This parameter is required.
	//
	// example:
	//
	// false
	OpenBenefits *bool `json:"openBenefits,omitempty" xml:"openBenefits,omitempty"`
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

func (s *OpenServiceRequest) SetOpenBenefits(v bool) *OpenServiceRequest {
	s.OpenBenefits = &v
	return s
}

func (s *OpenServiceRequest) Validate() error {
	return dara.Validate(s)
}
