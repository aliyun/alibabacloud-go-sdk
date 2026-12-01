// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTerminateHybridInstanceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TerminateHybridInstanceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TerminateHybridInstanceResponse
	GetStatusCode() *int32
	SetBody(v *TerminateHybridInstanceResponseBody) *TerminateHybridInstanceResponse
	GetBody() *TerminateHybridInstanceResponseBody
}

type TerminateHybridInstanceResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TerminateHybridInstanceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TerminateHybridInstanceResponse) String() string {
	return dara.Prettify(s)
}

func (s TerminateHybridInstanceResponse) GoString() string {
	return s.String()
}

func (s *TerminateHybridInstanceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TerminateHybridInstanceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TerminateHybridInstanceResponse) GetBody() *TerminateHybridInstanceResponseBody {
	return s.Body
}

func (s *TerminateHybridInstanceResponse) SetHeaders(v map[string]*string) *TerminateHybridInstanceResponse {
	s.Headers = v
	return s
}

func (s *TerminateHybridInstanceResponse) SetStatusCode(v int32) *TerminateHybridInstanceResponse {
	s.StatusCode = &v
	return s
}

func (s *TerminateHybridInstanceResponse) SetBody(v *TerminateHybridInstanceResponseBody) *TerminateHybridInstanceResponse {
	s.Body = v
	return s
}

func (s *TerminateHybridInstanceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
