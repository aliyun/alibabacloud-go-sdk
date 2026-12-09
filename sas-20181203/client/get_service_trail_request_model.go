// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetServiceTrailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *GetServiceTrailRequest
	GetRegionId() *string
	SetResourceDirectoryAccountId(v int64) *GetServiceTrailRequest
	GetResourceDirectoryAccountId() *int64
}

type GetServiceTrailRequest struct {
	// The region ID of the instance. Valid values:
	//
	// - **cn-hangzhou**: Center.
	//
	// - **ap-southeast-1**: Singapore.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 1766185894104675
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetServiceTrailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetServiceTrailRequest) GoString() string {
	return s.String()
}

func (s *GetServiceTrailRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetServiceTrailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetServiceTrailRequest) SetRegionId(v string) *GetServiceTrailRequest {
	s.RegionId = &v
	return s
}

func (s *GetServiceTrailRequest) SetResourceDirectoryAccountId(v int64) *GetServiceTrailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetServiceTrailRequest) Validate() error {
	return dara.Validate(s)
}
