// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListApplicationAssignmentsForPrincipalResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListApplicationAssignmentsForPrincipalResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListApplicationAssignmentsForPrincipalResponse
	GetStatusCode() *int32
	SetBody(v *ListApplicationAssignmentsForPrincipalResponseBody) *ListApplicationAssignmentsForPrincipalResponse
	GetBody() *ListApplicationAssignmentsForPrincipalResponseBody
}

type ListApplicationAssignmentsForPrincipalResponse struct {
	Headers    map[string]*string                                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListApplicationAssignmentsForPrincipalResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListApplicationAssignmentsForPrincipalResponse) String() string {
	return dara.Prettify(s)
}

func (s ListApplicationAssignmentsForPrincipalResponse) GoString() string {
	return s.String()
}

func (s *ListApplicationAssignmentsForPrincipalResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListApplicationAssignmentsForPrincipalResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListApplicationAssignmentsForPrincipalResponse) GetBody() *ListApplicationAssignmentsForPrincipalResponseBody {
	return s.Body
}

func (s *ListApplicationAssignmentsForPrincipalResponse) SetHeaders(v map[string]*string) *ListApplicationAssignmentsForPrincipalResponse {
	s.Headers = v
	return s
}

func (s *ListApplicationAssignmentsForPrincipalResponse) SetStatusCode(v int32) *ListApplicationAssignmentsForPrincipalResponse {
	s.StatusCode = &v
	return s
}

func (s *ListApplicationAssignmentsForPrincipalResponse) SetBody(v *ListApplicationAssignmentsForPrincipalResponseBody) *ListApplicationAssignmentsForPrincipalResponse {
	s.Body = v
	return s
}

func (s *ListApplicationAssignmentsForPrincipalResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
