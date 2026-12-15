// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRevisionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateRevisionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateRevisionsResponse
	GetStatusCode() *int32
	SetBody(v *CreateRevisionsResponseBody) *CreateRevisionsResponse
	GetBody() *CreateRevisionsResponseBody
}

type CreateRevisionsResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateRevisionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateRevisionsResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateRevisionsResponse) GoString() string {
	return s.String()
}

func (s *CreateRevisionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateRevisionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateRevisionsResponse) GetBody() *CreateRevisionsResponseBody {
	return s.Body
}

func (s *CreateRevisionsResponse) SetHeaders(v map[string]*string) *CreateRevisionsResponse {
	s.Headers = v
	return s
}

func (s *CreateRevisionsResponse) SetStatusCode(v int32) *CreateRevisionsResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateRevisionsResponse) SetBody(v *CreateRevisionsResponseBody) *CreateRevisionsResponse {
	s.Body = v
	return s
}

func (s *CreateRevisionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
