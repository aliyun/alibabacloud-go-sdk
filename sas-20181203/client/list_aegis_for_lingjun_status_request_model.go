// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAegisForLingjunStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ListAegisForLingjunStatusRequest
	GetResourceDirectoryAccountId() *int64
	SetUuids(v []*string) *ListAegisForLingjunStatusRequest
	GetUuids() []*string
}

type ListAegisForLingjunStatusRequest struct {
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of universally unique identifiers (UUIDs) of Lingjun bare metal instances. This parameter is required. If this parameter is not specified, the service returns HTTP 400 with the error message: illegal parameter, param is uuids.
	Uuids []*string `json:"Uuids,omitempty" xml:"Uuids,omitempty" type:"Repeated"`
}

func (s ListAegisForLingjunStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAegisForLingjunStatusRequest) GoString() string {
	return s.String()
}

func (s *ListAegisForLingjunStatusRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListAegisForLingjunStatusRequest) GetUuids() []*string {
	return s.Uuids
}

func (s *ListAegisForLingjunStatusRequest) SetResourceDirectoryAccountId(v int64) *ListAegisForLingjunStatusRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListAegisForLingjunStatusRequest) SetUuids(v []*string) *ListAegisForLingjunStatusRequest {
	s.Uuids = v
	return s
}

func (s *ListAegisForLingjunStatusRequest) Validate() error {
	return dara.Validate(s)
}
