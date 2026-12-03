// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLoadBalancerOriginStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOriginStatus(v []*ListLoadBalancerOriginStatusResponseBodyOriginStatus) *ListLoadBalancerOriginStatusResponseBody
	GetOriginStatus() []*ListLoadBalancerOriginStatusResponseBodyOriginStatus
	SetRequestId(v string) *ListLoadBalancerOriginStatusResponseBody
	GetRequestId() *string
}

type ListLoadBalancerOriginStatusResponseBody struct {
	// The list of origin server statuses under the load balancing instance.
	OriginStatus []*ListLoadBalancerOriginStatusResponseBodyOriginStatus `json:"OriginStatus,omitempty" xml:"OriginStatus,omitempty" type:"Repeated"`
	// The request ID, which is used to track the request.
	//
	// example:
	//
	// 0AEDAF20-4DDF-4165-8750-47FF9C1929C9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListLoadBalancerOriginStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListLoadBalancerOriginStatusResponseBody) GoString() string {
	return s.String()
}

func (s *ListLoadBalancerOriginStatusResponseBody) GetOriginStatus() []*ListLoadBalancerOriginStatusResponseBodyOriginStatus {
	return s.OriginStatus
}

func (s *ListLoadBalancerOriginStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListLoadBalancerOriginStatusResponseBody) SetOriginStatus(v []*ListLoadBalancerOriginStatusResponseBodyOriginStatus) *ListLoadBalancerOriginStatusResponseBody {
	s.OriginStatus = v
	return s
}

func (s *ListLoadBalancerOriginStatusResponseBody) SetRequestId(v string) *ListLoadBalancerOriginStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListLoadBalancerOriginStatusResponseBody) Validate() error {
	if s.OriginStatus != nil {
		for _, item := range s.OriginStatus {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListLoadBalancerOriginStatusResponseBodyOriginStatus struct {
	// The ID of the load balancing instance.
	//
	// example:
	//
	// 99874066052****
	LoadBalancerId *int64 `json:"LoadBalancerId,omitempty" xml:"LoadBalancerId,omitempty"`
	// The origin server ID.
	//
	// example:
	//
	// 99750209487****
	OriginId *int64 `json:"OriginId,omitempty" xml:"OriginId,omitempty"`
	// The origin address pool ID.
	//
	// example:
	//
	// 99750209487****
	PoolId *int64 `json:"PoolId,omitempty" xml:"PoolId,omitempty"`
	// The type of the origin IPAM pool to which the origin server belongs under the load balancing instance. Only default_pool (default IPAM pool) is displayed. For other types, an empty string is returned.
	//
	// example:
	//
	// default_pool
	PoolType *string `json:"PoolType,omitempty" xml:"PoolType,omitempty"`
	// The reason for the probe failure.
	//
	// example:
	//
	// TCP connection error
	Reason *string `json:"Reason,omitempty" xml:"Reason,omitempty"`
	// The origin server status. Valid values:
	//
	// - healthy: The probe result indicates that the origin server is active.
	//
	// - unhealthy: The probe result indicates that the origin server is unavailable.
	//
	// - unknown: The status is unknown because the monitor has not probed the origin server yet.
	//
	// - undetected: The load balancing instance to which the origin server belongs is not bound to a monitor.
	//
	// example:
	//
	// healthy
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListLoadBalancerOriginStatusResponseBodyOriginStatus) String() string {
	return dara.Prettify(s)
}

func (s ListLoadBalancerOriginStatusResponseBodyOriginStatus) GoString() string {
	return s.String()
}

func (s *ListLoadBalancerOriginStatusResponseBodyOriginStatus) GetLoadBalancerId() *int64 {
	return s.LoadBalancerId
}

func (s *ListLoadBalancerOriginStatusResponseBodyOriginStatus) GetOriginId() *int64 {
	return s.OriginId
}

func (s *ListLoadBalancerOriginStatusResponseBodyOriginStatus) GetPoolId() *int64 {
	return s.PoolId
}

func (s *ListLoadBalancerOriginStatusResponseBodyOriginStatus) GetPoolType() *string {
	return s.PoolType
}

func (s *ListLoadBalancerOriginStatusResponseBodyOriginStatus) GetReason() *string {
	return s.Reason
}

func (s *ListLoadBalancerOriginStatusResponseBodyOriginStatus) GetStatus() *string {
	return s.Status
}

func (s *ListLoadBalancerOriginStatusResponseBodyOriginStatus) SetLoadBalancerId(v int64) *ListLoadBalancerOriginStatusResponseBodyOriginStatus {
	s.LoadBalancerId = &v
	return s
}

func (s *ListLoadBalancerOriginStatusResponseBodyOriginStatus) SetOriginId(v int64) *ListLoadBalancerOriginStatusResponseBodyOriginStatus {
	s.OriginId = &v
	return s
}

func (s *ListLoadBalancerOriginStatusResponseBodyOriginStatus) SetPoolId(v int64) *ListLoadBalancerOriginStatusResponseBodyOriginStatus {
	s.PoolId = &v
	return s
}

func (s *ListLoadBalancerOriginStatusResponseBodyOriginStatus) SetPoolType(v string) *ListLoadBalancerOriginStatusResponseBodyOriginStatus {
	s.PoolType = &v
	return s
}

func (s *ListLoadBalancerOriginStatusResponseBodyOriginStatus) SetReason(v string) *ListLoadBalancerOriginStatusResponseBodyOriginStatus {
	s.Reason = &v
	return s
}

func (s *ListLoadBalancerOriginStatusResponseBodyOriginStatus) SetStatus(v string) *ListLoadBalancerOriginStatusResponseBodyOriginStatus {
	s.Status = &v
	return s
}

func (s *ListLoadBalancerOriginStatusResponseBodyOriginStatus) Validate() error {
	return dara.Validate(s)
}
