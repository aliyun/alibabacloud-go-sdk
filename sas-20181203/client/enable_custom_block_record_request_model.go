// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableCustomBlockRecordRequest interface {
  dara.Model
  String() string
  GoString() string
  SetBlockIp(v string) *EnableCustomBlockRecordRequest
  GetBlockIp() *string 
  SetBound(v string) *EnableCustomBlockRecordRequest
  GetBound() *string 
  SetResourceDirectoryAccountId(v int64) *EnableCustomBlockRecordRequest
  GetResourceDirectoryAccountId() *int64 
  SetResourceOwnerId(v int64) *EnableCustomBlockRecordRequest
  GetResourceOwnerId() *int64 
}

type EnableCustomBlockRecordRequest struct {
  // The IP address for preventing brute-force attacks.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 43.248.XX.XX
  BlockIp *string `json:"BlockIp,omitempty" xml:"BlockIp,omitempty"`
  // The direction in which IP addresses are blocked by the server brute-force attacks blocking policy. Valid values:
  // 
  // - **in**: inbound
  // 
  // - **out**: outbound
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // in
  Bound *string `json:"Bound,omitempty" xml:"Bound,omitempty"`
  // The ID of the member accounts in the resource folder (Alibaba Cloud account).
  // 
  // > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
  // 
  // example:
  // 
  // 127608589417****
  ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
  ResourceOwnerId *int64 `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s EnableCustomBlockRecordRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableCustomBlockRecordRequest) GoString() string {
  return s.String()
}

func (s *EnableCustomBlockRecordRequest) GetBlockIp() *string  {
  return s.BlockIp
}

func (s *EnableCustomBlockRecordRequest) GetBound() *string  {
  return s.Bound
}

func (s *EnableCustomBlockRecordRequest) GetResourceDirectoryAccountId() *int64  {
  return s.ResourceDirectoryAccountId
}

func (s *EnableCustomBlockRecordRequest) GetResourceOwnerId() *int64  {
  return s.ResourceOwnerId
}

func (s *EnableCustomBlockRecordRequest) SetBlockIp(v string) *EnableCustomBlockRecordRequest {
  s.BlockIp = &v
  return s
}

func (s *EnableCustomBlockRecordRequest) SetBound(v string) *EnableCustomBlockRecordRequest {
  s.Bound = &v
  return s
}

func (s *EnableCustomBlockRecordRequest) SetResourceDirectoryAccountId(v int64) *EnableCustomBlockRecordRequest {
  s.ResourceDirectoryAccountId = &v
  return s
}

func (s *EnableCustomBlockRecordRequest) SetResourceOwnerId(v int64) *EnableCustomBlockRecordRequest {
  s.ResourceOwnerId = &v
  return s
}

func (s *EnableCustomBlockRecordRequest) Validate() error {
  return dara.Validate(s)
}

