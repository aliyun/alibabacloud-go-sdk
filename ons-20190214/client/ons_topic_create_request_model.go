// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOnsTopicCreateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *OnsTopicCreateRequest
	GetInstanceId() *string
	SetMessageType(v int32) *OnsTopicCreateRequest
	GetMessageType() *int32
	SetRemark(v string) *OnsTopicCreateRequest
	GetRemark() *string
	SetTopic(v string) *OnsTopicCreateRequest
	GetTopic() *string
}

type OnsTopicCreateRequest struct {
	// The ID of the instance where the topic resides.
	//
	// example:
	//
	// MQ_INST_188077086902****_BXSuW61e
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The message type. Valid values:
	//
	// - **0**: Normal message
	//
	// - **1**: Partitionally ordered message
	//
	// - **4**: Transactional message
	//
	// - **5**: Scheduled and delayed message
	//
	// For more information, see [Message types](https://help.aliyun.com/document_detail/155952.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	MessageType *int32 `json:"MessageType,omitempty" xml:"MessageType,omitempty"`
	// The description of the topic.
	//
	// example:
	//
	// 测试
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The name of the topic to create. The name must meet the following requirements:
	//
	// - The name must be 3 to 64 characters long. It can contain only letters, digits, hyphens (-), and underscores (_).
	//
	// - The name cannot start with CID or GID. These prefixes are reserved for group IDs.
	//
	// - If the instance has a namespace, the topic name must be unique within the instance. The name cannot match an existing topic name or group ID in the same instance. However, topic names can be reused across different instances. For example, a topic in instance A can have the same name as a topic in instance B.
	//
	// - If the instance does not have a namespace, the topic name must be globally unique across all instances and regions. The name cannot match any existing topic name or group ID.
	//
	// > To check if an instance has a namespace, go to the **Instance Details*	- page in the ApsaraMQ for RocketMQ console. The information is in the **Basic Information*	- section.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	Topic *string `json:"Topic,omitempty" xml:"Topic,omitempty"`
}

func (s OnsTopicCreateRequest) String() string {
	return dara.Prettify(s)
}

func (s OnsTopicCreateRequest) GoString() string {
	return s.String()
}

func (s *OnsTopicCreateRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *OnsTopicCreateRequest) GetMessageType() *int32 {
	return s.MessageType
}

func (s *OnsTopicCreateRequest) GetRemark() *string {
	return s.Remark
}

func (s *OnsTopicCreateRequest) GetTopic() *string {
	return s.Topic
}

func (s *OnsTopicCreateRequest) SetInstanceId(v string) *OnsTopicCreateRequest {
	s.InstanceId = &v
	return s
}

func (s *OnsTopicCreateRequest) SetMessageType(v int32) *OnsTopicCreateRequest {
	s.MessageType = &v
	return s
}

func (s *OnsTopicCreateRequest) SetRemark(v string) *OnsTopicCreateRequest {
	s.Remark = &v
	return s
}

func (s *OnsTopicCreateRequest) SetTopic(v string) *OnsTopicCreateRequest {
	s.Topic = &v
	return s
}

func (s *OnsTopicCreateRequest) Validate() error {
	return dara.Validate(s)
}
