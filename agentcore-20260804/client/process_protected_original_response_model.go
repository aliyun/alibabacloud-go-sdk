// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iProcessProtectedOriginalResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ProcessProtectedOriginalResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ProcessProtectedOriginalResponse
	GetStatusCode() *int32
	SetBody(v *ProcessProtectedOriginalResponseBody) *ProcessProtectedOriginalResponse
	GetBody() *ProcessProtectedOriginalResponseBody
}

type ProcessProtectedOriginalResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ProcessProtectedOriginalResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ProcessProtectedOriginalResponse) String() string {
	return dara.Prettify(s)
}

func (s ProcessProtectedOriginalResponse) GoString() string {
	return s.String()
}

func (s *ProcessProtectedOriginalResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ProcessProtectedOriginalResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ProcessProtectedOriginalResponse) GetBody() *ProcessProtectedOriginalResponseBody {
	return s.Body
}

func (s *ProcessProtectedOriginalResponse) SetHeaders(v map[string]*string) *ProcessProtectedOriginalResponse {
	s.Headers = v
	return s
}

func (s *ProcessProtectedOriginalResponse) SetStatusCode(v int32) *ProcessProtectedOriginalResponse {
	s.StatusCode = &v
	return s
}

func (s *ProcessProtectedOriginalResponse) SetBody(v *ProcessProtectedOriginalResponseBody) *ProcessProtectedOriginalResponse {
	s.Body = v
	return s
}

func (s *ProcessProtectedOriginalResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
