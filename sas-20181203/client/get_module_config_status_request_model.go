// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetModuleConfigStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetModuleNames(v []*string) *GetModuleConfigStatusRequest
	GetModuleNames() []*string
	SetResourceDirectoryAccountId(v int64) *GetModuleConfigStatusRequest
	GetResourceDirectoryAccountId() *int64
}

type GetModuleConfigStatusRequest struct {
	// The list of product modules to query.
	//
	// This parameter is required.
	ModuleNames []*string `json:"ModuleNames,omitempty" xml:"ModuleNames,omitempty" type:"Repeated"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// >Call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetModuleConfigStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s GetModuleConfigStatusRequest) GoString() string {
	return s.String()
}

func (s *GetModuleConfigStatusRequest) GetModuleNames() []*string {
	return s.ModuleNames
}

func (s *GetModuleConfigStatusRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetModuleConfigStatusRequest) SetModuleNames(v []*string) *GetModuleConfigStatusRequest {
	s.ModuleNames = v
	return s
}

func (s *GetModuleConfigStatusRequest) SetResourceDirectoryAccountId(v int64) *GetModuleConfigStatusRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetModuleConfigStatusRequest) Validate() error {
	return dara.Validate(s)
}
