// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEntityPortraitGraphRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDimension(v string) *GetEntityPortraitGraphRequest
	GetDimension() *string
	SetFactType(v string) *GetEntityPortraitGraphRequest
	GetFactType() *string
	SetLimit(v int32) *GetEntityPortraitGraphRequest
	GetLimit() *int32
	SetQ(v string) *GetEntityPortraitGraphRequest
	GetQ() *string
}

type GetEntityPortraitGraphRequest struct {
	// Filters facts by a specific cognitive dimension. Valid values: user_input, infrastructure, compute, workload, delivery, dependency, security, resilience, and observability.
	//
	// example:
	//
	// infrastructure
	Dimension *string `json:"dimension,omitempty" xml:"dimension,omitempty"`
	// The fact type. Valid values: world, experience, and observation.
	//
	// example:
	//
	// world
	FactType *string `json:"factType,omitempty" xml:"factType,omitempty"`
	// The maximum number of fact nodes to return. Default value: 1000. Maximum value: 1000. Edges exist only between the returned nodes. You cannot use offset for pagination.
	//
	// example:
	//
	// 1000
	Limit *int32 `json:"limit,omitempty" xml:"limit,omitempty"`
	// The text used to filter facts.
	//
	// example:
	//
	// Node pool
	Q *string `json:"q,omitempty" xml:"q,omitempty"`
}

func (s GetEntityPortraitGraphRequest) String() string {
	return dara.Prettify(s)
}

func (s GetEntityPortraitGraphRequest) GoString() string {
	return s.String()
}

func (s *GetEntityPortraitGraphRequest) GetDimension() *string {
	return s.Dimension
}

func (s *GetEntityPortraitGraphRequest) GetFactType() *string {
	return s.FactType
}

func (s *GetEntityPortraitGraphRequest) GetLimit() *int32 {
	return s.Limit
}

func (s *GetEntityPortraitGraphRequest) GetQ() *string {
	return s.Q
}

func (s *GetEntityPortraitGraphRequest) SetDimension(v string) *GetEntityPortraitGraphRequest {
	s.Dimension = &v
	return s
}

func (s *GetEntityPortraitGraphRequest) SetFactType(v string) *GetEntityPortraitGraphRequest {
	s.FactType = &v
	return s
}

func (s *GetEntityPortraitGraphRequest) SetLimit(v int32) *GetEntityPortraitGraphRequest {
	s.Limit = &v
	return s
}

func (s *GetEntityPortraitGraphRequest) SetQ(v string) *GetEntityPortraitGraphRequest {
	s.Q = &v
	return s
}

func (s *GetEntityPortraitGraphRequest) Validate() error {
	return dara.Validate(s)
}
