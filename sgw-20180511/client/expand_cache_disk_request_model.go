// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExpandCacheDiskRequest interface {
  dara.Model
  String() string
  GoString() string
  SetGatewayId(v string) *ExpandCacheDiskRequest
  GetGatewayId() *string 
  SetLocalFilePath(v string) *ExpandCacheDiskRequest
  GetLocalFilePath() *string 
  SetNewSizeInGB(v int32) *ExpandCacheDiskRequest
  GetNewSizeInGB() *int32 
  SetSecurityToken(v string) *ExpandCacheDiskRequest
  GetSecurityToken() *string 
}

type ExpandCacheDiskRequest struct {
  // The ID of the gateway.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // gw-000eg44nmxbsfwbvq***
  GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
  // The internal device name of the cache disk. You can call the DescribeGatewayCaches operation to query the internal device name of the cache disk.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // /dev/vdb
  LocalFilePath *string `json:"LocalFilePath,omitempty" xml:"LocalFilePath,omitempty"`
  // The capacity of the cache disk after it is scaled out. Unit: GB. The following requirements must be met:
  // 
  // - The capacity of the cache disk after it is scaled out cannot be smaller than the original capacity. You cannot scale in a cache disk.
  // 
  // - The maximum capacity of a cache disk for a Basic gateway is 4 TB. The maximum capacity of a cache disk for a Medium gateway is 8 TB. The maximum capacity of a cache disk for an Enhanced or Performance gateway is 32 TB.
  // 
  // - The minimum capacity of a cache disk for a file gateway is 40 GB. The minimum capacity of a cache disk for an iSCSI gateway is 20 GB.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 101
  NewSizeInGB *int32 `json:"NewSizeInGB,omitempty" xml:"NewSizeInGB,omitempty"`
  SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s ExpandCacheDiskRequest) String() string {
  return dara.Prettify(s)
}

func (s ExpandCacheDiskRequest) GoString() string {
  return s.String()
}

func (s *ExpandCacheDiskRequest) GetGatewayId() *string  {
  return s.GatewayId
}

func (s *ExpandCacheDiskRequest) GetLocalFilePath() *string  {
  return s.LocalFilePath
}

func (s *ExpandCacheDiskRequest) GetNewSizeInGB() *int32  {
  return s.NewSizeInGB
}

func (s *ExpandCacheDiskRequest) GetSecurityToken() *string  {
  return s.SecurityToken
}

func (s *ExpandCacheDiskRequest) SetGatewayId(v string) *ExpandCacheDiskRequest {
  s.GatewayId = &v
  return s
}

func (s *ExpandCacheDiskRequest) SetLocalFilePath(v string) *ExpandCacheDiskRequest {
  s.LocalFilePath = &v
  return s
}

func (s *ExpandCacheDiskRequest) SetNewSizeInGB(v int32) *ExpandCacheDiskRequest {
  s.NewSizeInGB = &v
  return s
}

func (s *ExpandCacheDiskRequest) SetSecurityToken(v string) *ExpandCacheDiskRequest {
  s.SecurityToken = &v
  return s
}

func (s *ExpandCacheDiskRequest) Validate() error {
  return dara.Validate(s)
}

