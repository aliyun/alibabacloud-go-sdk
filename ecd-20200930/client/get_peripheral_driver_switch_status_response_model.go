// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPeripheralDriverSwitchStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetPeripheralDriverSwitchStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetPeripheralDriverSwitchStatusResponse
	GetStatusCode() *int32
	SetBody(v *GetPeripheralDriverSwitchStatusResponseBody) *GetPeripheralDriverSwitchStatusResponse
	GetBody() *GetPeripheralDriverSwitchStatusResponseBody
}

type GetPeripheralDriverSwitchStatusResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetPeripheralDriverSwitchStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetPeripheralDriverSwitchStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s GetPeripheralDriverSwitchStatusResponse) GoString() string {
	return s.String()
}

func (s *GetPeripheralDriverSwitchStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetPeripheralDriverSwitchStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetPeripheralDriverSwitchStatusResponse) GetBody() *GetPeripheralDriverSwitchStatusResponseBody {
	return s.Body
}

func (s *GetPeripheralDriverSwitchStatusResponse) SetHeaders(v map[string]*string) *GetPeripheralDriverSwitchStatusResponse {
	s.Headers = v
	return s
}

func (s *GetPeripheralDriverSwitchStatusResponse) SetStatusCode(v int32) *GetPeripheralDriverSwitchStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *GetPeripheralDriverSwitchStatusResponse) SetBody(v *GetPeripheralDriverSwitchStatusResponseBody) *GetPeripheralDriverSwitchStatusResponse {
	s.Body = v
	return s
}

func (s *GetPeripheralDriverSwitchStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
