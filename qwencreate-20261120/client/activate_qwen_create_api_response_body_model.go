// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iActivateQwenCreateApiResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ActivateQwenCreateApiResponseBody
	GetCode() *string
	SetData(v *ActivateQwenCreateApiResponseBodyData) *ActivateQwenCreateApiResponseBody
	GetData() *ActivateQwenCreateApiResponseBodyData
	SetMessage(v string) *ActivateQwenCreateApiResponseBody
	GetMessage() *string
	SetRequestId(v string) *ActivateQwenCreateApiResponseBody
	GetRequestId() *string
}

type ActivateQwenCreateApiResponseBody struct {
	// The result code of the request. `OK` indicates that the API operation has returned the activation result. Check `data.status` to determine whether the service is activated. If an error occurs, the corresponding error code is returned, such as `BAD_REQUEST`.
	//
	// example:
	//
	// OK
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The activation result for the Alibaba Cloud account to which the caller belongs. This includes the activation status and the reason description if applicable. If a RAM user calls the operation, the result of the parent Alibaba Cloud account is returned.
	Data *ActivateQwenCreateApiResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The text description of `code`. The value is `success` when `code` is `OK`. If the activation fails or the order needs to be verified, check `data.failMessage`.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID of the API call. Provide this value when you troubleshoot call issues or contact technical support.
	//
	// example:
	//
	// demo-request-001
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ActivateQwenCreateApiResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ActivateQwenCreateApiResponseBody) GoString() string {
	return s.String()
}

func (s *ActivateQwenCreateApiResponseBody) GetCode() *string {
	return s.Code
}

func (s *ActivateQwenCreateApiResponseBody) GetData() *ActivateQwenCreateApiResponseBodyData {
	return s.Data
}

func (s *ActivateQwenCreateApiResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ActivateQwenCreateApiResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ActivateQwenCreateApiResponseBody) SetCode(v string) *ActivateQwenCreateApiResponseBody {
	s.Code = &v
	return s
}

func (s *ActivateQwenCreateApiResponseBody) SetData(v *ActivateQwenCreateApiResponseBodyData) *ActivateQwenCreateApiResponseBody {
	s.Data = v
	return s
}

func (s *ActivateQwenCreateApiResponseBody) SetMessage(v string) *ActivateQwenCreateApiResponseBody {
	s.Message = &v
	return s
}

func (s *ActivateQwenCreateApiResponseBody) SetRequestId(v string) *ActivateQwenCreateApiResponseBody {
	s.RequestId = &v
	return s
}

func (s *ActivateQwenCreateApiResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ActivateQwenCreateApiResponseBodyData struct {
	// The reason for the failure or unsubscription when the status is `FAILED`, or the items to be verified when the status is `PENDING_CONFIRMATION`. This field is omitted when the status is `ACTIVE` or `ACTIVATING`.
	//
	// example:
	//
	// The service has been unsubscribed and cannot be reactivated in the current period
	FailMessage *string `json:"failMessage,omitempty" xml:"failMessage,omitempty"`
	// The activation status. Valid values:
	//
	// - `ACTIVATING`: The activation is being processed.
	//
	// - `ACTIVE`: The service is activated.
	//
	// - `FAILED`: The activation failed or the service has been unsubscribed.
	//
	// - `PENDING_CONFIRMATION`: The order placement or activation result is not confirmed. Contact technical support to verify the original order.
	//
	// example:
	//
	// FAILED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ActivateQwenCreateApiResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ActivateQwenCreateApiResponseBodyData) GoString() string {
	return s.String()
}

func (s *ActivateQwenCreateApiResponseBodyData) GetFailMessage() *string {
	return s.FailMessage
}

func (s *ActivateQwenCreateApiResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *ActivateQwenCreateApiResponseBodyData) SetFailMessage(v string) *ActivateQwenCreateApiResponseBodyData {
	s.FailMessage = &v
	return s
}

func (s *ActivateQwenCreateApiResponseBodyData) SetStatus(v string) *ActivateQwenCreateApiResponseBodyData {
	s.Status = &v
	return s
}

func (s *ActivateQwenCreateApiResponseBodyData) Validate() error {
	return dara.Validate(s)
}
