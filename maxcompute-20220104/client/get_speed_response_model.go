// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSpeedResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSpeedResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSpeedResponse
	GetStatusCode() *int32
	SetBody(v *GetSpeedResponseBody) *GetSpeedResponse
	GetBody() *GetSpeedResponseBody
}

type GetSpeedResponse struct {
	Headers    map[string]*string    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSpeedResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSpeedResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSpeedResponse) GoString() string {
	return s.String()
}

func (s *GetSpeedResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSpeedResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSpeedResponse) GetBody() *GetSpeedResponseBody {
	return s.Body
}

func (s *GetSpeedResponse) SetHeaders(v map[string]*string) *GetSpeedResponse {
	s.Headers = v
	return s
}

func (s *GetSpeedResponse) SetStatusCode(v int32) *GetSpeedResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSpeedResponse) SetBody(v *GetSpeedResponseBody) *GetSpeedResponse {
	s.Body = v
	return s
}

func (s *GetSpeedResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
