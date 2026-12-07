// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOnsConsumerStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDetail(v bool) *OnsConsumerStatusRequest
	GetDetail() *bool
	SetGroupId(v string) *OnsConsumerStatusRequest
	GetGroupId() *string
	SetInstanceId(v string) *OnsConsumerStatusRequest
	GetInstanceId() *string
	SetNeedJstack(v bool) *OnsConsumerStatusRequest
	GetNeedJstack() *bool
}

type OnsConsumerStatusRequest struct {
	// Specifies whether to query detailed information. Valid values:
	//
	// - **true**: Queries detailed information. You can obtain the **ConsumerConnectionInfoList*	- and **DetailInTopicList*	- response parameters.
	//
	// - **false**: Does not query detailed information. The **ConsumerConnectionInfoList*	- and **DetailInTopicList*	- response parameters are empty. This is the default value.
	//
	// example:
	//
	// true
	Detail *bool `json:"Detail,omitempty" xml:"Detail,omitempty"`
	// The ID of the consumer group to query.
	//
	// This parameter is required.
	//
	// example:
	//
	// GID_test_group_id
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The instance ID corresponding to the group ID to query.
	//
	// example:
	//
	// MQ_INST_111111111111_DOxxxxxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// Specifies whether to print Jstack information. Valid values:
	//
	// - **true**: Prints Jstack information. You can obtain the stack information from the **Jstack*	- response parameter.
	//
	//  > To print Jstack information, make sure that the **Detail*	- request parameter is set to **true**.
	//
	// - **false**: Does not print Jstack information. The **Jstack*	- response parameter is empty. This is the default value.
	//
	// example:
	//
	// true
	NeedJstack *bool `json:"NeedJstack,omitempty" xml:"NeedJstack,omitempty"`
}

func (s OnsConsumerStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s OnsConsumerStatusRequest) GoString() string {
	return s.String()
}

func (s *OnsConsumerStatusRequest) GetDetail() *bool {
	return s.Detail
}

func (s *OnsConsumerStatusRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *OnsConsumerStatusRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *OnsConsumerStatusRequest) GetNeedJstack() *bool {
	return s.NeedJstack
}

func (s *OnsConsumerStatusRequest) SetDetail(v bool) *OnsConsumerStatusRequest {
	s.Detail = &v
	return s
}

func (s *OnsConsumerStatusRequest) SetGroupId(v string) *OnsConsumerStatusRequest {
	s.GroupId = &v
	return s
}

func (s *OnsConsumerStatusRequest) SetInstanceId(v string) *OnsConsumerStatusRequest {
	s.InstanceId = &v
	return s
}

func (s *OnsConsumerStatusRequest) SetNeedJstack(v bool) *OnsConsumerStatusRequest {
	s.NeedJstack = &v
	return s
}

func (s *OnsConsumerStatusRequest) Validate() error {
	return dara.Validate(s)
}
