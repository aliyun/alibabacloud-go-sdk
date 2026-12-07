// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOnsConsumerResetOffsetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGroupId(v string) *OnsConsumerResetOffsetRequest
	GetGroupId() *string
	SetInstanceId(v string) *OnsConsumerResetOffsetRequest
	GetInstanceId() *string
	SetResetTimestamp(v int64) *OnsConsumerResetOffsetRequest
	GetResetTimestamp() *int64
	SetTopic(v string) *OnsConsumerResetOffsetRequest
	GetTopic() *string
	SetType(v int32) *OnsConsumerResetOffsetRequest
	GetType() *int32
}

type OnsConsumerResetOffsetRequest struct {
	// The ID of the consumer group.
	//
	// This parameter is required.
	//
	// example:
	//
	// GID_test_consumer_id
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The ID of the instance to which the group ID to be queried belongs.
	//
	// example:
	//
	// MQ_INST_111111111111_DOxxxxxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The timestamp to which the consumption offset is reset. This parameter takes effect only when **Type*	- is set to **1**. Unit: milliseconds.
	//
	// example:
	//
	// 1591153871000
	ResetTimestamp *int64 `json:"ResetTimestamp,omitempty" xml:"ResetTimestamp,omitempty"`
	// The topic for which the consumption offset is reset.
	//
	// This parameter is required.
	//
	// example:
	//
	// test-mq-topic
	Topic *string `json:"Topic,omitempty" xml:"Topic,omitempty"`
	// The message clearing type. Valid values:
	//
	// - **0**: clears all messages. When the consumer group consumes messages under this topic, it skips all currently accumulated (unconsumed) messages and starts consuming from the latest message sent after this point.
	//
	//
	//
	//  This clearing method is invalid for messages for which the program returns "reconsumeLater", that is, messages that go through the retry process.
	//
	// - **1**: clears messages to a specified time. Specify a point in time. Only messages sent after this point in time are consumed.
	//
	//
	//
	//  The start and end times in the optional time range are respectively the production time of the earliest and latest messages stored in the topic. You cannot select a point in time beyond the optional time range.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Type *int32 `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s OnsConsumerResetOffsetRequest) String() string {
	return dara.Prettify(s)
}

func (s OnsConsumerResetOffsetRequest) GoString() string {
	return s.String()
}

func (s *OnsConsumerResetOffsetRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *OnsConsumerResetOffsetRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *OnsConsumerResetOffsetRequest) GetResetTimestamp() *int64 {
	return s.ResetTimestamp
}

func (s *OnsConsumerResetOffsetRequest) GetTopic() *string {
	return s.Topic
}

func (s *OnsConsumerResetOffsetRequest) GetType() *int32 {
	return s.Type
}

func (s *OnsConsumerResetOffsetRequest) SetGroupId(v string) *OnsConsumerResetOffsetRequest {
	s.GroupId = &v
	return s
}

func (s *OnsConsumerResetOffsetRequest) SetInstanceId(v string) *OnsConsumerResetOffsetRequest {
	s.InstanceId = &v
	return s
}

func (s *OnsConsumerResetOffsetRequest) SetResetTimestamp(v int64) *OnsConsumerResetOffsetRequest {
	s.ResetTimestamp = &v
	return s
}

func (s *OnsConsumerResetOffsetRequest) SetTopic(v string) *OnsConsumerResetOffsetRequest {
	s.Topic = &v
	return s
}

func (s *OnsConsumerResetOffsetRequest) SetType(v int32) *OnsConsumerResetOffsetRequest {
	s.Type = &v
	return s
}

func (s *OnsConsumerResetOffsetRequest) Validate() error {
	return dara.Validate(s)
}
