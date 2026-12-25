// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPoolRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPoolId(v string) *GetPoolRequest
	GetPoolId() *string
	SetRegionId(v string) *GetPoolRequest
	GetRegionId() *string
}

type GetPoolRequest struct {
	// The pool ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// kvcs-pool-xxx
	PoolId *string `json:"PoolId,omitempty" xml:"PoolId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s GetPoolRequest) String() string {
	return dara.Prettify(s)
}

func (s GetPoolRequest) GoString() string {
	return s.String()
}

func (s *GetPoolRequest) GetPoolId() *string {
	return s.PoolId
}

func (s *GetPoolRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetPoolRequest) SetPoolId(v string) *GetPoolRequest {
	s.PoolId = &v
	return s
}

func (s *GetPoolRequest) SetRegionId(v string) *GetPoolRequest {
	s.RegionId = &v
	return s
}

func (s *GetPoolRequest) Validate() error {
	return dara.Validate(s)
}
