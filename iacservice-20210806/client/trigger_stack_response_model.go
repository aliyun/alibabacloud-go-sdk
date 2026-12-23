// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTriggerStackResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TriggerStackResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TriggerStackResponse
	GetStatusCode() *int32
	SetBody(v *TriggerStackResponseBody) *TriggerStackResponse
	GetBody() *TriggerStackResponseBody
}

type TriggerStackResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TriggerStackResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TriggerStackResponse) String() string {
	return dara.Prettify(s)
}

func (s TriggerStackResponse) GoString() string {
	return s.String()
}

func (s *TriggerStackResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TriggerStackResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TriggerStackResponse) GetBody() *TriggerStackResponseBody {
	return s.Body
}

func (s *TriggerStackResponse) SetHeaders(v map[string]*string) *TriggerStackResponse {
	s.Headers = v
	return s
}

func (s *TriggerStackResponse) SetStatusCode(v int32) *TriggerStackResponse {
	s.StatusCode = &v
	return s
}

func (s *TriggerStackResponse) SetBody(v *TriggerStackResponseBody) *TriggerStackResponse {
	s.Body = v
	return s
}

func (s *TriggerStackResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
