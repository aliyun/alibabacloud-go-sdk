// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDnsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *ModifyDnsRequest
	GetClusterId() *string
	SetHostAliases(v []*ModifyDnsRequestHostAliases) *ModifyDnsRequest
	GetHostAliases() []*ModifyDnsRequestHostAliases
	SetInstanceId(v string) *ModifyDnsRequest
	GetInstanceId() *string
	SetRegionId(v string) *ModifyDnsRequest
	GetRegionId() *string
}

type ModifyDnsRequest struct {
	// The cluster ID.
	//
	// example:
	//
	// a6f35c0ff7****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The list of mappings between hostnames and IP addresses.
	//
	// This parameter is required.
	HostAliases []*ModifyDnsRequestHostAliases `json:"HostAliases,omitempty" xml:"HostAliases,omitempty" type:"Repeated"`
	// The workspace ID.
	//
	// example:
	//
	// f-cn-wwo36qj****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The region ID of the workspace.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ModifyDnsRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDnsRequest) GoString() string {
	return s.String()
}

func (s *ModifyDnsRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *ModifyDnsRequest) GetHostAliases() []*ModifyDnsRequestHostAliases {
	return s.HostAliases
}

func (s *ModifyDnsRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyDnsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyDnsRequest) SetClusterId(v string) *ModifyDnsRequest {
	s.ClusterId = &v
	return s
}

func (s *ModifyDnsRequest) SetHostAliases(v []*ModifyDnsRequestHostAliases) *ModifyDnsRequest {
	s.HostAliases = v
	return s
}

func (s *ModifyDnsRequest) SetInstanceId(v string) *ModifyDnsRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyDnsRequest) SetRegionId(v string) *ModifyDnsRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyDnsRequest) Validate() error {
	if s.HostAliases != nil {
		for _, item := range s.HostAliases {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ModifyDnsRequestHostAliases struct {
	// The list of hostnames mapped to the IP address.
	HostNames []*string `json:"HostNames,omitempty" xml:"HostNames,omitempty" type:"Repeated"`
	// The IP address corresponding to the hostname.
	//
	// example:
	//
	// 192.0.2.20
	Ip *string `json:"Ip,omitempty" xml:"Ip,omitempty"`
}

func (s ModifyDnsRequestHostAliases) String() string {
	return dara.Prettify(s)
}

func (s ModifyDnsRequestHostAliases) GoString() string {
	return s.String()
}

func (s *ModifyDnsRequestHostAliases) GetHostNames() []*string {
	return s.HostNames
}

func (s *ModifyDnsRequestHostAliases) GetIp() *string {
	return s.Ip
}

func (s *ModifyDnsRequestHostAliases) SetHostNames(v []*string) *ModifyDnsRequestHostAliases {
	s.HostNames = v
	return s
}

func (s *ModifyDnsRequestHostAliases) SetIp(v string) *ModifyDnsRequestHostAliases {
	s.Ip = &v
	return s
}

func (s *ModifyDnsRequestHostAliases) Validate() error {
	return dara.Validate(s)
}
