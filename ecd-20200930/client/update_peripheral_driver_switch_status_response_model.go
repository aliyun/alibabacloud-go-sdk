// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePeripheralDriverSwitchStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdatePeripheralDriverSwitchStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdatePeripheralDriverSwitchStatusResponse
	GetStatusCode() *int32
	SetBody(v *UpdatePeripheralDriverSwitchStatusResponseBody) *UpdatePeripheralDriverSwitchStatusResponse
	GetBody() *UpdatePeripheralDriverSwitchStatusResponseBody
}

type UpdatePeripheralDriverSwitchStatusResponse struct {
	Headers    map[string]*string                              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdatePeripheralDriverSwitchStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdatePeripheralDriverSwitchStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdatePeripheralDriverSwitchStatusResponse) GoString() string {
	return s.String()
}

func (s *UpdatePeripheralDriverSwitchStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdatePeripheralDriverSwitchStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdatePeripheralDriverSwitchStatusResponse) GetBody() *UpdatePeripheralDriverSwitchStatusResponseBody {
	return s.Body
}

func (s *UpdatePeripheralDriverSwitchStatusResponse) SetHeaders(v map[string]*string) *UpdatePeripheralDriverSwitchStatusResponse {
	s.Headers = v
	return s
}

func (s *UpdatePeripheralDriverSwitchStatusResponse) SetStatusCode(v int32) *UpdatePeripheralDriverSwitchStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdatePeripheralDriverSwitchStatusResponse) SetBody(v *UpdatePeripheralDriverSwitchStatusResponseBody) *UpdatePeripheralDriverSwitchStatusResponse {
	s.Body = v
	return s
}

func (s *UpdatePeripheralDriverSwitchStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
