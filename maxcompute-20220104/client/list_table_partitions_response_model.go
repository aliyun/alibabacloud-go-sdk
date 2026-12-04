// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTablePartitionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListTablePartitionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListTablePartitionsResponse
	GetStatusCode() *int32
	SetBody(v *ListTablePartitionsResponseBody) *ListTablePartitionsResponse
	GetBody() *ListTablePartitionsResponseBody
}

type ListTablePartitionsResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListTablePartitionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListTablePartitionsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListTablePartitionsResponse) GoString() string {
	return s.String()
}

func (s *ListTablePartitionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListTablePartitionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListTablePartitionsResponse) GetBody() *ListTablePartitionsResponseBody {
	return s.Body
}

func (s *ListTablePartitionsResponse) SetHeaders(v map[string]*string) *ListTablePartitionsResponse {
	s.Headers = v
	return s
}

func (s *ListTablePartitionsResponse) SetStatusCode(v int32) *ListTablePartitionsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListTablePartitionsResponse) SetBody(v *ListTablePartitionsResponseBody) *ListTablePartitionsResponse {
	s.Body = v
	return s
}

func (s *ListTablePartitionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
