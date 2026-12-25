// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePoolRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *UpdatePoolRequest
	GetDescription() *string
	SetName(v string) *UpdatePoolRequest
	GetName() *string
	SetPoolId(v string) *UpdatePoolRequest
	GetPoolId() *string
	SetRegionId(v string) *UpdatePoolRequest
	GetRegionId() *string
}

type UpdatePoolRequest struct {
	// The new description of the pool. If you do not specify this parameter, the description is not modified. The description must be 2 to 256 characters in length and cannot start with http:// or https://.
	//
	// example:
	//
	// newDescXXX
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The new name of the pool. If you do not specify this parameter, the name is not modified. The name must be 2 to 128 characters in length and can contain Unicode letters (such as English and Chinese characters) and digits. It can also contain colons (:), underscores (_), periods (.), and hyphens (-). It cannot start with http:// or https://.
	//
	// example:
	//
	// newNameXXX
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the pool to be modified.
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
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s UpdatePoolRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdatePoolRequest) GoString() string {
	return s.String()
}

func (s *UpdatePoolRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdatePoolRequest) GetName() *string {
	return s.Name
}

func (s *UpdatePoolRequest) GetPoolId() *string {
	return s.PoolId
}

func (s *UpdatePoolRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *UpdatePoolRequest) SetDescription(v string) *UpdatePoolRequest {
	s.Description = &v
	return s
}

func (s *UpdatePoolRequest) SetName(v string) *UpdatePoolRequest {
	s.Name = &v
	return s
}

func (s *UpdatePoolRequest) SetPoolId(v string) *UpdatePoolRequest {
	s.PoolId = &v
	return s
}

func (s *UpdatePoolRequest) SetRegionId(v string) *UpdatePoolRequest {
	s.RegionId = &v
	return s
}

func (s *UpdatePoolRequest) Validate() error {
	return dara.Validate(s)
}
