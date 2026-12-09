// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateServiceTrailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *CreateServiceTrailRequest
	GetRegionId() *string
	SetResourceDirectoryAccountId(v int64) *CreateServiceTrailRequest
	GetResourceDirectoryAccountId() *int64
}

type CreateServiceTrailRequest struct {
	// The ID of the region where the instance to query resides. Valid values:
	//
	// - **cn-hangzhou*	- (default): China.
	//
	// - **ap-southeast-1**: Global (excluding China).
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query the value of this parameter.
	//
	// example:
	//
	// 1766185894104675
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s CreateServiceTrailRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateServiceTrailRequest) GoString() string {
	return s.String()
}

func (s *CreateServiceTrailRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateServiceTrailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateServiceTrailRequest) SetRegionId(v string) *CreateServiceTrailRequest {
	s.RegionId = &v
	return s
}

func (s *CreateServiceTrailRequest) SetResourceDirectoryAccountId(v int64) *CreateServiceTrailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateServiceTrailRequest) Validate() error {
	return dara.Validate(s)
}
