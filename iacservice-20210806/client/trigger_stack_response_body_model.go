// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTriggerStackResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *TriggerStackResponseBody
	GetRequestId() *string
	SetTriggerId(v string) *TriggerStackResponseBody
	GetTriggerId() *string
}

type TriggerStackResponseBody struct {
	// The unique identifier of the request. You can use this ID to troubleshoot issues.
	//
	// example:
	//
	// 5FE84246-BB17-54BF-9F7A-F496270AC6DA
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The trigger ID of the operation. Save this ID to query the execution result or confirm the corresponding plan.
	//
	// example:
	//
	// event-as151av2iadc5f6c2k0****
	TriggerId *string `json:"triggerId,omitempty" xml:"triggerId,omitempty"`
}

func (s TriggerStackResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TriggerStackResponseBody) GoString() string {
	return s.String()
}

func (s *TriggerStackResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TriggerStackResponseBody) GetTriggerId() *string {
	return s.TriggerId
}

func (s *TriggerStackResponseBody) SetRequestId(v string) *TriggerStackResponseBody {
	s.RequestId = &v
	return s
}

func (s *TriggerStackResponseBody) SetTriggerId(v string) *TriggerStackResponseBody {
	s.TriggerId = &v
	return s
}

func (s *TriggerStackResponseBody) Validate() error {
	return dara.Validate(s)
}
