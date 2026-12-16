// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChangeGatewaySpecRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSpec(v string) *ChangeGatewaySpecRequest
	GetSpec() *string
}

type ChangeGatewaySpecRequest struct {
	// The target specification must be an exclusive API gateway specification available for the current site and billing method. The system determines whether to upgrade or downgrade based on the capacity difference between the current and target specifications.
	//
	// This parameter is required.
	//
	// example:
	//
	// apigw.small.x2
	Spec *string `json:"spec,omitempty" xml:"spec,omitempty"`
}

func (s ChangeGatewaySpecRequest) String() string {
	return dara.Prettify(s)
}

func (s ChangeGatewaySpecRequest) GoString() string {
	return s.String()
}

func (s *ChangeGatewaySpecRequest) GetSpec() *string {
	return s.Spec
}

func (s *ChangeGatewaySpecRequest) SetSpec(v string) *ChangeGatewaySpecRequest {
	s.Spec = &v
	return s
}

func (s *ChangeGatewaySpecRequest) Validate() error {
	return dara.Validate(s)
}
