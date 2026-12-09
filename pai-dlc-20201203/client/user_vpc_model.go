// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUserVpc interface {
	dara.Model
	String() string
	GoString() string
	SetDefaultRoute(v string) *UserVpc
	GetDefaultRoute() *string
	SetExtendedCIDRs(v []*string) *UserVpc
	GetExtendedCIDRs() []*string
	SetRoleChain(v string) *UserVpc
	GetRoleChain() *string
	SetSecurityGroupId(v string) *UserVpc
	GetSecurityGroupId() *string
	SetSwitchId(v string) *UserVpc
	GetSwitchId() *string
	SetVpcId(v string) *UserVpc
	GetVpcId() *string
}

type UserVpc struct {
	// The default route configuration. Valid values: eth0 and eth1. Currently, this parameter is used only in general-purpose computing 1.0 scenarios.
	//
	// example:
	//
	// eth1
	DefaultRoute *string `json:"DefaultRoute,omitempty" xml:"DefaultRoute,omitempty"`
	// The secondary CIDR block (route configuration).
	//
	// example:
	//
	// [
	//
	//   "192.168.0.0/24",
	//
	//   "192.168.1.0/24"
	//
	// ]
	ExtendedCIDRs []*string `json:"ExtendedCIDRs,omitempty" xml:"ExtendedCIDRs,omitempty" type:"Repeated"`
	// The role chain configuration.
	//
	// example:
	//
	// [
	//
	//   {
	//
	//     "roleType":"service",
	//
	//     "roleArn":"acs:ram::service account UID:role/roletoassumecustomerrole",
	//
	//     "assumeRoleFor": "service account UID"
	//
	//   },
	//
	//   {
	//
	//     "roleType":"service",
	//
	//     "roleArn":"acs:ram::end user UID:role/user-role",
	//
	//     "assumeRoleFor":"end user UID"
	//
	//   }
	//
	// ]
	RoleChain *string `json:"RoleChain,omitempty" xml:"RoleChain,omitempty"`
	// The security group ID.
	//
	// example:
	//
	// sg-xxx
	SecurityGroupId *string `json:"SecurityGroupId,omitempty" xml:"SecurityGroupId,omitempty"`
	// vSwitch ID
	//
	// example:
	//
	// vsw-xxx
	SwitchId *string `json:"SwitchId,omitempty" xml:"SwitchId,omitempty"`
	// Vpc ID
	//
	// example:
	//
	// vpc-xxx
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s UserVpc) String() string {
	return dara.Prettify(s)
}

func (s UserVpc) GoString() string {
	return s.String()
}

func (s *UserVpc) GetDefaultRoute() *string {
	return s.DefaultRoute
}

func (s *UserVpc) GetExtendedCIDRs() []*string {
	return s.ExtendedCIDRs
}

func (s *UserVpc) GetRoleChain() *string {
	return s.RoleChain
}

func (s *UserVpc) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *UserVpc) GetSwitchId() *string {
	return s.SwitchId
}

func (s *UserVpc) GetVpcId() *string {
	return s.VpcId
}

func (s *UserVpc) SetDefaultRoute(v string) *UserVpc {
	s.DefaultRoute = &v
	return s
}

func (s *UserVpc) SetExtendedCIDRs(v []*string) *UserVpc {
	s.ExtendedCIDRs = v
	return s
}

func (s *UserVpc) SetRoleChain(v string) *UserVpc {
	s.RoleChain = &v
	return s
}

func (s *UserVpc) SetSecurityGroupId(v string) *UserVpc {
	s.SecurityGroupId = &v
	return s
}

func (s *UserVpc) SetSwitchId(v string) *UserVpc {
	s.SwitchId = &v
	return s
}

func (s *UserVpc) SetVpcId(v string) *UserVpc {
	s.VpcId = &v
	return s
}

func (s *UserVpc) Validate() error {
	return dara.Validate(s)
}
