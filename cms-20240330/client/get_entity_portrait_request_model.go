// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEntityPortraitRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDims(v string) *GetEntityPortraitRequest
	GetDims() *string
}

type GetEntityPortraitRequest struct {
	// The comma-separated cognitive dimension identifiers. If you do not specify this parameter, all dimensions are returned. Valid values:
	//
	// - user_input: User input. Facts provided by the user, which serve as the foundation for other dimensions.
	//
	// - infrastructure: Infrastructure and runtime foundation.
	//
	// - compute: Computing power supply and elasticity.
	//
	// - workload: Applications and workloads.
	//
	// - delivery: CI/CD and changes.
	//
	// - dependency: External dependencies.
	//
	// - security: Security, identity, and compliance.
	//
	// - resilience: Resilience, backup and recovery.
	//
	// - observability: Observability overwrite and diagnostics capabilities.
	//
	// acs.ack.cluster and k8s.cluster currently use the same set of dimensions.
	//
	// example:
	//
	// infrastructure,workload
	Dims *string `json:"dims,omitempty" xml:"dims,omitempty"`
}

func (s GetEntityPortraitRequest) String() string {
	return dara.Prettify(s)
}

func (s GetEntityPortraitRequest) GoString() string {
	return s.String()
}

func (s *GetEntityPortraitRequest) GetDims() *string {
	return s.Dims
}

func (s *GetEntityPortraitRequest) SetDims(v string) *GetEntityPortraitRequest {
	s.Dims = &v
	return s
}

func (s *GetEntityPortraitRequest) Validate() error {
	return dara.Validate(s)
}
