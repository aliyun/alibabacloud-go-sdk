// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFileProtectEventRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *GetFileProtectEventRequest
	GetId() *int64
	SetResourceDirectoryAccountId(v int64) *GetFileProtectEventRequest
	GetResourceDirectoryAccountId() *int64
}

type GetFileProtectEventRequest struct {
	// The event ID.
	//
	// > You can call the [ListFileProtectEvent](~~ListFileProtectEvent~~) operation to retrieve this parameter.
	//
	// This parameter is required. If it is not provided, the API returns HTTP 400 with the error code -101.
	//
	// example:
	//
	// 12
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetFileProtectEventRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFileProtectEventRequest) GoString() string {
	return s.String()
}

func (s *GetFileProtectEventRequest) GetId() *int64 {
	return s.Id
}

func (s *GetFileProtectEventRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetFileProtectEventRequest) SetId(v int64) *GetFileProtectEventRequest {
	s.Id = &v
	return s
}

func (s *GetFileProtectEventRequest) SetResourceDirectoryAccountId(v int64) *GetFileProtectEventRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetFileProtectEventRequest) Validate() error {
	return dara.Validate(s)
}
