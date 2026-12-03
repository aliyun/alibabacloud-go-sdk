// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableReplicationRequest interface {
  dara.Model
  String() string
  GoString() string
  SetCrashConsistentPointPolicy(v string) *EnableReplicationRequest
  GetCrashConsistentPointPolicy() *string 
  SetRecoveryNetwork(v string) *EnableReplicationRequest
  GetRecoveryNetwork() *string 
  SetReplicationNetwork(v string) *EnableReplicationRequest
  GetReplicationNetwork() *string 
  SetReplicationUseEssd(v bool) *EnableReplicationRequest
  GetReplicationUseEssd() *bool 
  SetReplicationUseSsd(v bool) *EnableReplicationRequest
  GetReplicationUseSsd() *bool 
  SetServerId(v string) *EnableReplicationRequest
  GetServerId() *string 
}

type EnableReplicationRequest struct {
  // The recovery point policy.
  CrashConsistentPointPolicy *string `json:"CrashConsistentPointPolicy,omitempty" xml:"CrashConsistentPointPolicy,omitempty"`
  // The ID of the vSwitch for the recovery network.
  // 
  // example:
  // 
  // vsw-bp1g0s2u3b2kbn46kiy53
  RecoveryNetwork *string `json:"RecoveryNetwork,omitempty" xml:"RecoveryNetwork,omitempty"`
  // The ID of the vSwitch for the replication network.
  // 
  // example:
  // 
  // vsw-bp1g0s2u3b2kbn46kiy53
  ReplicationNetwork *string `json:"ReplicationNetwork,omitempty" xml:"ReplicationNetwork,omitempty"`
  // Specifies whether the replica instance uses an ESSD.
  // 
  // example:
  // 
  // false
  ReplicationUseEssd *bool `json:"ReplicationUseEssd,omitempty" xml:"ReplicationUseEssd,omitempty"`
  // Specifies whether the replication instance uses standard SSDs.
  // 
  // example:
  // 
  // false
  ReplicationUseSsd *bool `json:"ReplicationUseSsd,omitempty" xml:"ReplicationUseSsd,omitempty"`
  // The ID of the protected server.
  // 
  // example:
  // 
  // sr-0005qxusucbo6yomzb9x
  ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
}

func (s EnableReplicationRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableReplicationRequest) GoString() string {
  return s.String()
}

func (s *EnableReplicationRequest) GetCrashConsistentPointPolicy() *string  {
  return s.CrashConsistentPointPolicy
}

func (s *EnableReplicationRequest) GetRecoveryNetwork() *string  {
  return s.RecoveryNetwork
}

func (s *EnableReplicationRequest) GetReplicationNetwork() *string  {
  return s.ReplicationNetwork
}

func (s *EnableReplicationRequest) GetReplicationUseEssd() *bool  {
  return s.ReplicationUseEssd
}

func (s *EnableReplicationRequest) GetReplicationUseSsd() *bool  {
  return s.ReplicationUseSsd
}

func (s *EnableReplicationRequest) GetServerId() *string  {
  return s.ServerId
}

func (s *EnableReplicationRequest) SetCrashConsistentPointPolicy(v string) *EnableReplicationRequest {
  s.CrashConsistentPointPolicy = &v
  return s
}

func (s *EnableReplicationRequest) SetRecoveryNetwork(v string) *EnableReplicationRequest {
  s.RecoveryNetwork = &v
  return s
}

func (s *EnableReplicationRequest) SetReplicationNetwork(v string) *EnableReplicationRequest {
  s.ReplicationNetwork = &v
  return s
}

func (s *EnableReplicationRequest) SetReplicationUseEssd(v bool) *EnableReplicationRequest {
  s.ReplicationUseEssd = &v
  return s
}

func (s *EnableReplicationRequest) SetReplicationUseSsd(v bool) *EnableReplicationRequest {
  s.ReplicationUseSsd = &v
  return s
}

func (s *EnableReplicationRequest) SetServerId(v string) *EnableReplicationRequest {
  s.ServerId = &v
  return s
}

func (s *EnableReplicationRequest) Validate() error {
  return dara.Validate(s)
}

