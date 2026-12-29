// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentImpactResourcesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIncidentId(v string) *ListIncidentImpactResourcesRequest
	GetIncidentId() *string
	SetPageNumber(v int32) *ListIncidentImpactResourcesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListIncidentImpactResourcesRequest
	GetPageSize() *int32
	SetResourceId(v string) *ListIncidentImpactResourcesRequest
	GetResourceId() *string
}

type ListIncidentImpactResourcesRequest struct {
	// 事件单号
	//
	// This parameter is required.
	IncidentId *string `json:"IncidentId,omitempty" xml:"IncidentId,omitempty"`
	// 页码，从1开始
	//
	// This parameter is required.
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// 每页条数
	//
	// This parameter is required.
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// 资源ID过滤
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
}

func (s ListIncidentImpactResourcesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactResourcesRequest) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactResourcesRequest) GetIncidentId() *string {
	return s.IncidentId
}

func (s *ListIncidentImpactResourcesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListIncidentImpactResourcesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListIncidentImpactResourcesRequest) GetResourceId() *string {
	return s.ResourceId
}

func (s *ListIncidentImpactResourcesRequest) SetIncidentId(v string) *ListIncidentImpactResourcesRequest {
	s.IncidentId = &v
	return s
}

func (s *ListIncidentImpactResourcesRequest) SetPageNumber(v int32) *ListIncidentImpactResourcesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListIncidentImpactResourcesRequest) SetPageSize(v int32) *ListIncidentImpactResourcesRequest {
	s.PageSize = &v
	return s
}

func (s *ListIncidentImpactResourcesRequest) SetResourceId(v string) *ListIncidentImpactResourcesRequest {
	s.ResourceId = &v
	return s
}

func (s *ListIncidentImpactResourcesRequest) Validate() error {
	return dara.Validate(s)
}
