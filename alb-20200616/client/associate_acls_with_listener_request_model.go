// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAssociateAclsWithListenerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAclIds(v []*string) *AssociateAclsWithListenerRequest
	GetAclIds() []*string
	SetAclType(v string) *AssociateAclsWithListenerRequest
	GetAclType() *string
	SetClientToken(v string) *AssociateAclsWithListenerRequest
	GetClientToken() *string
	SetDryRun(v bool) *AssociateAclsWithListenerRequest
	GetDryRun() *bool
	SetListenerId(v string) *AssociateAclsWithListenerRequest
	GetListenerId() *string
}

type AssociateAclsWithListenerRequest struct {
	// The ACL instance IDs. You can specify up to three ACL instance IDs.
	//
	// This parameter is required.
	AclIds []*string `json:"AclIds,omitempty" xml:"AclIds,omitempty" type:"Repeated"`
	// The access control type. Valid values:
	//
	// - **White**: specifies a whitelist. Only requests from the IP addresses or CIDR blocks in the Settings of the selected access control policy group are forwarded. Whitelists apply to scenarios in which you want to allow only specific IP addresses to access an application. Configuring a whitelist poses risks to your business. After a whitelist is configured, only the IP addresses in the whitelist can access the load balancing listener. If you enable a whitelist but do not add IP addresses to the access control policy group, the load balancing listener forwards all requests.
	//
	// - **Black**: specifies a blacklist. Requests from the IP addresses or CIDR blocks in the Settings of the selected access control policy group are not forwarded. Blacklists apply to scenarios in which you want to block access from specific IP addresses. If you enable a blacklist but do not add IP addresses to the access control policy group, the load balancing listener forwards all requests.
	//
	// This parameter is required.
	//
	// example:
	//
	// White
	AclType *string `json:"AclType,omitempty" xml:"AclType,omitempty"`
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value, and you must make sure that the value is unique among different requests. The client token can contain only ASCII characters.
	//
	// > If you do not set this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request is unique.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run. Valid values:
	//
	// - **true**: performs a dry run and does not associate the ACLs with the listener. The system checks whether the required parameters are set, and validates the request format and service limits. If the request fails the dry run, an error message is returned. If the request passes the dry run, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): performs a dry run and sends the actual request. If the request passes the dry run, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The listener instance ID. Before you invoke this operation, confirm that the Application Load Balancer (ALB) instance to which the listener belongs is not associated with a security group. After an ALB instance is associated with a security group, you cannot attach an access control policy to the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// lsn-bp1bpn0kn9*******
	ListenerId *string `json:"ListenerId,omitempty" xml:"ListenerId,omitempty"`
}

func (s AssociateAclsWithListenerRequest) String() string {
	return dara.Prettify(s)
}

func (s AssociateAclsWithListenerRequest) GoString() string {
	return s.String()
}

func (s *AssociateAclsWithListenerRequest) GetAclIds() []*string {
	return s.AclIds
}

func (s *AssociateAclsWithListenerRequest) GetAclType() *string {
	return s.AclType
}

func (s *AssociateAclsWithListenerRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *AssociateAclsWithListenerRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *AssociateAclsWithListenerRequest) GetListenerId() *string {
	return s.ListenerId
}

func (s *AssociateAclsWithListenerRequest) SetAclIds(v []*string) *AssociateAclsWithListenerRequest {
	s.AclIds = v
	return s
}

func (s *AssociateAclsWithListenerRequest) SetAclType(v string) *AssociateAclsWithListenerRequest {
	s.AclType = &v
	return s
}

func (s *AssociateAclsWithListenerRequest) SetClientToken(v string) *AssociateAclsWithListenerRequest {
	s.ClientToken = &v
	return s
}

func (s *AssociateAclsWithListenerRequest) SetDryRun(v bool) *AssociateAclsWithListenerRequest {
	s.DryRun = &v
	return s
}

func (s *AssociateAclsWithListenerRequest) SetListenerId(v string) *AssociateAclsWithListenerRequest {
	s.ListenerId = &v
	return s
}

func (s *AssociateAclsWithListenerRequest) Validate() error {
	return dara.Validate(s)
}
