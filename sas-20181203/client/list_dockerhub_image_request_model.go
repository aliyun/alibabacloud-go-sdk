// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDockerhubImageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetQuery(v string) *ListDockerhubImageRequest
	GetQuery() *string
	SetResourceDirectoryAccountId(v int64) *ListDockerhubImageRequest
	GetResourceDirectoryAccountId() *int64
}

type ListDockerhubImageRequest struct {
	// The image query condition. Supports queries in the `[namespace/]repoName[:version]` format. The query conditions in `[]` are optional.
	//
	// This parameter is required.
	//
	// example:
	//
	// python:3.9
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListDockerhubImageRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDockerhubImageRequest) GoString() string {
	return s.String()
}

func (s *ListDockerhubImageRequest) GetQuery() *string {
	return s.Query
}

func (s *ListDockerhubImageRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListDockerhubImageRequest) SetQuery(v string) *ListDockerhubImageRequest {
	s.Query = &v
	return s
}

func (s *ListDockerhubImageRequest) SetResourceDirectoryAccountId(v int64) *ListDockerhubImageRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListDockerhubImageRequest) Validate() error {
	return dara.Validate(s)
}
