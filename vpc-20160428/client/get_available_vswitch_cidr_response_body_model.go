// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAvailableVSwitchCidrResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAvailableCidrs(v []*GetAvailableVSwitchCidrResponseBodyAvailableCidrs) *GetAvailableVSwitchCidrResponseBody
	GetAvailableCidrs() []*GetAvailableVSwitchCidrResponseBodyAvailableCidrs
	SetRequestId(v string) *GetAvailableVSwitchCidrResponseBody
	GetRequestId() *string
	SetTotalCount(v string) *GetAvailableVSwitchCidrResponseBody
	GetTotalCount() *string
}

type GetAvailableVSwitchCidrResponseBody struct {
	// The list of available vSwitch CIDR blocks.
	AvailableCidrs []*GetAvailableVSwitchCidrResponseBodyAvailableCidrs `json:"AvailableCidrs,omitempty" xml:"AvailableCidrs,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// C6532AA8-D0F7-497F-A8EE-094126D441F5
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 1
	TotalCount *string `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s GetAvailableVSwitchCidrResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAvailableVSwitchCidrResponseBody) GoString() string {
	return s.String()
}

func (s *GetAvailableVSwitchCidrResponseBody) GetAvailableCidrs() []*GetAvailableVSwitchCidrResponseBodyAvailableCidrs {
	return s.AvailableCidrs
}

func (s *GetAvailableVSwitchCidrResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAvailableVSwitchCidrResponseBody) GetTotalCount() *string {
	return s.TotalCount
}

func (s *GetAvailableVSwitchCidrResponseBody) SetAvailableCidrs(v []*GetAvailableVSwitchCidrResponseBodyAvailableCidrs) *GetAvailableVSwitchCidrResponseBody {
	s.AvailableCidrs = v
	return s
}

func (s *GetAvailableVSwitchCidrResponseBody) SetRequestId(v string) *GetAvailableVSwitchCidrResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAvailableVSwitchCidrResponseBody) SetTotalCount(v string) *GetAvailableVSwitchCidrResponseBody {
	s.TotalCount = &v
	return s
}

func (s *GetAvailableVSwitchCidrResponseBody) Validate() error {
	if s.AvailableCidrs != nil {
		for _, item := range s.AvailableCidrs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetAvailableVSwitchCidrResponseBodyAvailableCidrs struct {
	// The available vSwitch CIDR block.
	//
	// example:
	//
	// 172.16.0.0/24
	CidrBlock *string `json:"CidrBlock,omitempty" xml:"CidrBlock,omitempty"`
	// The instance ID of the IPAM applicable scope.
	//
	// If the specified VPC is in an IPAM applicable scope where vSwitch conflict detection is enabled, this information is included in the response.
	//
	// example:
	//
	// ipam-scope-glfmcyldpm8lsy****
	IpamScopeId *string `json:"IpamScopeId,omitempty" xml:"IpamScopeId,omitempty"`
}

func (s GetAvailableVSwitchCidrResponseBodyAvailableCidrs) String() string {
	return dara.Prettify(s)
}

func (s GetAvailableVSwitchCidrResponseBodyAvailableCidrs) GoString() string {
	return s.String()
}

func (s *GetAvailableVSwitchCidrResponseBodyAvailableCidrs) GetCidrBlock() *string {
	return s.CidrBlock
}

func (s *GetAvailableVSwitchCidrResponseBodyAvailableCidrs) GetIpamScopeId() *string {
	return s.IpamScopeId
}

func (s *GetAvailableVSwitchCidrResponseBodyAvailableCidrs) SetCidrBlock(v string) *GetAvailableVSwitchCidrResponseBodyAvailableCidrs {
	s.CidrBlock = &v
	return s
}

func (s *GetAvailableVSwitchCidrResponseBodyAvailableCidrs) SetIpamScopeId(v string) *GetAvailableVSwitchCidrResponseBodyAvailableCidrs {
	s.IpamScopeId = &v
	return s
}

func (s *GetAvailableVSwitchCidrResponseBodyAvailableCidrs) Validate() error {
	return dara.Validate(s)
}
