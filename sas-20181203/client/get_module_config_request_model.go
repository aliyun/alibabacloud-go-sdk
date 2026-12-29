// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetModuleConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v string) *GetModuleConfigRequest
	GetCurrentPage() *string
	SetPageSize(v string) *GetModuleConfigRequest
	GetPageSize() *string
	SetResourceDirectoryAccountId(v string) *GetModuleConfigRequest
	GetResourceDirectoryAccountId() *string
}

type GetModuleConfigRequest struct {
	// The page number of the current page for a paged query during paging.
	//
	// example:
	//
	// 1
	CurrentPage *string `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The Settings for the number of asset fingerprint entries to return on each page for a paged query during paging. Default value: **10**, which indicates that 10 asset fingerprint entries are displayed on each page.
	//
	// example:
	//
	// 10
	PageSize *string `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *string `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetModuleConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s GetModuleConfigRequest) GoString() string {
	return s.String()
}

func (s *GetModuleConfigRequest) GetCurrentPage() *string {
	return s.CurrentPage
}

func (s *GetModuleConfigRequest) GetPageSize() *string {
	return s.PageSize
}

func (s *GetModuleConfigRequest) GetResourceDirectoryAccountId() *string {
	return s.ResourceDirectoryAccountId
}

func (s *GetModuleConfigRequest) SetCurrentPage(v string) *GetModuleConfigRequest {
	s.CurrentPage = &v
	return s
}

func (s *GetModuleConfigRequest) SetPageSize(v string) *GetModuleConfigRequest {
	s.PageSize = &v
	return s
}

func (s *GetModuleConfigRequest) SetResourceDirectoryAccountId(v string) *GetModuleConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetModuleConfigRequest) Validate() error {
	return dara.Validate(s)
}
