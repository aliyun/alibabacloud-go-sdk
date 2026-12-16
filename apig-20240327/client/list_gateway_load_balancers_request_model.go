// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGatewayLoadBalancersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAll(v bool) *ListGatewayLoadBalancersRequest
	GetAll() *bool
	SetLoadBalancerId(v string) *ListGatewayLoadBalancersRequest
	GetLoadBalancerId() *string
	SetNetwork(v string) *ListGatewayLoadBalancersRequest
	GetNetwork() *string
	SetRelated(v bool) *ListGatewayLoadBalancersRequest
	GetRelated() *bool
	SetType(v string) *ListGatewayLoadBalancersRequest
	GetType() *string
	SetVpcId(v string) *ListGatewayLoadBalancersRequest
	GetVpcId() *string
}

type ListGatewayLoadBalancersRequest struct {
	// Specifies whether to return all instances in the optional list mode. This parameter affects the pagination and filtering strategies.
	//
	// example:
	//
	// false
	All *bool `json:"all,omitempty" xml:"all,omitempty"`
	// The exact ID of the load balancer instance. In the optional list mode, this parameter is used to query details by ID.
	//
	// example:
	//
	// lb-xxxx
	LoadBalancerId *string `json:"loadBalancerId,omitempty" xml:"loadBalancerId,omitempty"`
	// The filter for the network type.
	//
	// example:
	//
	// Internet
	Network *string `json:"network,omitempty" xml:"network,omitempty"`
	// The mode switch. If set to true, the API returns the list of load balancers associated with the gateway by reading database relationships. If set to false or left empty, the API uses the optional list mode and calls the SLB or NLB POP API to filter bindable instances. Set this parameter to true to retrieve the associated load balancers. In the default mode where related is false, calling the SLB or NLB POP API to filter bindable instances may return a 500 error due to backend data issues in common scenarios.
	//
	// example:
	//
	// false
	Related *bool `json:"related,omitempty" xml:"related,omitempty"`
	// The filter for the load balancer type.
	//
	// example:
	//
	// NLB
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The filter for the VPC. In the optional list mode, this parameter filters instances within the specified VPC. If type is set to NLB and related is not set to true, this parameter is required. Otherwise, the API returns a 500 error.
	//
	// example:
	//
	// vpc-xxxx
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s ListGatewayLoadBalancersRequest) String() string {
	return dara.Prettify(s)
}

func (s ListGatewayLoadBalancersRequest) GoString() string {
	return s.String()
}

func (s *ListGatewayLoadBalancersRequest) GetAll() *bool {
	return s.All
}

func (s *ListGatewayLoadBalancersRequest) GetLoadBalancerId() *string {
	return s.LoadBalancerId
}

func (s *ListGatewayLoadBalancersRequest) GetNetwork() *string {
	return s.Network
}

func (s *ListGatewayLoadBalancersRequest) GetRelated() *bool {
	return s.Related
}

func (s *ListGatewayLoadBalancersRequest) GetType() *string {
	return s.Type
}

func (s *ListGatewayLoadBalancersRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *ListGatewayLoadBalancersRequest) SetAll(v bool) *ListGatewayLoadBalancersRequest {
	s.All = &v
	return s
}

func (s *ListGatewayLoadBalancersRequest) SetLoadBalancerId(v string) *ListGatewayLoadBalancersRequest {
	s.LoadBalancerId = &v
	return s
}

func (s *ListGatewayLoadBalancersRequest) SetNetwork(v string) *ListGatewayLoadBalancersRequest {
	s.Network = &v
	return s
}

func (s *ListGatewayLoadBalancersRequest) SetRelated(v bool) *ListGatewayLoadBalancersRequest {
	s.Related = &v
	return s
}

func (s *ListGatewayLoadBalancersRequest) SetType(v string) *ListGatewayLoadBalancersRequest {
	s.Type = &v
	return s
}

func (s *ListGatewayLoadBalancersRequest) SetVpcId(v string) *ListGatewayLoadBalancersRequest {
	s.VpcId = &v
	return s
}

func (s *ListGatewayLoadBalancersRequest) Validate() error {
	return dara.Validate(s)
}
