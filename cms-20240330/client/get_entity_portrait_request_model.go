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
	// The comma-separated IDs of cognitive dimensions. If you do not specify this parameter, all dimensions are returned. Valid values: user_input (user input and user-provided facts, serving as the foundation for other dimensions), infrastructure (infrastructure and runtime foundation), compute (computing power supply and elasticity), workload (applications and workloads), delivery (CI/CD and changes), dependency (external dependencies), security (security, identity, and compliance), resilience (resilience, backup and recovery), and observability (observability overwrite and diagnostics capabilities). acs.ack.cluster and k8s.cluster currently use the same set of dimensions.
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
