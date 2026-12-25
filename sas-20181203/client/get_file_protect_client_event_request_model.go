// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFileProtectClientEventRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *GetFileProtectClientEventRequest
	GetId() *int64
	SetResourceDirectoryAccountId(v int64) *GetFileProtectClientEventRequest
	GetResourceDirectoryAccountId() *int64
}

type GetFileProtectClientEventRequest struct {
	// The unique ID of the alert event.
	//
	// This parameter is required. If you do not specify this parameter, the API returns an HTTP 400 error.
	//
	// example:
	//
	// 131231
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the resource folder member accounts, which is an Alibaba Cloud account.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetFileProtectClientEventRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFileProtectClientEventRequest) GoString() string {
	return s.String()
}

func (s *GetFileProtectClientEventRequest) GetId() *int64 {
	return s.Id
}

func (s *GetFileProtectClientEventRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetFileProtectClientEventRequest) SetId(v int64) *GetFileProtectClientEventRequest {
	s.Id = &v
	return s
}

func (s *GetFileProtectClientEventRequest) SetResourceDirectoryAccountId(v int64) *GetFileProtectClientEventRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetFileProtectClientEventRequest) Validate() error {
	return dara.Validate(s)
}
