// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSparkSessionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSparkSessionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSparkSessionResponse
	GetStatusCode() *int32
	SetBody(v *GetSparkSessionResponseBody) *GetSparkSessionResponse
	GetBody() *GetSparkSessionResponseBody
}

type GetSparkSessionResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSparkSessionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSparkSessionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSparkSessionResponse) GoString() string {
	return s.String()
}

func (s *GetSparkSessionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSparkSessionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSparkSessionResponse) GetBody() *GetSparkSessionResponseBody {
	return s.Body
}

func (s *GetSparkSessionResponse) SetHeaders(v map[string]*string) *GetSparkSessionResponse {
	s.Headers = v
	return s
}

func (s *GetSparkSessionResponse) SetStatusCode(v int32) *GetSparkSessionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSparkSessionResponse) SetBody(v *GetSparkSessionResponseBody) *GetSparkSessionResponse {
	s.Body = v
	return s
}

func (s *GetSparkSessionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
