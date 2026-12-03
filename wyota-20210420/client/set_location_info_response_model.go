// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetLocationInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SetLocationInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SetLocationInfoResponse
	GetStatusCode() *int32
	SetBody(v *SetLocationInfoResponseBody) *SetLocationInfoResponse
	GetBody() *SetLocationInfoResponseBody
}

type SetLocationInfoResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SetLocationInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SetLocationInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s SetLocationInfoResponse) GoString() string {
	return s.String()
}

func (s *SetLocationInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SetLocationInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SetLocationInfoResponse) GetBody() *SetLocationInfoResponseBody {
	return s.Body
}

func (s *SetLocationInfoResponse) SetHeaders(v map[string]*string) *SetLocationInfoResponse {
	s.Headers = v
	return s
}

func (s *SetLocationInfoResponse) SetStatusCode(v int32) *SetLocationInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *SetLocationInfoResponse) SetBody(v *SetLocationInfoResponseBody) *SetLocationInfoResponse {
	s.Body = v
	return s
}

func (s *SetLocationInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
