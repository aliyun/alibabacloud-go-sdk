// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDrSitePairResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateDrSitePairResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateDrSitePairResponse
	GetStatusCode() *int32
	SetBody(v *UpdateDrSitePairResponseBody) *UpdateDrSitePairResponse
	GetBody() *UpdateDrSitePairResponseBody
}

type UpdateDrSitePairResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateDrSitePairResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateDrSitePairResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateDrSitePairResponse) GoString() string {
	return s.String()
}

func (s *UpdateDrSitePairResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateDrSitePairResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateDrSitePairResponse) GetBody() *UpdateDrSitePairResponseBody {
	return s.Body
}

func (s *UpdateDrSitePairResponse) SetHeaders(v map[string]*string) *UpdateDrSitePairResponse {
	s.Headers = v
	return s
}

func (s *UpdateDrSitePairResponse) SetStatusCode(v int32) *UpdateDrSitePairResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateDrSitePairResponse) SetBody(v *UpdateDrSitePairResponseBody) *UpdateDrSitePairResponse {
	s.Body = v
	return s
}

func (s *UpdateDrSitePairResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
