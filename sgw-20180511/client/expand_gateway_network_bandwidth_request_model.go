// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExpandGatewayNetworkBandwidthRequest interface {
  dara.Model
  String() string
  GoString() string
  SetGatewayId(v string) *ExpandGatewayNetworkBandwidthRequest
  GetGatewayId() *string 
  SetNewNetworkBandwidth(v int32) *ExpandGatewayNetworkBandwidthRequest
  GetNewNetworkBandwidth() *int32 
  SetSecurityToken(v string) *ExpandGatewayNetworkBandwidthRequest
  GetSecurityToken() *string 
}

type ExpandGatewayNetworkBandwidthRequest struct {
  // The ID of the gateway.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // gw-000eg44nmxbsfwbv****
  GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
  // The new network bandwidth. Unit: Mbit/s. Valid values: a value that is greater than the current bandwidth up to 200.
  // 
  // > - This parameter is required.
  // 
  // > - The peak bandwidth is for reference only and does not indicate a service level agreement (SLA). It specifies the upper limit of the bandwidth.
  // 
  // example:
  // 
  // 10
  NewNetworkBandwidth *int32 `json:"NewNetworkBandwidth,omitempty" xml:"NewNetworkBandwidth,omitempty"`
  SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s ExpandGatewayNetworkBandwidthRequest) String() string {
  return dara.Prettify(s)
}

func (s ExpandGatewayNetworkBandwidthRequest) GoString() string {
  return s.String()
}

func (s *ExpandGatewayNetworkBandwidthRequest) GetGatewayId() *string  {
  return s.GatewayId
}

func (s *ExpandGatewayNetworkBandwidthRequest) GetNewNetworkBandwidth() *int32  {
  return s.NewNetworkBandwidth
}

func (s *ExpandGatewayNetworkBandwidthRequest) GetSecurityToken() *string  {
  return s.SecurityToken
}

func (s *ExpandGatewayNetworkBandwidthRequest) SetGatewayId(v string) *ExpandGatewayNetworkBandwidthRequest {
  s.GatewayId = &v
  return s
}

func (s *ExpandGatewayNetworkBandwidthRequest) SetNewNetworkBandwidth(v int32) *ExpandGatewayNetworkBandwidthRequest {
  s.NewNetworkBandwidth = &v
  return s
}

func (s *ExpandGatewayNetworkBandwidthRequest) SetSecurityToken(v string) *ExpandGatewayNetworkBandwidthRequest {
  s.SecurityToken = &v
  return s
}

func (s *ExpandGatewayNetworkBandwidthRequest) Validate() error {
  return dara.Validate(s)
}

