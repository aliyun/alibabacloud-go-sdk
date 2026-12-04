// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateIpamResourceCidrRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *UpdateIpamResourceCidrRequest
	GetClientToken() *string
	SetCurrentIpamScopeId(v string) *UpdateIpamResourceCidrRequest
	GetCurrentIpamScopeId() *string
	SetDestinationIpamScopeId(v string) *UpdateIpamResourceCidrRequest
	GetDestinationIpamScopeId() *string
	SetDryRun(v bool) *UpdateIpamResourceCidrRequest
	GetDryRun() *bool
	SetOwnerAccount(v string) *UpdateIpamResourceCidrRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *UpdateIpamResourceCidrRequest
	GetOwnerId() *int64
	SetRegionId(v string) *UpdateIpamResourceCidrRequest
	GetRegionId() *string
	SetResource(v []*UpdateIpamResourceCidrRequestResource) *UpdateIpamResourceCidrRequest
	GetResource() []*UpdateIpamResourceCidrRequestResource
	SetResourceOwnerAccount(v string) *UpdateIpamResourceCidrRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *UpdateIpamResourceCidrRequest
	GetResourceOwnerId() *int64
}

type UpdateIpamResourceCidrRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, but you must ensure that it is unique among different requests. The client token can contain only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the RequestId of the API request as the ClientToken. The RequestId of each API request is different.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426655440000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The instance ID of the current IPAM scope to which the resource belongs. Only IPAM scopes of the private network type are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// ipam-scope-glfmcyldpm8lsy****
	CurrentIpamScopeId *string `json:"CurrentIpamScopeId,omitempty" xml:"CurrentIpamScopeId,omitempty"`
	// The instance ID of the destination IPAM scope to which you want to shift the resource. Only IPAM scopes of the private network type are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// ipam-scope-8wiontzmiy6cg0****
	DestinationIpamScopeId *string `json:"DestinationIpamScopeId,omitempty" xml:"DestinationIpamScopeId,omitempty"`
	// Specifies whether to perform a dry run. Valid values:
	//
	// - **true**: performs a dry run without moving the resources. The system checks the required parameters, request format, and service limits. If the request fails the check, the corresponding error is returned. If the request passes the check, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): sends the actual request. If the request passes the check, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// false
	DryRun       *bool   `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The ID of the region where IPAM is hosted. You can call the [DescribeRegions](https://help.aliyun.com/document_detail/36063.html) operation to query the region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The list of resources to be moved. You can move up to 20 resources in a single request.
	//
	// This parameter is required.
	Resource             []*UpdateIpamResourceCidrRequestResource `json:"Resource,omitempty" xml:"Resource,omitempty" type:"Repeated"`
	ResourceOwnerAccount *string                                  `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64                                   `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s UpdateIpamResourceCidrRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateIpamResourceCidrRequest) GoString() string {
	return s.String()
}

func (s *UpdateIpamResourceCidrRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateIpamResourceCidrRequest) GetCurrentIpamScopeId() *string {
	return s.CurrentIpamScopeId
}

func (s *UpdateIpamResourceCidrRequest) GetDestinationIpamScopeId() *string {
	return s.DestinationIpamScopeId
}

func (s *UpdateIpamResourceCidrRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpdateIpamResourceCidrRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *UpdateIpamResourceCidrRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *UpdateIpamResourceCidrRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *UpdateIpamResourceCidrRequest) GetResource() []*UpdateIpamResourceCidrRequestResource {
	return s.Resource
}

func (s *UpdateIpamResourceCidrRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *UpdateIpamResourceCidrRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *UpdateIpamResourceCidrRequest) SetClientToken(v string) *UpdateIpamResourceCidrRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateIpamResourceCidrRequest) SetCurrentIpamScopeId(v string) *UpdateIpamResourceCidrRequest {
	s.CurrentIpamScopeId = &v
	return s
}

func (s *UpdateIpamResourceCidrRequest) SetDestinationIpamScopeId(v string) *UpdateIpamResourceCidrRequest {
	s.DestinationIpamScopeId = &v
	return s
}

func (s *UpdateIpamResourceCidrRequest) SetDryRun(v bool) *UpdateIpamResourceCidrRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateIpamResourceCidrRequest) SetOwnerAccount(v string) *UpdateIpamResourceCidrRequest {
	s.OwnerAccount = &v
	return s
}

func (s *UpdateIpamResourceCidrRequest) SetOwnerId(v int64) *UpdateIpamResourceCidrRequest {
	s.OwnerId = &v
	return s
}

func (s *UpdateIpamResourceCidrRequest) SetRegionId(v string) *UpdateIpamResourceCidrRequest {
	s.RegionId = &v
	return s
}

func (s *UpdateIpamResourceCidrRequest) SetResource(v []*UpdateIpamResourceCidrRequestResource) *UpdateIpamResourceCidrRequest {
	s.Resource = v
	return s
}

func (s *UpdateIpamResourceCidrRequest) SetResourceOwnerAccount(v string) *UpdateIpamResourceCidrRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *UpdateIpamResourceCidrRequest) SetResourceOwnerId(v int64) *UpdateIpamResourceCidrRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *UpdateIpamResourceCidrRequest) Validate() error {
	if s.Resource != nil {
		for _, item := range s.Resource {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateIpamResourceCidrRequestResource struct {
	// The CIDR block of the resource to be moved. Only IPv4 CIDR blocks are supported. IPv6 CIDR blocks cannot be moved.
	//
	// example:
	//
	// 192.168.1.0/24
	ResourceCidr *string `json:"ResourceCidr,omitempty" xml:"ResourceCidr,omitempty"`
	// The instance ID of the resource to shift. Only VPC-type resources support the shift operation. vSwitch-type resources shift together with the VPC-type resources.
	//
	// example:
	//
	// vpc-bp16qjewdsunr41m1****
	ResourceId *string `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
}

func (s UpdateIpamResourceCidrRequestResource) String() string {
	return dara.Prettify(s)
}

func (s UpdateIpamResourceCidrRequestResource) GoString() string {
	return s.String()
}

func (s *UpdateIpamResourceCidrRequestResource) GetResourceCidr() *string {
	return s.ResourceCidr
}

func (s *UpdateIpamResourceCidrRequestResource) GetResourceId() *string {
	return s.ResourceId
}

func (s *UpdateIpamResourceCidrRequestResource) SetResourceCidr(v string) *UpdateIpamResourceCidrRequestResource {
	s.ResourceCidr = &v
	return s
}

func (s *UpdateIpamResourceCidrRequestResource) SetResourceId(v string) *UpdateIpamResourceCidrRequestResource {
	s.ResourceId = &v
	return s
}

func (s *UpdateIpamResourceCidrRequestResource) Validate() error {
	return dara.Validate(s)
}
