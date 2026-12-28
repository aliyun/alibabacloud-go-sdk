// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeContainerAppsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *DescribeContainerAppsRequest
	GetClusterId() *string
	SetCurrentPage(v int32) *DescribeContainerAppsRequest
	GetCurrentPage() *int32
	SetFieldValue(v string) *DescribeContainerAppsRequest
	GetFieldValue() *string
	SetPageSize(v int32) *DescribeContainerAppsRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeContainerAppsRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeContainerAppsRequest struct {
	// The ID of the container cluster. Note: This parameter is required. If it is not provided, the service returns an HTTP 400 error with error code -101. Automated tools must treat this parameter as required and provide it before the call.
	//
	// example:
	//
	// ca0a686115432429ca26cf780f5e9fff5
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The page number for paging during a paged query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The application value to query. Fuzzy match is supported.
	//
	// example:
	//
	// cas-adad-qeqwe
	FieldValue *string `json:"FieldValue,omitempty" xml:"FieldValue,omitempty"`
	// The maximum number of entries to return on each page for paging in a paged query. The default value is 20. If this parameter is left empty, 20 entries are returned by default. > Specify a value for PageSize.
	//
	// This parameter is required.
	//
	// example:
	//
	// 200
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account). > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeContainerAppsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeContainerAppsRequest) GoString() string {
	return s.String()
}

func (s *DescribeContainerAppsRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *DescribeContainerAppsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeContainerAppsRequest) GetFieldValue() *string {
	return s.FieldValue
}

func (s *DescribeContainerAppsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeContainerAppsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeContainerAppsRequest) SetClusterId(v string) *DescribeContainerAppsRequest {
	s.ClusterId = &v
	return s
}

func (s *DescribeContainerAppsRequest) SetCurrentPage(v int32) *DescribeContainerAppsRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeContainerAppsRequest) SetFieldValue(v string) *DescribeContainerAppsRequest {
	s.FieldValue = &v
	return s
}

func (s *DescribeContainerAppsRequest) SetPageSize(v int32) *DescribeContainerAppsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeContainerAppsRequest) SetResourceDirectoryAccountId(v int64) *DescribeContainerAppsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeContainerAppsRequest) Validate() error {
	return dara.Validate(s)
}
