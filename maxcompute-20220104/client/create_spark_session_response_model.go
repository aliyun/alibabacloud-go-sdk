// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSparkSessionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateSparkSessionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateSparkSessionResponse
	GetStatusCode() *int32
	SetBody(v *CreateSparkSessionResponseBody) *CreateSparkSessionResponse
	GetBody() *CreateSparkSessionResponseBody
}

type CreateSparkSessionResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateSparkSessionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateSparkSessionResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateSparkSessionResponse) GoString() string {
	return s.String()
}

func (s *CreateSparkSessionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateSparkSessionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateSparkSessionResponse) GetBody() *CreateSparkSessionResponseBody {
	return s.Body
}

func (s *CreateSparkSessionResponse) SetHeaders(v map[string]*string) *CreateSparkSessionResponse {
	s.Headers = v
	return s
}

func (s *CreateSparkSessionResponse) SetStatusCode(v int32) *CreateSparkSessionResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateSparkSessionResponse) SetBody(v *CreateSparkSessionResponseBody) *CreateSparkSessionResponse {
	s.Body = v
	return s
}

func (s *CreateSparkSessionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
