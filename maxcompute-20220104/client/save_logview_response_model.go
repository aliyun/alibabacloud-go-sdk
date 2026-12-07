// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveLogviewResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SaveLogviewResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SaveLogviewResponse
	GetStatusCode() *int32
	SetBody(v *SaveLogviewResponseBody) *SaveLogviewResponse
	GetBody() *SaveLogviewResponseBody
}

type SaveLogviewResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SaveLogviewResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SaveLogviewResponse) String() string {
	return dara.Prettify(s)
}

func (s SaveLogviewResponse) GoString() string {
	return s.String()
}

func (s *SaveLogviewResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SaveLogviewResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SaveLogviewResponse) GetBody() *SaveLogviewResponseBody {
	return s.Body
}

func (s *SaveLogviewResponse) SetHeaders(v map[string]*string) *SaveLogviewResponse {
	s.Headers = v
	return s
}

func (s *SaveLogviewResponse) SetStatusCode(v int32) *SaveLogviewResponse {
	s.StatusCode = &v
	return s
}

func (s *SaveLogviewResponse) SetBody(v *SaveLogviewResponseBody) *SaveLogviewResponse {
	s.Body = v
	return s
}

func (s *SaveLogviewResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
