// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFilter(v string) *ListInstancesRequest
	GetFilter() *string
	SetPageNumber(v int32) *ListInstancesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListInstancesRequest
	GetPageSize() *int32
	SetResourceGroupId(v string) *ListInstancesRequest
	GetResourceGroupId() *string
	SetSeriesCodes(v []*string) *ListInstancesRequest
	GetSeriesCodes() []*string
	SetStorageSecretKey(v string) *ListInstancesRequest
	GetStorageSecretKey() *string
	SetTags(v string) *ListInstancesRequest
	GetTags() *string
}

type ListInstancesRequest struct {
	// The filter condition for the query. If this parameter is not specified, all instances are queried.
	//
	// example:
	//
	// rmq-cn-7e22ody****
	Filter *string `json:"filter,omitempty" xml:"filter,omitempty"`
	// The page number of the returned results.
	//
	// Valid values: 1 to 100000000.
	//
	// If the specified value is less than 1, the system defaults to 1. If the specified value is greater than 100000000, the system defaults to 100000000.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries to return on each page.
	//
	// Valid values: 10 to 200.
	//
	// If the specified value is less than 10, the system defaults to 10. If the specified value is greater than 200, the system defaults to 200.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The ID of the resource group to which the instance belongs.
	//
	// example:
	//
	// rg-acfmx7caj******
	ResourceGroupId *string `json:"resourceGroupId,omitempty" xml:"resourceGroupId,omitempty"`
	// The primary series code of the instance.
	//
	// Valid values:
	//
	// - standard: Standard Edition.
	//
	// - ultimate: Platinum Edition.
	//
	// - professional: Professional Edition.
	//
	// - dedicated: Exclusive Edition.
	//
	// - shared: Shared Edition.
	SeriesCodes []*string `json:"seriesCodes,omitempty" xml:"seriesCodes,omitempty" type:"Repeated"`
	// The storage encryption key.
	//
	// example:
	//
	// key-abcdefgh12345678ijkl
	StorageSecretKey *string `json:"storageSecretKey,omitempty" xml:"storageSecretKey,omitempty"`
	// The list of resource tags used to filter instances.
	//
	// example:
	//
	// [{"key": "rmq-test", "value": "test"}]
	Tags *string `json:"tags,omitempty" xml:"tags,omitempty"`
}

func (s ListInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListInstancesRequest) GoString() string {
	return s.String()
}

func (s *ListInstancesRequest) GetFilter() *string {
	return s.Filter
}

func (s *ListInstancesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListInstancesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListInstancesRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListInstancesRequest) GetSeriesCodes() []*string {
	return s.SeriesCodes
}

func (s *ListInstancesRequest) GetStorageSecretKey() *string {
	return s.StorageSecretKey
}

func (s *ListInstancesRequest) GetTags() *string {
	return s.Tags
}

func (s *ListInstancesRequest) SetFilter(v string) *ListInstancesRequest {
	s.Filter = &v
	return s
}

func (s *ListInstancesRequest) SetPageNumber(v int32) *ListInstancesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListInstancesRequest) SetPageSize(v int32) *ListInstancesRequest {
	s.PageSize = &v
	return s
}

func (s *ListInstancesRequest) SetResourceGroupId(v string) *ListInstancesRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListInstancesRequest) SetSeriesCodes(v []*string) *ListInstancesRequest {
	s.SeriesCodes = v
	return s
}

func (s *ListInstancesRequest) SetStorageSecretKey(v string) *ListInstancesRequest {
	s.StorageSecretKey = &v
	return s
}

func (s *ListInstancesRequest) SetTags(v string) *ListInstancesRequest {
	s.Tags = &v
	return s
}

func (s *ListInstancesRequest) Validate() error {
	return dara.Validate(s)
}
