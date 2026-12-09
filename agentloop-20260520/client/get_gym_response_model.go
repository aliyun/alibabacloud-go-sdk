// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGymResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetGymResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetGymResponse
	GetStatusCode() *int32
	SetBody(v *GetGymResponseBody) *GetGymResponse
	GetBody() *GetGymResponseBody
}

type GetGymResponse struct {
	Headers    map[string]*string  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetGymResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetGymResponse) String() string {
	return dara.Prettify(s)
}

func (s GetGymResponse) GoString() string {
	return s.String()
}

func (s *GetGymResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetGymResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetGymResponse) GetBody() *GetGymResponseBody {
	return s.Body
}

func (s *GetGymResponse) SetHeaders(v map[string]*string) *GetGymResponse {
	s.Headers = v
	return s
}

func (s *GetGymResponse) SetStatusCode(v int32) *GetGymResponse {
	s.StatusCode = &v
	return s
}

func (s *GetGymResponse) SetBody(v *GetGymResponseBody) *GetGymResponse {
	s.Body = v
	return s
}

func (s *GetGymResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
