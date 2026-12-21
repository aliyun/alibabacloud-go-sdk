// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEmbodiedOperatorTasksResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListEmbodiedOperatorTasksResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListEmbodiedOperatorTasksResponse
	GetStatusCode() *int32
	SetBody(v *ListEmbodiedOperatorTasksResponseBody) *ListEmbodiedOperatorTasksResponse
	GetBody() *ListEmbodiedOperatorTasksResponseBody
}

type ListEmbodiedOperatorTasksResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListEmbodiedOperatorTasksResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListEmbodiedOperatorTasksResponse) String() string {
	return dara.Prettify(s)
}

func (s ListEmbodiedOperatorTasksResponse) GoString() string {
	return s.String()
}

func (s *ListEmbodiedOperatorTasksResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListEmbodiedOperatorTasksResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListEmbodiedOperatorTasksResponse) GetBody() *ListEmbodiedOperatorTasksResponseBody {
	return s.Body
}

func (s *ListEmbodiedOperatorTasksResponse) SetHeaders(v map[string]*string) *ListEmbodiedOperatorTasksResponse {
	s.Headers = v
	return s
}

func (s *ListEmbodiedOperatorTasksResponse) SetStatusCode(v int32) *ListEmbodiedOperatorTasksResponse {
	s.StatusCode = &v
	return s
}

func (s *ListEmbodiedOperatorTasksResponse) SetBody(v *ListEmbodiedOperatorTasksResponseBody) *ListEmbodiedOperatorTasksResponse {
	s.Body = v
	return s
}

func (s *ListEmbodiedOperatorTasksResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
