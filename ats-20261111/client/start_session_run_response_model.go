// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartSessionRunResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *StartSessionRunResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *StartSessionRunResponse
	GetStatusCode() *int32
	SetId(v string) *StartSessionRunResponse
	GetId() *string
	SetEvent(v string) *StartSessionRunResponse
	GetEvent() *string
	SetBody(v *StartSessionRunResponseBody) *StartSessionRunResponse
	GetBody() *StartSessionRunResponseBody
}

type StartSessionRunResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Id         *string                      `json:"id,omitempty" xml:"id,omitempty"`
	Event      *string                      `json:"event,omitempty" xml:"event,omitempty"`
	Body       *StartSessionRunResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s StartSessionRunResponse) String() string {
	return dara.Prettify(s)
}

func (s StartSessionRunResponse) GoString() string {
	return s.String()
}

func (s *StartSessionRunResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *StartSessionRunResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *StartSessionRunResponse) GetId() *string {
	return s.Id
}

func (s *StartSessionRunResponse) GetEvent() *string {
	return s.Event
}

func (s *StartSessionRunResponse) GetBody() *StartSessionRunResponseBody {
	return s.Body
}

func (s *StartSessionRunResponse) SetHeaders(v map[string]*string) *StartSessionRunResponse {
	s.Headers = v
	return s
}

func (s *StartSessionRunResponse) SetStatusCode(v int32) *StartSessionRunResponse {
	s.StatusCode = &v
	return s
}

func (s *StartSessionRunResponse) SetId(v string) *StartSessionRunResponse {
	s.Id = &v
	return s
}

func (s *StartSessionRunResponse) SetEvent(v string) *StartSessionRunResponse {
	s.Event = &v
	return s
}

func (s *StartSessionRunResponse) SetBody(v *StartSessionRunResponseBody) *StartSessionRunResponse {
	s.Body = v
	return s
}

func (s *StartSessionRunResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
