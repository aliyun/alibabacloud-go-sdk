// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateVpcTunnelResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateVpcTunnelResponseBody
	GetRequestId() *string
	SetStatus(v string) *CreateVpcTunnelResponseBody
	GetStatus() *string
	SetTunnelRouteIds(v []*int64) *CreateVpcTunnelResponseBody
	GetTunnelRouteIds() []*int64
	SetVpcTunnelId(v int64) *CreateVpcTunnelResponseBody
	GetVpcTunnelId() *int64
}

type CreateVpcTunnelResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-1234-5678-9012-E1F2G3H4I5J6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The VPC tunnel status.
	//
	// example:
	//
	// init
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The list of tunnel route IDs.
	//
	// example:
	//
	// [1234567891]
	TunnelRouteIds []*int64 `json:"TunnelRouteIds,omitempty" xml:"TunnelRouteIds,omitempty" type:"Repeated"`
	// The VPC tunnel ID.
	//
	// example:
	//
	// 1234567890
	VpcTunnelId *int64 `json:"VpcTunnelId,omitempty" xml:"VpcTunnelId,omitempty"`
}

func (s CreateVpcTunnelResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateVpcTunnelResponseBody) GoString() string {
	return s.String()
}

func (s *CreateVpcTunnelResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateVpcTunnelResponseBody) GetStatus() *string {
	return s.Status
}

func (s *CreateVpcTunnelResponseBody) GetTunnelRouteIds() []*int64 {
	return s.TunnelRouteIds
}

func (s *CreateVpcTunnelResponseBody) GetVpcTunnelId() *int64 {
	return s.VpcTunnelId
}

func (s *CreateVpcTunnelResponseBody) SetRequestId(v string) *CreateVpcTunnelResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateVpcTunnelResponseBody) SetStatus(v string) *CreateVpcTunnelResponseBody {
	s.Status = &v
	return s
}

func (s *CreateVpcTunnelResponseBody) SetTunnelRouteIds(v []*int64) *CreateVpcTunnelResponseBody {
	s.TunnelRouteIds = v
	return s
}

func (s *CreateVpcTunnelResponseBody) SetVpcTunnelId(v int64) *CreateVpcTunnelResponseBody {
	s.VpcTunnelId = &v
	return s
}

func (s *CreateVpcTunnelResponseBody) Validate() error {
	return dara.Validate(s)
}
