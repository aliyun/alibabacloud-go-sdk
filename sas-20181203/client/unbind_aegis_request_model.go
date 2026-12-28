// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnbindAegisRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *UnbindAegisRequest
	GetResourceDirectoryAccountId() *int64
	SetUuids(v string) *UnbindAegisRequest
	GetUuids() *string
}

type UnbindAegisRequest struct {
	// The ID of the resource folder member accounts (Alibaba Cloud accounts).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The UUIDs of the non-Alibaba Cloud servers that you want to unbind. Separate multiple UUIDs with commas (,).
	//
	// > You can call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain the UUIDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// 4fe8e1cd-3c37-4851-b9de-124da32c****
	Uuids *string `json:"Uuids,omitempty" xml:"Uuids,omitempty"`
}

func (s UnbindAegisRequest) String() string {
	return dara.Prettify(s)
}

func (s UnbindAegisRequest) GoString() string {
	return s.String()
}

func (s *UnbindAegisRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UnbindAegisRequest) GetUuids() *string {
	return s.Uuids
}

func (s *UnbindAegisRequest) SetResourceDirectoryAccountId(v int64) *UnbindAegisRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UnbindAegisRequest) SetUuids(v string) *UnbindAegisRequest {
	s.Uuids = &v
	return s
}

func (s *UnbindAegisRequest) Validate() error {
	return dara.Validate(s)
}
