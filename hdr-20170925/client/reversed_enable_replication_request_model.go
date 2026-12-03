// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReversedEnableReplicationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppConsistentPointPolicy(v string) *ReversedEnableReplicationRequest
	GetAppConsistentPointPolicy() *string
	SetCrashConsistentPointPolicy(v string) *ReversedEnableReplicationRequest
	GetCrashConsistentPointPolicy() *string
	SetRecoveryNetwork(v string) *ReversedEnableReplicationRequest
	GetRecoveryNetwork() *string
	SetReplicationComputeResource(v string) *ReversedEnableReplicationRequest
	GetReplicationComputeResource() *string
	SetReplicationDatastore(v string) *ReversedEnableReplicationRequest
	GetReplicationDatastore() *string
	SetReplicationDns(v string) *ReversedEnableReplicationRequest
	GetReplicationDns() *string
	SetReplicationGateway(v string) *ReversedEnableReplicationRequest
	GetReplicationGateway() *string
	SetReplicationInfrastructureId(v string) *ReversedEnableReplicationRequest
	GetReplicationInfrastructureId() *string
	SetReplicationIpAddress(v string) *ReversedEnableReplicationRequest
	GetReplicationIpAddress() *string
	SetReplicationLocation(v string) *ReversedEnableReplicationRequest
	GetReplicationLocation() *string
	SetReplicationNetMask(v string) *ReversedEnableReplicationRequest
	GetReplicationNetMask() *string
	SetReplicationNetwork(v string) *ReversedEnableReplicationRequest
	GetReplicationNetwork() *string
	SetReplicationUseDhcp(v bool) *ReversedEnableReplicationRequest
	GetReplicationUseDhcp() *bool
	SetReplicationUseOriginalInstance(v bool) *ReversedEnableReplicationRequest
	GetReplicationUseOriginalInstance() *bool
	SetSecurityToken(v string) *ReversedEnableReplicationRequest
	GetSecurityToken() *string
	SetServerId(v string) *ReversedEnableReplicationRequest
	GetServerId() *string
	SetShadowInstanceType(v string) *ReversedEnableReplicationRequest
	GetShadowInstanceType() *string
}

type ReversedEnableReplicationRequest struct {
	// -
	//
	// example:
	//
	// -
	AppConsistentPointPolicy *string `json:"AppConsistentPointPolicy,omitempty" xml:"AppConsistentPointPolicy,omitempty"`
	// -
	//
	// example:
	//
	// -
	CrashConsistentPointPolicy *string `json:"CrashConsistentPointPolicy,omitempty" xml:"CrashConsistentPointPolicy,omitempty"`
	// VSwitch ID of the recovery network for reverse replication.
	//
	// example:
	//
	// vsw-bp1xmea0mkjtxqoubk7q8
	RecoveryNetwork *string `json:"RecoveryNetwork,omitempty" xml:"RecoveryNetwork,omitempty"`
	// -
	//
	// example:
	//
	// -
	ReplicationComputeResource *string `json:"ReplicationComputeResource,omitempty" xml:"ReplicationComputeResource,omitempty"`
	// -
	//
	// example:
	//
	// -
	ReplicationDatastore *string `json:"ReplicationDatastore,omitempty" xml:"ReplicationDatastore,omitempty"`
	// -
	//
	// example:
	//
	// -
	ReplicationDns *string `json:"ReplicationDns,omitempty" xml:"ReplicationDns,omitempty"`
	// -
	//
	// example:
	//
	// -
	ReplicationGateway *string `json:"ReplicationGateway,omitempty" xml:"ReplicationGateway,omitempty"`
	// Target site infrastructure ID.
	//
	// example:
	//
	// is-000bzkmmlwgibbduuoff
	ReplicationInfrastructureId *string `json:"ReplicationInfrastructureId,omitempty" xml:"ReplicationInfrastructureId,omitempty"`
	// -
	//
	// example:
	//
	// -
	ReplicationIpAddress *string `json:"ReplicationIpAddress,omitempty" xml:"ReplicationIpAddress,omitempty"`
	// -
	//
	// example:
	//
	// -
	ReplicationLocation *string `json:"ReplicationLocation,omitempty" xml:"ReplicationLocation,omitempty"`
	// -
	//
	// example:
	//
	// -
	ReplicationNetMask *string `json:"ReplicationNetMask,omitempty" xml:"ReplicationNetMask,omitempty"`
	// VSwitch ID of the replication network for reverse replication.
	//
	// example:
	//
	// vsw-bp1ii4x07tey6sisg4blp
	ReplicationNetwork *string `json:"ReplicationNetwork,omitempty" xml:"ReplicationNetwork,omitempty"`
	// -
	//
	// example:
	//
	// -
	ReplicationUseDhcp *bool `json:"ReplicationUseDhcp,omitempty" xml:"ReplicationUseDhcp,omitempty"`
	// Use the source instance for reverse replication.
	//
	// example:
	//
	// false
	ReplicationUseOriginalInstance *bool   `json:"ReplicationUseOriginalInstance,omitempty" xml:"ReplicationUseOriginalInstance,omitempty"`
	SecurityToken                  *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// Protected server ID.
	//
	// example:
	//
	// sr-000cm9ax8sh2381wa7kv
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
	// -
	//
	// example:
	//
	// -
	ShadowInstanceType *string `json:"ShadowInstanceType,omitempty" xml:"ShadowInstanceType,omitempty"`
}

