// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDrSitePairResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateDrSitePairResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateDrSitePairResponse
	GetStatusCode() *int32
	SetBody(v *CreateDrSitePairResponseBody) *CreateDrSitePairResponse
	GetBody() *CreateDrSitePairResponseBody
}

type CreateDrSitePairResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateDrSitePairResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateDrSitePairResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateDrSitePairResponse) GoString() string {
	return s.String()
}

func (s *CreateDrSitePairResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateDrSitePairResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateDrSitePairResponse) GetBody() *CreateDrSitePairResponseBody {
	return s.Body
}

func (s *CreateDrSitePairResponse) SetHeaders(v map[string]*string) *CreateDrSitePairResponse {
	s.Headers = v
	return s
}

func (s *CreateDrSitePairResponse) SetStatusCode(v int32) *CreateDrSitePairResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateDrSitePairResponse) SetBody(v *CreateDrSitePairResponseBody) *CreateDrSitePairResponse {
	s.Body = v
	return s
}

func (s *CreateDrSitePairResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
