// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableGatewayLoggingRequest interface {
  dara.Model
  String() string
  GoString() string
  SetGatewayId(v string) *EnableGatewayLoggingRequest
  GetGatewayId() *string 
  SetSecurityToken(v string) *EnableGatewayLoggingRequest
  GetSecurityToken() *string 
}

type EnableGatewayLoggingRequest struct {
  // The ID of the gateway.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // gw-000eg44nmxbsfwbv***
  GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
  SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s EnableGatewayLoggingRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableGatewayLoggingRequest) GoString() string {
  return s.String()
}

func (s *EnableGatewayLoggingRequest) GetGatewayId() *string  {
  return s.GatewayId
}

func (s *EnableGatewayLoggingRequest) GetSecurityToken() *string  {
  return s.SecurityToken
}

func (s *EnableGatewayLoggingRequest) SetGatewayId(v string) *EnableGatewayLoggingRequest {
  s.GatewayId = &v
  return s
}

func (s *EnableGatewayLoggingRequest) SetSecurityToken(v string) *EnableGatewayLoggingRequest {
  s.SecurityToken = &v
  return s
}

func (s *EnableGatewayLoggingRequest) Validate() error {
  return dara.Validate(s)
}

