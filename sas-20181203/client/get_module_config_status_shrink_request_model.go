// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetModuleConfigStatusShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetModuleNamesShrink(v string) *GetModuleConfigStatusShrinkRequest
	GetModuleNamesShrink() *string
	SetResourceDirectoryAccountId(v int64) *GetModuleConfigStatusShrinkRequest
	GetResourceDirectoryAccountId() *int64
}

type GetModuleConfigStatusShrinkRequest struct {
	// The list of product modules to query.
	//
	// This parameter is required.
	ModuleNamesShrink *string `json:"ModuleNames,omitempty" xml:"ModuleNames,omitempty"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// >Call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetModuleConfigStatusShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetModuleConfigStatusShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetModuleConfigStatusShrinkRequest) GetModuleNamesShrink() *string {
	return s.ModuleNamesShrink
}

func (s *GetModuleConfigStatusShrinkRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetModuleConfigStatusShrinkRequest) SetModuleNamesShrink(v string) *GetModuleConfigStatusShrinkRequest {
	s.ModuleNamesShrink = &v
	return s
}

func (s *GetModuleConfigStatusShrinkRequest) SetResourceDirectoryAccountId(v int64) *GetModuleConfigStatusShrinkRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetModuleConfigStatusShrinkRequest) Validate() error {
	return dara.Validate(s)
}
