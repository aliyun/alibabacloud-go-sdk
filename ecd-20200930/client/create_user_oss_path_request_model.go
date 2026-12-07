// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUserOssPathRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *CreateUserOssPathRequest
	GetRegionId() *string
}

type CreateUserOssPathRequest struct {
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s CreateUserOssPathRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateUserOssPathRequest) GoString() string {
	return s.String()
}

func (s *CreateUserOssPathRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateUserOssPathRequest) SetRegionId(v string) *CreateUserOssPathRequest {
	s.RegionId = &v
	return s
}

func (s *CreateUserOssPathRequest) Validate() error {
	return dara.Validate(s)
}
