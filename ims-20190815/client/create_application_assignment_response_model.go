// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateApplicationAssignmentResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateApplicationAssignmentResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateApplicationAssignmentResponse
	GetStatusCode() *int32
	SetBody(v *CreateApplicationAssignmentResponseBody) *CreateApplicationAssignmentResponse
	GetBody() *CreateApplicationAssignmentResponseBody
}

type CreateApplicationAssignmentResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateApplicationAssignmentResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateApplicationAssignmentResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateApplicationAssignmentResponse) GoString() string {
	return s.String()
}

func (s *CreateApplicationAssignmentResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateApplicationAssignmentResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateApplicationAssignmentResponse) GetBody() *CreateApplicationAssignmentResponseBody {
	return s.Body
}

func (s *CreateApplicationAssignmentResponse) SetHeaders(v map[string]*string) *CreateApplicationAssignmentResponse {
	s.Headers = v
	return s
}

func (s *CreateApplicationAssignmentResponse) SetStatusCode(v int32) *CreateApplicationAssignmentResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateApplicationAssignmentResponse) SetBody(v *CreateApplicationAssignmentResponseBody) *CreateApplicationAssignmentResponse {
	s.Body = v
	return s
}

func (s *CreateApplicationAssignmentResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