func (s ReversedEnableReplicationRequest) String() string {
	return dara.Prettify(s)
}

func (s ReversedEnableReplicationRequest) GoString() string {
	return s.String()
}

func (s *ReversedEnableReplicationRequest) GetAppConsistentPointPolicy() *string {
	return s.AppConsistentPointPolicy
}

func (s *ReversedEnableReplicationRequest) GetCrashConsistentPointPolicy() *string {
	return s.CrashConsistentPointPolicy
}

func (s *ReversedEnableReplicationRequest) GetRecoveryNetwork() *string {
	return s.RecoveryNetwork
}

func (s *ReversedEnableReplicationRequest) GetReplicationComputeResource() *string {
	return s.ReplicationComputeResource
}

func (s *ReversedEnableReplicationRequest) GetReplicationDatastore() *string {
	return s.ReplicationDatastore
}

func (s *ReversedEnableReplicationRequest) GetReplicationDns() *string {
	return s.ReplicationDns
}

func (s *ReversedEnableReplicationRequest) GetReplicationGateway() *string {
	return s.ReplicationGateway
}

func (s *ReversedEnableReplicationRequest) GetReplicationInfrastructureId() *string {
	return s.ReplicationInfrastructureId
}

func (s *ReversedEnableReplicationRequest) GetReplicationIpAddress() *string {
	return s.ReplicationIpAddress
}

func (s *ReversedEnableReplicationRequest) GetReplicationLocation() *string {
	return s.ReplicationLocation
}

func (s *ReversedEnableReplicationRequest) GetReplicationNetMask() *string {
	return s.ReplicationNetMask
}

func (s *ReversedEnableReplicationRequest) GetReplicationNetwork() *string {
	return s.ReplicationNetwork
}

func (s *ReversedEnableReplicationRequest) GetReplicationUseDhcp() *bool {
	return s.ReplicationUseDhcp
}

func (s *ReversedEnableReplicationRequest) GetReplicationUseOriginalInstance() *bool {
	return s.ReplicationUseOriginalInstance
}

func (s *ReversedEnableReplicationRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *ReversedEnableReplicationRequest) GetServerId() *string {
	return s.ServerId
}

func (s *ReversedEnableReplicationRequest) GetShadowInstanceType() *string {
	return s.ShadowInstanceType
}

func (s *ReversedEnableReplicationRequest) SetAppConsistentPointPolicy(v string) *ReversedEnableReplicationRequest {
	s.AppConsistentPointPolicy = &v
	return s
}

func (s *ReversedEnableReplicationRequest) SetCrashConsistentPointPolicy(v string) *ReversedEnableReplicationRequest {
	s.CrashConsistentPointPolicy = &v
	return s
}

func (s *ReversedEnableReplicationRequest) SetRecoveryNetwork(v string) *ReversedEnableReplicationRequest {
	s.RecoveryNetwork = &v
	return s
}

func (s *ReversedEnableReplicationRequest) SetReplicationComputeResource(v string) *ReversedEnableReplicationRequest {
	s.ReplicationComputeResource = &v
	return s
}

func (s *ReversedEnableReplicationRequest) SetReplicationDatastore(v string) *ReversedEnableReplicationRequest {
	s.ReplicationDatastore = &v
	return s
}

func (s *ReversedEnableReplicationRequest) SetReplicationDns(v string) *ReversedEnableReplicationRequest {
	s.ReplicationDns = &v
	return s
}

func (s *ReversedEnableReplicationRequest) SetReplicationGateway(v string) *ReversedEnableReplicationRequest {
	s.ReplicationGateway = &v
	return s
}

func (s *ReversedEnableReplicationRequest) SetReplicationInfrastructureId(v string) *ReversedEnableReplicationRequest {
	s.ReplicationInfrastructureId = &v
	return s
}

func (s *ReversedEnableReplicationRequest) SetReplicationIpAddress(v string) *ReversedEnableReplicationRequest {
	s.ReplicationIpAddress = &v
	return s
}

func (s *ReversedEnableReplicationRequest) SetReplicationLocation(v string) *ReversedEnableReplicationRequest {
	s.ReplicationLocation = &v
	return s
}

func (s *ReversedEnableReplicationRequest) SetReplicationNetMask(v string) *ReversedEnableReplicationRequest {
	s.ReplicationNetMask = &v
	return s
}

func (s *ReversedEnableReplicationRequest) SetReplicationNetwork(v string) *ReversedEnableReplicationRequest {
	s.ReplicationNetwork = &v
	return s
}

func (s *ReversedEnableReplicationRequest) SetReplicationUseDhcp(v bool) *ReversedEnableReplicationRequest {
	s.ReplicationUseDhcp = &v
	return s
}

func (s *ReversedEnableReplicationRequest) SetReplicationUseOriginalInstance(v bool) *ReversedEnableReplicationRequest {
	s.ReplicationUseOriginalInstance = &v
	return s
}

func (s *ReversedEnableReplicationRequest) SetSecurityToken(v string) *ReversedEnableReplicationRequest {
	s.SecurityToken = &v
	return s
}

func (s *ReversedEnableReplicationRequest) SetServerId(v string) *ReversedEnableReplicationRequest {
	s.ServerId = &v
	return s
}

func (s *ReversedEnableReplicationRequest) SetShadowInstanceType(v string) *ReversedEnableReplicationRequest {
	s.ShadowInstanceType = &v
	return s
}

func (s *ReversedEnableReplicationRequest) Validate() error {
	return dara.Validate(s)
}
