// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMockSystemEventRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *MockSystemEventRequest
	GetBody() *string
}

type MockSystemEventRequest struct {
	// The system event to simulate, passed as a JSON object string. Specify non-empty strings for `product` (the product code), `name` (the system event name, such as `Instance:StateChange`), and `resourceId` (the associated resource identifier). Provide a non-null `content` (the event details) based on the selected event. `regionId` specifies the ID of the region associated with the event, and `instanceName` specifies the name of the associated instance.
	//
	// example:
	//
	// {"product":"ECS","name":"Instance:StateChange","resourceId":"acs:ecs:cn-hangzhou:1234567890123456:instance/i-bp1a2b3c4d5e6f7g8h9","regionId":"cn-hangzhou","instanceName":"demo-instance","content":{"resourceId":"i-bp1a2b3c4d5e6f7g8h9","instanceName":"demo-instance","state":"Stopped"}}
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s MockSystemEventRequest) String() string {
	return dara.Prettify(s)
}

func (s MockSystemEventRequest) GoString() string {
	return s.String()
}

func (s *MockSystemEventRequest) GetBody() *string {
	return s.Body
}

func (s *MockSystemEventRequest) SetBody(v string) *MockSystemEventRequest {
	s.Body = &v
	return s
}

func (s *MockSystemEventRequest) Validate() error {
	return dara.Validate(s)
}
