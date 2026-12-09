// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteServiceTrailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *DeleteServiceTrailRequest
	GetRegionId() *string
	SetResourceDirectoryAccountId(v int64) *DeleteServiceTrailRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteServiceTrailRequest struct {
	// The region of the Security Center instance. Valid values:
	//
	// - **cn-hangzhou**: Center
	//
	// - **ap-southeast-1**: Singapore
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 1766185894104675
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteServiceTrailRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteServiceTrailRequest) GoString() string {
	return s.String()
}

func (s *DeleteServiceTrailRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DeleteServiceTrailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteServiceTrailRequest) SetRegionId(v string) *DeleteServiceTrailRequest {
	s.RegionId = &v
	return s
}

func (s *DeleteServiceTrailRequest) SetResourceDirectoryAccountId(v int64) *DeleteServiceTrailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteServiceTrailRequest) Validate() error {
	return dara.Validate(s)
}
