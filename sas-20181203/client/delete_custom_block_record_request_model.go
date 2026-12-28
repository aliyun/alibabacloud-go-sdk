// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCustomBlockRecordRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *DeleteCustomBlockRecordRequest
	GetId() *int64
	SetResourceDirectoryAccountId(v int64) *DeleteCustomBlockRecordRequest
	GetResourceDirectoryAccountId() *int64
	SetResourceOwnerId(v int64) *DeleteCustomBlockRecordRequest
	GetResourceOwnerId() *int64
}

type DeleteCustomBlockRecordRequest struct {
	// The ID of the data to delete.
	//
	// > Call the [DescribeCustomBlockRecords](~~DescribeCustomBlockRecords~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 381**
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder.
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	ResourceOwnerId            *int64 `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s DeleteCustomBlockRecordRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteCustomBlockRecordRequest) GoString() string {
	return s.String()
}

func (s *DeleteCustomBlockRecordRequest) GetId() *int64 {
	return s.Id
}

func (s *DeleteCustomBlockRecordRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteCustomBlockRecordRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DeleteCustomBlockRecordRequest) SetId(v int64) *DeleteCustomBlockRecordRequest {
	s.Id = &v
	return s
}

func (s *DeleteCustomBlockRecordRequest) SetResourceDirectoryAccountId(v int64) *DeleteCustomBlockRecordRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteCustomBlockRecordRequest) SetResourceOwnerId(v int64) *DeleteCustomBlockRecordRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DeleteCustomBlockRecordRequest) Validate() error {
	return dara.Validate(s)
}
