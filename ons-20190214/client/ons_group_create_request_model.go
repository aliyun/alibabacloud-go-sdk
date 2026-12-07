// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOnsGroupCreateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGroupId(v string) *OnsGroupCreateRequest
	GetGroupId() *string
	SetGroupType(v string) *OnsGroupCreateRequest
	GetGroupType() *string
	SetInstanceId(v string) *OnsGroupCreateRequest
	GetInstanceId() *string
	SetRemark(v string) *OnsGroupCreateRequest
	GetRemark() *string
}

type OnsGroupCreateRequest struct {
	// The ID of the consumer group that you want to create. The value must meet the following requirements:
	//
	// - The value must be 2 to 64 characters in length and can contain only letters, digits, hyphens (-), and underscores (_).
	//
	// - If the instance for which you want to create the group has a namespace, the group ID must be unique within the instance. It cannot be the same as an existing group ID or topic name in the instance. Group IDs can be the same across different instances. For example, a group ID in Instance A can be the same as a group ID or a topic name in Instance B.
	//
	// - If the instance for which you want to create the group does not have a namespace, the group ID must be globally unique across all instances and regions. It cannot be the same as any existing group ID or topic name.
	//
	// > 	- The group ID cannot be changed after the group is created.
	//
	// - To check whether an instance has a namespace, go to the **Basic Information*	- section on the **Instance Details*	- page in the ApsaraMQ for RocketMQ console.
	//
	// This parameter is required.
	//
	// example:
	//
	// GID_test_groupId
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The protocol to which the group ID applies. Group IDs for the TCP and HTTP protocols cannot be used interchangeably. Create a separate group ID for each protocol. Valid values:
	//
	// - **tcp**: This is the default value. The created group ID applies only to message sending and receiving over the TCP protocol.
	//
	// - **http**: The created group ID applies only to message sending and receiving over the HTTP protocol.
	//
	// example:
	//
	// tcp
	GroupType *string `json:"GroupType,omitempty" xml:"GroupType,omitempty"`
	// The ID of the instance to which the group belongs.
	//
	// example:
	//
	// MQ_INST_111111111111_DOxxxxxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The remarks on the group.
	//
	// example:
	//
	// test
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
}

func (s OnsGroupCreateRequest) String() string {
	return dara.Prettify(s)
}

func (s OnsGroupCreateRequest) GoString() string {
	return s.String()
}

func (s *OnsGroupCreateRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *OnsGroupCreateRequest) GetGroupType() *string {
	return s.GroupType
}

func (s *OnsGroupCreateRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *OnsGroupCreateRequest) GetRemark() *string {
	return s.Remark
}

func (s *OnsGroupCreateRequest) SetGroupId(v string) *OnsGroupCreateRequest {
	s.GroupId = &v
	return s
}

func (s *OnsGroupCreateRequest) SetGroupType(v string) *OnsGroupCreateRequest {
	s.GroupType = &v
	return s
}

func (s *OnsGroupCreateRequest) SetInstanceId(v string) *OnsGroupCreateRequest {
	s.InstanceId = &v
	return s
}

func (s *OnsGroupCreateRequest) SetRemark(v string) *OnsGroupCreateRequest {
	s.Remark = &v
	return s
}

func (s *OnsGroupCreateRequest) Validate() error {
	return dara.Validate(s)
}
