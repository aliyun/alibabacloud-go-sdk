// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInstanceRebootStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeInstanceRebootStatusRequest
	GetResourceDirectoryAccountId() *int64
	SetUuids(v string) *DescribeInstanceRebootStatusRequest
	GetUuids() *string
}

type DescribeInstanceRebootStatusRequest struct {
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The UUIDs of the servers whose reboot status you want to query. Separate multiple UUIDs with commas (,).
	//
	// This parameter is required.
	//
	// example:
	//
	// d77f7802-4f0a-4221-ab02-4d999e****
	Uuids *string `json:"Uuids,omitempty" xml:"Uuids,omitempty"`
}

func (s DescribeInstanceRebootStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeInstanceRebootStatusRequest) GoString() string {
	return s.String()
}

func (s *DescribeInstanceRebootStatusRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeInstanceRebootStatusRequest) GetUuids() *string {
	return s.Uuids
}

func (s *DescribeInstanceRebootStatusRequest) SetResourceDirectoryAccountId(v int64) *DescribeInstanceRebootStatusRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeInstanceRebootStatusRequest) SetUuids(v string) *DescribeInstanceRebootStatusRequest {
	s.Uuids = &v
	return s
}

func (s *DescribeInstanceRebootStatusRequest) Validate() error {
	return dara.Validate(s)
}
