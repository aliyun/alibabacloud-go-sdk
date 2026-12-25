// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFileProtectEventCountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetFileProtectEventCountRequest
	GetResourceDirectoryAccountId() *int64
	SetStatus(v int32) *GetFileProtectEventCountRequest
	GetStatus() *int32
}

type GetFileProtectEventCountRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud accounts).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The status used to filter events. Valid values:
	//
	// - 0: Unhandled.
	//
	// - 1: Handled.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetFileProtectEventCountRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFileProtectEventCountRequest) GoString() string {
	return s.String()
}

func (s *GetFileProtectEventCountRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetFileProtectEventCountRequest) GetStatus() *int32 {
	return s.Status
}

func (s *GetFileProtectEventCountRequest) SetResourceDirectoryAccountId(v int64) *GetFileProtectEventCountRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetFileProtectEventCountRequest) SetStatus(v int32) *GetFileProtectEventCountRequest {
	s.Status = &v
	return s
}

func (s *GetFileProtectEventCountRequest) Validate() error {
	return dara.Validate(s)
}
