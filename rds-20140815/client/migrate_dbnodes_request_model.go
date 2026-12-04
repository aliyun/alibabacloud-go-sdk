// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMigrateDBNodesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *MigrateDBNodesRequest
	GetClientToken() *string
	SetDBInstanceId(v string) *MigrateDBNodesRequest
	GetDBInstanceId() *string
	SetDBNode(v []*MigrateDBNodesRequestDBNode) *MigrateDBNodesRequest
	GetDBNode() []*MigrateDBNodesRequestDBNode
	SetEffectiveTime(v string) *MigrateDBNodesRequest
	GetEffectiveTime() *string
	SetOwnerAccount(v string) *MigrateDBNodesRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *MigrateDBNodesRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *MigrateDBNodesRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *MigrateDBNodesRequest
	GetResourceOwnerId() *int64
	SetSwitchTime(v string) *MigrateDBNodesRequest
	GetSwitchTime() *string
	SetVSwitchId(v string) *MigrateDBNodesRequest
	GetVSwitchId() *string
}

type MigrateDBNodesRequest struct {
	// The client token that is used to ensure the idempotence of the request and prevent duplicate submissions. You can generate the value of this parameter on the client side. The value must be unique across different requests and can contain a maximum of 64 ASCII characters. The value cannot contain non-ASCII characters.
	//
	// example:
	//
	// ETnLKlblzczshOTUbOCz****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Instance ID of the instance. You can call the [DescribeDBInstances](https://help.aliyun.com/document_detail/26232.html) operation to query instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// rm-t4n3a****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The list of cluster nodes.
	DBNode []*MigrateDBNodesRequestDBNode `json:"DBNode,omitempty" xml:"DBNode,omitempty" type:"Repeated"`
	// The time when the migration takes effect. Valid values:
	//
	// 	- **Immediately**: The migration takes effect immediately. This is the default value.
	//
	// 	- **MaintainTime**: The migration takes effect during the maintenance window.
	//
	// 	- **ScheduleTime**: The migration takes effect at a specified time.
	//
	// > If you set this parameter to **ScheduleTime**, you must also specify the SwitchTime parameter.
	//
	// example:
	//
	// MaintainTime
	EffectiveTime        *string `json:"EffectiveTime,omitempty" xml:"EffectiveTime,omitempty"`
	OwnerAccount         *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The time when the modification takes effect. We recommend that you perform the modification during off-peak hours. Specify the time in the <i>yyyy-MM-dd</i>T<i>HH:mm:ss</i>Z format. The time must be in UTC.
	//
	// example:
	//
	// 2022-05-06T09:24:00Z
	SwitchTime *string `json:"SwitchTime,omitempty" xml:"SwitchTime,omitempty"`
	// The ID of the vSwitch.
	//
	// example:
	//
	// vsw-****
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
}

func (s MigrateDBNodesRequest) String() string {
	return dara.Prettify(s)
}

func (s MigrateDBNodesRequest) GoString() string {
	return s.String()
}

func (s *MigrateDBNodesRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *MigrateDBNodesRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *MigrateDBNodesRequest) GetDBNode() []*MigrateDBNodesRequestDBNode {
	return s.DBNode
}

func (s *MigrateDBNodesRequest) GetEffectiveTime() *string {
	return s.EffectiveTime
}

func (s *MigrateDBNodesRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *MigrateDBNodesRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *MigrateDBNodesRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *MigrateDBNodesRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *MigrateDBNodesRequest) GetSwitchTime() *string {
	return s.SwitchTime
}

func (s *MigrateDBNodesRequest) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *MigrateDBNodesRequest) SetClientToken(v string) *MigrateDBNodesRequest {
	s.ClientToken = &v
	return s
}

func (s *MigrateDBNodesRequest) SetDBInstanceId(v string) *MigrateDBNodesRequest {
	s.DBInstanceId = &v
	return s
}

func (s *MigrateDBNodesRequest) SetDBNode(v []*MigrateDBNodesRequestDBNode) *MigrateDBNodesRequest {
	s.DBNode = v
	return s
}

func (s *MigrateDBNodesRequest) SetEffectiveTime(v string) *MigrateDBNodesRequest {
	s.EffectiveTime = &v
	return s
}

func (s *MigrateDBNodesRequest) SetOwnerAccount(v string) *MigrateDBNodesRequest {
	s.OwnerAccount = &v
	return s
}

func (s *MigrateDBNodesRequest) SetOwnerId(v int64) *MigrateDBNodesRequest {
	s.OwnerId = &v
	return s
}

func (s *MigrateDBNodesRequest) SetResourceOwnerAccount(v string) *MigrateDBNodesRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *MigrateDBNodesRequest) SetResourceOwnerId(v int64) *MigrateDBNodesRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *MigrateDBNodesRequest) SetSwitchTime(v string) *MigrateDBNodesRequest {
	s.SwitchTime = &v
	return s
}

func (s *MigrateDBNodesRequest) SetVSwitchId(v string) *MigrateDBNodesRequest {
	s.VSwitchId = &v
	return s
}

func (s *MigrateDBNodesRequest) Validate() error {
	if s.DBNode != nil {
		for _, item := range s.DBNode {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type MigrateDBNodesRequestDBNode struct {
	// The ID of the node.
	//
	// example:
	//
	// rn-6256r4a87xvv7****
	NodeId *string `json:"nodeId,omitempty" xml:"nodeId,omitempty"`
	// The zone ID of the node.
	//
	// example:
	//
	// cn-hangzhou-f
	ZoneId *string `json:"zoneId,omitempty" xml:"zoneId,omitempty"`
}

func (s MigrateDBNodesRequestDBNode) String() string {
	return dara.Prettify(s)
}

func (s MigrateDBNodesRequestDBNode) GoString() string {
	return s.String()
}

func (s *MigrateDBNodesRequestDBNode) GetNodeId() *string {
	return s.NodeId
}

func (s *MigrateDBNodesRequestDBNode) GetZoneId() *string {
	return s.ZoneId
}

func (s *MigrateDBNodesRequestDBNode) SetNodeId(v string) *MigrateDBNodesRequestDBNode {
	s.NodeId = &v
	return s
}

func (s *MigrateDBNodesRequestDBNode) SetZoneId(v string) *MigrateDBNodesRequestDBNode {
	s.ZoneId = &v
	return s
}

func (s *MigrateDBNodesRequestDBNode) Validate() error {
	return dara.Validate(s)
}
