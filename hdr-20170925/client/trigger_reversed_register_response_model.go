// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTriggerReversedRegisterResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TriggerReversedRegisterResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TriggerReversedRegisterResponse
	GetStatusCode() *int32
	SetBody(v *TriggerReversedRegisterResponseBody) *TriggerReversedRegisterResponse
	GetBody() *TriggerReversedRegisterResponseBody
}

type TriggerReversedRegisterResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TriggerReversedRegisterResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TriggerReversedRegisterResponse) String() string {
	return dara.Prettify(s)
}

func (s TriggerReversedRegisterResponse) GoString() string {
	return s.String()
}

func (s *TriggerReversedRegisterResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TriggerReversedRegisterResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TriggerReversedRegisterResponse) GetBody() *TriggerReversedRegisterResponseBody {
	return s.Body
}

func (s *TriggerReversedRegisterResponse) SetHeaders(v map[string]*string) *TriggerReversedRegisterResponse {
	s.Headers = v
	return s
}

func (s *TriggerReversedRegisterResponse) SetStatusCode(v int32) *TriggerReversedRegisterResponse {
	s.StatusCode = &v
	return s
}

func (s *TriggerReversedRegisterResponse) SetBody(v *TriggerReversedRegisterResponseBody) *TriggerReversedRegisterResponse {
	s.Body = v
	return s
}

func (s *TriggerReversedRegisterResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
