// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTenantObjectBindingsByAsyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetKey(v string) *ListTenantObjectBindingsByAsyncRequest
	GetKey() *string
	SetMarker(v string) *ListTenantObjectBindingsByAsyncRequest
	GetMarker() *string
	SetMaxItem(v int32) *ListTenantObjectBindingsByAsyncRequest
	GetMaxItem() *int32
	SetName(v string) *ListTenantObjectBindingsByAsyncRequest
	GetName() *string
	SetRegionId(v string) *ListTenantObjectBindingsByAsyncRequest
	GetRegionId() *string
	SetTenantId(v string) *ListTenantObjectBindingsByAsyncRequest
	GetTenantId() *string
	SetType(v string) *ListTenantObjectBindingsByAsyncRequest
	GetType() *string
}

type ListTenantObjectBindingsByAsyncRequest struct {
	// The query dimension. A value of project indicates that resources bound to a specified project are queried. A value of tenant indicates that projects bound to a specified resource are queried.
	//
	// This parameter is required.
	//
	// example:
	//
	// tenant
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The pagination cursor. This parameter can be omitted for the first query. To query the next page, pass the marker returned from the previous page.
	//
	// example:
	//
	// next-page-token
	Marker *string `json:"marker,omitempty" xml:"marker,omitempty"`
	// The maximum number of records to query per page. Default value: 10. If a value greater than 10 is specified, it is processed as 10.
	//
	// example:
	//
	// 10
	MaxItem *int32 `json:"maxItem,omitempty" xml:"maxItem,omitempty"`
	// The name of the bound object. If key is project, specify the project name. If key is tenant, specify the tenant resource name.
	//
	// This parameter is required.
	//
	// example:
	//
	// example_quota
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The MaxCompute region ID where the resource resides. If omitted, the region in the call context is used.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The MaxCompute tenant ID. If omitted, the tenant in the call context is used.
	//
	// example:
	//
	// 123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The type of the resource to attach. Common valid values include QUOTA (quota), NETWORKLINK (network connectivity), SERVER (external data source), and IMAGE (image).
	//
	// This parameter is required.
	//
	// example:
	//
	// QUOTA
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListTenantObjectBindingsByAsyncRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTenantObjectBindingsByAsyncRequest) GoString() string {
	return s.String()
}

func (s *ListTenantObjectBindingsByAsyncRequest) GetKey() *string {
	return s.Key
}

func (s *ListTenantObjectBindingsByAsyncRequest) GetMarker() *string {
	return s.Marker
}

func (s *ListTenantObjectBindingsByAsyncRequest) GetMaxItem() *int32 {
	return s.MaxItem
}

func (s *ListTenantObjectBindingsByAsyncRequest) GetName() *string {
	return s.Name
}

func (s *ListTenantObjectBindingsByAsyncRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListTenantObjectBindingsByAsyncRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListTenantObjectBindingsByAsyncRequest) GetType() *string {
	return s.Type
}

func (s *ListTenantObjectBindingsByAsyncRequest) SetKey(v string) *ListTenantObjectBindingsByAsyncRequest {
	s.Key = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncRequest) SetMarker(v string) *ListTenantObjectBindingsByAsyncRequest {
	s.Marker = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncRequest) SetMaxItem(v int32) *ListTenantObjectBindingsByAsyncRequest {
	s.MaxItem = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncRequest) SetName(v string) *ListTenantObjectBindingsByAsyncRequest {
	s.Name = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncRequest) SetRegionId(v string) *ListTenantObjectBindingsByAsyncRequest {
	s.RegionId = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncRequest) SetTenantId(v string) *ListTenantObjectBindingsByAsyncRequest {
	s.TenantId = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncRequest) SetType(v string) *ListTenantObjectBindingsByAsyncRequest {
	s.Type = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncRequest) Validate() error {
	return dara.Validate(s)
}
