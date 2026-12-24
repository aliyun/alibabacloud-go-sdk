// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGroupedTagsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMachineTypes(v string) *DescribeGroupedTagsRequest
	GetMachineTypes() *string
	SetResourceDirectoryAccountId(v int64) *DescribeGroupedTagsRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeGroupedTagsRequest struct {
	// Specifies the asset type to query. If you do not specify an asset type, tag information for all asset types is queried by default. Valid values:
	//
	// - **ecs**: server
	//
	// - **cloud_product**: cloud product
	//
	// example:
	//
	// ecs
	MachineTypes *string `json:"MachineTypes,omitempty" xml:"MachineTypes,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeGroupedTagsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGroupedTagsRequest) GoString() string {
	return s.String()
}

func (s *DescribeGroupedTagsRequest) GetMachineTypes() *string {
	return s.MachineTypes
}

func (s *DescribeGroupedTagsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeGroupedTagsRequest) SetMachineTypes(v string) *DescribeGroupedTagsRequest {
	s.MachineTypes = &v
	return s
}

func (s *DescribeGroupedTagsRequest) SetResourceDirectoryAccountId(v int64) *DescribeGroupedTagsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeGroupedTagsRequest) Validate() error {
	return dara.Validate(s)
}
