// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSwitchToPrimaryInstanceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SwitchToPrimaryInstanceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SwitchToPrimaryInstanceResponse
	GetStatusCode() *int32
	SetBody(v *SwitchToPrimaryInstanceResponseBody) *SwitchToPrimaryInstanceResponse
	GetBody() *SwitchToPrimaryInstanceResponseBody
}

type SwitchToPrimaryInstanceResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SwitchToPrimaryInstanceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SwitchToPrimaryInstanceResponse) String() string {
	return dara.Prettify(s)
}

func (s SwitchToPrimaryInstanceResponse) GoString() string {
	return s.String()
}

func (s *SwitchToPrimaryInstanceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SwitchToPrimaryInstanceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SwitchToPrimaryInstanceResponse) GetBody() *SwitchToPrimaryInstanceResponseBody {
	return s.Body
}

func (s *SwitchToPrimaryInstanceResponse) SetHeaders(v map[string]*string) *SwitchToPrimaryInstanceResponse {
	s.Headers = v
	return s
}

func (s *SwitchToPrimaryInstanceResponse) SetStatusCode(v int32) *SwitchToPrimaryInstanceResponse {
	s.StatusCode = &v
	return s
}

func (s *SwitchToPrimaryInstanceResponse) SetBody(v *SwitchToPrimaryInstanceResponseBody) *SwitchToPrimaryInstanceResponse {
	s.Body = v
	return s
}

func (s *SwitchToPrimaryInstanceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
