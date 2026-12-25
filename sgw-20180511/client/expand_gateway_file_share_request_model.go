// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExpandGatewayFileShareRequest interface {
  dara.Model
  String() string
  GoString() string
  SetGatewayId(v string) *ExpandGatewayFileShareRequest
  GetGatewayId() *string 
  SetIndexId(v string) *ExpandGatewayFileShareRequest
  GetIndexId() *string 
}

type ExpandGatewayFileShareRequest struct {
  // The gateway ID.
  // 
  // example:
  // 
  // gw-000eg44nmxbsfwbv****
  GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
  // The ID of the share. You can call the DescribeGatewayFileShares operation to query the share ID.
  // 
  // example:
  // 
  // SMBpapcn
  IndexId *string `json:"IndexId,omitempty" xml:"IndexId,omitempty"`
}

func (s ExpandGatewayFileShareRequest) String() string {
  return dara.Prettify(s)
}

func (s ExpandGatewayFileShareRequest) GoString() string {
  return s.String()
}

func (s *ExpandGatewayFileShareRequest) GetGatewayId() *string  {
  return s.GatewayId
}

func (s *ExpandGatewayFileShareRequest) GetIndexId() *string  {
  return s.IndexId
}

func (s *ExpandGatewayFileShareRequest) SetGatewayId(v string) *ExpandGatewayFileShareRequest {
  s.GatewayId = &v
  return s
}

func (s *ExpandGatewayFileShareRequest) SetIndexId(v string) *ExpandGatewayFileShareRequest {
  s.IndexId = &v
  return s
}

func (s *ExpandGatewayFileShareRequest) Validate() error {
  return dara.Validate(s)
}

