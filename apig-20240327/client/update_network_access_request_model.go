// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNetworkAccessRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndpointSecurityGroupId(v string) *UpdateNetworkAccessRequest
	GetEndpointSecurityGroupId() *string
	SetExpectedOperationId(v string) *UpdateNetworkAccessRequest
	GetExpectedOperationId() *string
	SetNetworkAccessType(v string) *UpdateNetworkAccessRequest
	GetNetworkAccessType() *string
}

type UpdateNetworkAccessRequest struct {
	// The ID of the unmanaged security group required when adding a private network endpoint. The security group must belong to the original user VPC. Security groups are not changed for other directions. For explicit retries, use the original operation parameters.
	//
	// example:
	//
	// sg-bp1abc1234567890****
	EndpointSecurityGroupId *string `json:"endpointSecurityGroupId,omitempty" xml:"endpointSecurityGroupId,omitempty"`
	// The ID of the original operation for explicit retries. The ID must match the current incomplete operation or the most recently completed operation that has not been overridden by a subsequent operation. The target and security group parameters must be consistent. An overridden old ID returns a conflict.
	//
	// example:
	//
	// b6324124-9abd-4166-845a-332e7730a141
	ExpectedOperationId *string `json:"expectedOperationId,omitempty" xml:"expectedOperationId,omitempty"`
	// The expected network access type after the change. For example, if public network access is added to a private network gateway, set this parameter to private&pubnet. If private network access is removed from a gateway that supports both public and private network access, set this parameter to pubnet.
	//
	// This parameter is required.
	//
	// example:
	//
	// private&pubnet
	NetworkAccessType *string `json:"networkAccessType,omitempty" xml:"networkAccessType,omitempty"`
}

func (s UpdateNetworkAccessRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateNetworkAccessRequest) GoString() string {
	return s.String()
}

func (s *UpdateNetworkAccessRequest) GetEndpointSecurityGroupId() *string {
	return s.EndpointSecurityGroupId
}

func (s *UpdateNetworkAccessRequest) GetExpectedOperationId() *string {
	return s.ExpectedOperationId
}

func (s *UpdateNetworkAccessRequest) GetNetworkAccessType() *string {
	return s.NetworkAccessType
}

func (s *UpdateNetworkAccessRequest) SetEndpointSecurityGroupId(v string) *UpdateNetworkAccessRequest {
	s.EndpointSecurityGroupId = &v
	return s
}

func (s *UpdateNetworkAccessRequest) SetExpectedOperationId(v string) *UpdateNetworkAccessRequest {
	s.ExpectedOperationId = &v
	return s
}

func (s *UpdateNetworkAccessRequest) SetNetworkAccessType(v string) *UpdateNetworkAccessRequest {
	s.NetworkAccessType = &v
	return s
}

func (s *UpdateNetworkAccessRequest) Validate() error {
	return dara.Validate(s)
}
