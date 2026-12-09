// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCheckItemRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListCheckItemRequest
	GetCurrentPage() *int32
	SetLang(v string) *ListCheckItemRequest
	GetLang() *string
	SetPageSize(v int32) *ListCheckItemRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListCheckItemRequest
	GetResourceDirectoryAccountId() *int64
	SetTaskSources(v []*string) *ListCheckItemRequest
	GetTaskSources() []*string
}

type ListCheckItemRequest struct {
	// The number of the page to return. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The maximum number of entries to return per page in a paged query. Default value: **20**.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// >You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of task sources.
	TaskSources []*string `json:"TaskSources,omitempty" xml:"TaskSources,omitempty" type:"Repeated"`
}

func (s ListCheckItemRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCheckItemRequest) GoString() string {
	return s.String()
}

func (s *ListCheckItemRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListCheckItemRequest) GetLang() *string {
	return s.Lang
}

func (s *ListCheckItemRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCheckItemRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListCheckItemRequest) GetTaskSources() []*string {
	return s.TaskSources
}

func (s *ListCheckItemRequest) SetCurrentPage(v int32) *ListCheckItemRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListCheckItemRequest) SetLang(v string) *ListCheckItemRequest {
	s.Lang = &v
	return s
}

func (s *ListCheckItemRequest) SetPageSize(v int32) *ListCheckItemRequest {
	s.PageSize = &v
	return s
}

func (s *ListCheckItemRequest) SetResourceDirectoryAccountId(v int64) *ListCheckItemRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListCheckItemRequest) SetTaskSources(v []*string) *ListCheckItemRequest {
	s.TaskSources = v
	return s
}

func (s *ListCheckItemRequest) Validate() error {
	return dara.Validate(s)
}
