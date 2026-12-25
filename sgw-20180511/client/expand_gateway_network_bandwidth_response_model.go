// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExpandGatewayNetworkBandwidthResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *ExpandGatewayNetworkBandwidthResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *ExpandGatewayNetworkBandwidthResponse
  GetStatusCode() *int32 
  SetBody(v *ExpandGatewayNetworkBandwidthResponseBody) *ExpandGatewayNetworkBandwidthResponse
  GetBody() *ExpandGatewayNetworkBandwidthResponseBody 
}

type ExpandGatewayNetworkBandwidthResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *ExpandGatewayNetworkBandwidthResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ExpandGatewayNetworkBandwidthResponse) String() string {
  return dara.Prettify(s)
}

func (s ExpandGatewayNetworkBandwidthResponse) GoString() string {
  return s.String()
}

func (s *ExpandGatewayNetworkBandwidthResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *ExpandGatewayNetworkBandwidthResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *ExpandGatewayNetworkBandwidthResponse) GetBody() *ExpandGatewayNetworkBandwidthResponseBody  {
  return s.Body
}

func (s *ExpandGatewayNetworkBandwidthResponse) SetHeaders(v map[string]*string) *ExpandGatewayNetworkBandwidthResponse {
  s.Headers = v
  return s
}

func (s *ExpandGatewayNetworkBandwidthResponse) SetStatusCode(v int32) *ExpandGatewayNetworkBandwidthResponse {
  s.StatusCode = &v
  return s
}

func (s *ExpandGatewayNetworkBandwidthResponse) SetBody(v *ExpandGatewayNetworkBandwidthResponseBody) *ExpandGatewayNetworkBandwidthResponse {
  s.Body = v
  return s
}

func (s *ExpandGatewayNetworkBandwidthResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}

