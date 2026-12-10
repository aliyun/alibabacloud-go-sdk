// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteApplicationAssignmentResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteApplicationAssignmentResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteApplicationAssignmentResponse
	GetStatusCode() *int32
	SetBody(v *DeleteApplicationAssignmentResponseBody) *DeleteApplicationAssignmentResponse
	GetBody() *DeleteApplicationAssignmentResponseBody
}

type DeleteApplicationAssignmentResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteApplicationAssignmentResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteApplicationAssignmentResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteApplicationAssignmentResponse) GoString() string {
	return s.String()
}

func (s *DeleteApplicationAssignmentResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteApplicationAssignmentResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteApplicationAssignmentResponse) GetBody() *DeleteApplicationAssignmentResponseBody {
	return s.Body
}

func (s *DeleteApplicationAssignmentResponse) SetHeaders(v map[string]*string) *DeleteApplicationAssignmentResponse {
	s.Headers = v
	return s
}

func (s *DeleteApplicationAssignmentResponse) SetStatusCode(v int32) *DeleteApplicationAssignmentResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteApplicationAssignmentResponse) SetBody(v *DeleteApplicationAssignmentResponseBody) *DeleteApplicationAssignmentResponse {
	s.Body = v
	return s
}

func (s *DeleteApplicationAssignmentResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
