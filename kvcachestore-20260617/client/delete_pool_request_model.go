// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeletePoolRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPoolId(v string) *DeletePoolRequest
	GetPoolId() *string
	SetRegionId(v string) *DeletePoolRequest
	GetRegionId() *string
}

type DeletePoolRequest struct {
	// Pool ID to be deleted.
	//
	// This parameter is required.
	//
	// example:
	//
	// kvcs-pool-xxx
	PoolId *string `json:"PoolId,omitempty" xml:"PoolId,omitempty"`
	// Region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s DeletePoolRequest) String() string {
	return dara.Prettify(s)
}

func (s DeletePoolRequest) GoString() string {
	return s.String()
}

func (s *DeletePoolRequest) GetPoolId() *string {
	return s.PoolId
}

func (s *DeletePoolRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DeletePoolRequest) SetPoolId(v string) *DeletePoolRequest {
	s.PoolId = &v
	return s
}

func (s *DeletePoolRequest) SetRegionId(v string) *DeletePoolRequest {
	s.RegionId = &v
	return s
}

func (s *DeletePoolRequest) Validate() error {
	return dara.Validate(s)
}
