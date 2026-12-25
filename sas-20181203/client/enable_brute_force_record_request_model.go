// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableBruteForceRecordRequest interface {
  dara.Model
  String() string
  GoString() string
  SetBlockIp(v string) *EnableBruteForceRecordRequest
  GetBlockIp() *string 
  SetBound(v string) *EnableBruteForceRecordRequest
  GetBound() *string 
  SetId(v int64) *EnableBruteForceRecordRequest
  GetId() *int64 
  SetPort(v string) *EnableBruteForceRecordRequest
  GetPort() *string 
  SetResourceDirectoryAccountId(v int64) *EnableBruteForceRecordRequest
  GetResourceDirectoryAccountId() *int64 
  SetResourceOwnerId(v int64) *EnableBruteForceRecordRequest
  GetResourceOwnerId() *int64 
  SetUuid(v string) *EnableBruteForceRecordRequest
  GetUuid() *string 
}

type EnableBruteForceRecordRequest struct {
  // The IP address blocked to prevent brute-force attacks.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 61.155.XX.XX
  BlockIp *string `json:"BlockIp,omitempty" xml:"BlockIp,omitempty"`
  // The direction of the IP address blocked by the brute-force attacks blocking policy for the server. Valid values:
  // 
  // - **in**: Inbound.
  // 
  // - **out**: Outbound.
  // 
  // example:
  // 
  // in
  Bound *string `json:"Bound,omitempty" xml:"Bound,omitempty"`
  // The ID of the blocking record for brute-force attacks to be enabled.
  // 
  // > This parameter must be the ID of a system-generated blocking record returned by [DescribeBruteForceRecords](~~DescribeBruteForceRecords~~) and does not apply to custom blocking records returned by [DescribeCustomBlockRecords](~~DescribeCustomBlockRecords~~). For custom blocking records, use the [EnableCustomBlockRecord](~~EnableCustomBlockRecord~~) operation.
  // 
  // example:
  // 
  // 116602XX
  Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
  // The port number.
  // 
  // example:
  // 
  // 22/22
  Port *string `json:"Port,omitempty" xml:"Port,omitempty"`
  ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
  ResourceOwnerId *int64 `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
  // The UUID of the server to which the brute-force attacks prevention rule applies.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 71046acb-8bff-4c3b-9163-24deb007****
  Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s EnableBruteForceRecordRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableBruteForceRecordRequest) GoString() string {
  return s.String()
}

func (s *EnableBruteForceRecordRequest) GetBlockIp() *string  {
  return s.BlockIp
}

func (s *EnableBruteForceRecordRequest) GetBound() *string  {
  return s.Bound
}

func (s *EnableBruteForceRecordRequest) GetId() *int64  {
  return s.Id
}

func (s *EnableBruteForceRecordRequest) GetPort() *string  {
  return s.Port
}

func (s *EnableBruteForceRecordRequest) GetResourceDirectoryAccountId() *int64  {
  return s.ResourceDirectoryAccountId
}

func (s *EnableBruteForceRecordRequest) GetResourceOwnerId() *int64  {
  return s.ResourceOwnerId
}

func (s *EnableBruteForceRecordRequest) GetUuid() *string  {
  return s.Uuid
}

func (s *EnableBruteForceRecordRequest) SetBlockIp(v string) *EnableBruteForceRecordRequest {
  s.BlockIp = &v
  return s
}

func (s *EnableBruteForceRecordRequest) SetBound(v string) *EnableBruteForceRecordRequest {
  s.Bound = &v
  return s
}

func (s *EnableBruteForceRecordRequest) SetId(v int64) *EnableBruteForceRecordRequest {
  s.Id = &v
  return s
}

func (s *EnableBruteForceRecordRequest) SetPort(v string) *EnableBruteForceRecordRequest {
  s.Port = &v
  return s
}

func (s *EnableBruteForceRecordRequest) SetResourceDirectoryAccountId(v int64) *EnableBruteForceRecordRequest {
  s.ResourceDirectoryAccountId = &v
  return s
}

func (s *EnableBruteForceRecordRequest) SetResourceOwnerId(v int64) *EnableBruteForceRecordRequest {
  s.ResourceOwnerId = &v
  return s
}

func (s *EnableBruteForceRecordRequest) SetUuid(v string) *EnableBruteForceRecordRequest {
  s.Uuid = &v
  return s
}

func (s *EnableBruteForceRecordRequest) Validate() error {
  return dara.Validate(s)
}

