// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateEgressProxyIpPoolAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *UpdateEgressProxyIpPoolAttributeRequest
	GetClientToken() *string
	SetDescription(v string) *UpdateEgressProxyIpPoolAttributeRequest
	GetDescription() *string
	SetDryRun(v bool) *UpdateEgressProxyIpPoolAttributeRequest
	GetDryRun() *bool
	SetEgressProxyIpPoolId(v string) *UpdateEgressProxyIpPoolAttributeRequest
	GetEgressProxyIpPoolId() *string
	SetEgressProxyIpPoolName(v string) *UpdateEgressProxyIpPoolAttributeRequest
	GetEgressProxyIpPoolName() *string
	SetHashFactor(v string) *UpdateEgressProxyIpPoolAttributeRequest
	GetHashFactor() *string
	SetHashHeaderName(v string) *UpdateEgressProxyIpPoolAttributeRequest
	GetHashHeaderName() *string
	SetScheduler(v string) *UpdateEgressProxyIpPoolAttributeRequest
	GetScheduler() *string
}

type UpdateEgressProxyIpPoolAttributeRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value, but you must ensure that it is unique among different requests. The ClientToken parameter can contain only ASCII characters.
	//
	// > Note If you do not specify this parameter, the system automatically uses the RequestId of the API request as the ClientToken. The RequestId of each API request is unique.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The description of the egress proxy IP address pool. The description must be 2 to 256 characters in length, and can contain Chinese and English characters and digits. It can also contain commas (,), periods (.), semicolons (;), forward slashes (/), at signs (@), underscores (_), and hyphens (-).
	//
	// example:
	//
	// testEpg
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether to perform a dry run. Valid values:
	//
	// - **true**: performs a dry run and does not update the attributes of the egress proxy IP address pool. The system checks whether required parameters are specified, the request format is valid, and the service limits are met. If the request fails the dry run, an error message is returned. If the request passes the dry run, the DryRunOperation error code is returned.
	//
	// - **false*	- (default): sends a normal request. If the request passes the dry run, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the egress proxy IP address pool.
	//
	// This parameter is required.
	//
	// example:
	//
	// eppool-gw80606a59ecc101****
	EgressProxyIpPoolId *string `json:"EgressProxyIpPoolId,omitempty" xml:"EgressProxyIpPoolId,omitempty"`
	// The name of the egress proxy IP address pool. The name must be 2 to 128 characters in length, and must start with a letter or a Chinese character. It can contain digits, periods (.), underscores (_), and hyphens (-).
	//
	// example:
	//
	// testEpg
	EgressProxyIpPoolName *string `json:"EgressProxyIpPoolName,omitempty" xml:"EgressProxyIpPoolName,omitempty"`
	// The hash factor used for consistent hashing. This parameter is required when the Scheduler parameter is set to ConsistentHash. Valid values:
	//
	// - **SourceIP**: source IP address.
	//
	// - **FiveTuple**: 5-tuple.
	//
	// - **HttpHeader**: HTTP request header. If you set this parameter to HttpHeader, you must also specify the name of the HTTP request header.
	//
	// example:
	//
	// FiveTuple
	HashFactor *string `json:"HashFactor,omitempty" xml:"HashFactor,omitempty"`
	// The name of the custom hash request header. This parameter is required when the HashFactor parameter is set to HttpHeader. The name must be 1 to 128 characters in length.
	//
	// example:
	//
	// X-Forwarded-For
	HashHeaderName *string `json:"HashHeaderName,omitempty" xml:"HashHeaderName,omitempty"`
	// The scheduling algorithm for egress IP addresses, which specifies how an egress IP address is selected from the IP address pool. Valid values:
	//
	// - **Random**: random scheduling.
	//
	// - **ConsistentHash**: consistent hashing. If you set this parameter to ConsistentHash, you must specify the HashFactor parameter.
	//
	// example:
	//
	// Random
	Scheduler *string `json:"Scheduler,omitempty" xml:"Scheduler,omitempty"`
}

func (s UpdateEgressProxyIpPoolAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateEgressProxyIpPoolAttributeRequest) GoString() string {
	return s.String()
}

func (s *UpdateEgressProxyIpPoolAttributeRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateEgressProxyIpPoolAttributeRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateEgressProxyIpPoolAttributeRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpdateEgressProxyIpPoolAttributeRequest) GetEgressProxyIpPoolId() *string {
	return s.EgressProxyIpPoolId
}

func (s *UpdateEgressProxyIpPoolAttributeRequest) GetEgressProxyIpPoolName() *string {
	return s.EgressProxyIpPoolName
}

func (s *UpdateEgressProxyIpPoolAttributeRequest) GetHashFactor() *string {
	return s.HashFactor
}

func (s *UpdateEgressProxyIpPoolAttributeRequest) GetHashHeaderName() *string {
	return s.HashHeaderName
}

func (s *UpdateEgressProxyIpPoolAttributeRequest) GetScheduler() *string {
	return s.Scheduler
}

func (s *UpdateEgressProxyIpPoolAttributeRequest) SetClientToken(v string) *UpdateEgressProxyIpPoolAttributeRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateEgressProxyIpPoolAttributeRequest) SetDescription(v string) *UpdateEgressProxyIpPoolAttributeRequest {
	s.Description = &v
	return s
}

func (s *UpdateEgressProxyIpPoolAttributeRequest) SetDryRun(v bool) *UpdateEgressProxyIpPoolAttributeRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateEgressProxyIpPoolAttributeRequest) SetEgressProxyIpPoolId(v string) *UpdateEgressProxyIpPoolAttributeRequest {
	s.EgressProxyIpPoolId = &v
	return s
}

func (s *UpdateEgressProxyIpPoolAttributeRequest) SetEgressProxyIpPoolName(v string) *UpdateEgressProxyIpPoolAttributeRequest {
	s.EgressProxyIpPoolName = &v
	return s
}

func (s *UpdateEgressProxyIpPoolAttributeRequest) SetHashFactor(v string) *UpdateEgressProxyIpPoolAttributeRequest {
	s.HashFactor = &v
	return s
}

func (s *UpdateEgressProxyIpPoolAttributeRequest) SetHashHeaderName(v string) *UpdateEgressProxyIpPoolAttributeRequest {
	s.HashHeaderName = &v
	return s
}

func (s *UpdateEgressProxyIpPoolAttributeRequest) SetScheduler(v string) *UpdateEgressProxyIpPoolAttributeRequest {
	s.Scheduler = &v
	return s
}

func (s *UpdateEgressProxyIpPoolAttributeRequest) Validate() error {
	return dara.Validate(s)
}
