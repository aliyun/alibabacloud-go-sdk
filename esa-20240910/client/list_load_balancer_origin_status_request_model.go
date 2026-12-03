// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLoadBalancerOriginStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLoadBalancerIds(v string) *ListLoadBalancerOriginStatusRequest
	GetLoadBalancerIds() *string
	SetPoolType(v string) *ListLoadBalancerOriginStatusRequest
	GetPoolType() *string
	SetSiteId(v int64) *ListLoadBalancerOriginStatusRequest
	GetSiteId() *int64
}

type ListLoadBalancerOriginStatusRequest struct {
	// The load balancing instance IDs. To query multiple load balancing instances, separate the IDs with commas. You can specify up to 100 load balancing instance IDs in a single request. You can invoke the [ListLoadBalancers](https://help.aliyun.com/document_detail/2868897.html) operation to obtain the load balancing instance IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// 99874066052****,100892832360****
	LoadBalancerIds *string `json:"LoadBalancerIds,omitempty" xml:"LoadBalancerIds,omitempty"`
	// The type of the origin IPAM pool. Various origin IPAM pools are configured under the load balancing instance, such as the default IPAM pool, fallback IPAM pool, and primary region IPAM pool. Only the status of origin servers in the default IPAM pool affects the status of the load balancing instance itself. If you set this parameter to default_pool, only the status of origin servers in the default origin IPAM pool under the load balancing instance is queried.
	//
	// example:
	//
	// default_pool
	PoolType *string `json:"PoolType,omitempty" xml:"PoolType,omitempty"`
	// The site ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1159101787****
	SiteId *int64 `json:"SiteId,omitempty" xml:"SiteId,omitempty"`
}

func (s ListLoadBalancerOriginStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s ListLoadBalancerOriginStatusRequest) GoString() string {
	return s.String()
}

func (s *ListLoadBalancerOriginStatusRequest) GetLoadBalancerIds() *string {
	return s.LoadBalancerIds
}

func (s *ListLoadBalancerOriginStatusRequest) GetPoolType() *string {
	return s.PoolType
}

func (s *ListLoadBalancerOriginStatusRequest) GetSiteId() *int64 {
	return s.SiteId
}

func (s *ListLoadBalancerOriginStatusRequest) SetLoadBalancerIds(v string) *ListLoadBalancerOriginStatusRequest {
	s.LoadBalancerIds = &v
	return s
}

func (s *ListLoadBalancerOriginStatusRequest) SetPoolType(v string) *ListLoadBalancerOriginStatusRequest {
	s.PoolType = &v
	return s
}

func (s *ListLoadBalancerOriginStatusRequest) SetSiteId(v int64) *ListLoadBalancerOriginStatusRequest {
	s.SiteId = &v
	return s
}

func (s *ListLoadBalancerOriginStatusRequest) Validate() error {
	return dara.Validate(s)
}
