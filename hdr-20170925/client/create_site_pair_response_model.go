// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSitePairResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateSitePairResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateSitePairResponse
	GetStatusCode() *int32
	SetBody(v *CreateSitePairResponseBody) *CreateSitePairResponse
	GetBody() *CreateSitePairResponseBody
}

type CreateSitePairResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateSitePairResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateSitePairResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateSitePairResponse) GoString() string {
	return s.String()
}

func (s *CreateSitePairResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateSitePairResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateSitePairResponse) GetBody() *CreateSitePairResponseBody {
	return s.Body
}

func (s *CreateSitePairResponse) SetHeaders(v map[string]*string) *CreateSitePairResponse {
	s.Headers = v
	return s
}

func (s *CreateSitePairResponse) SetStatusCode(v int32) *CreateSitePairResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateSitePairResponse) SetBody(v *CreateSitePairResponseBody) *CreateSitePairResponse {
	s.Body = v
	return s
}

func (s *CreateSitePairResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
