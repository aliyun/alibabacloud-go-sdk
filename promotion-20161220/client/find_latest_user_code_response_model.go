// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFindLatestUserCodeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *FindLatestUserCodeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *FindLatestUserCodeResponse
	GetStatusCode() *int32
	SetBody(v *FindLatestUserCodeResponseBody) *FindLatestUserCodeResponse
	GetBody() *FindLatestUserCodeResponseBody
}

type FindLatestUserCodeResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *FindLatestUserCodeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s FindLatestUserCodeResponse) String() string {
	return dara.Prettify(s)
}

func (s FindLatestUserCodeResponse) GoString() string {
	return s.String()
}

func (s *FindLatestUserCodeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *FindLatestUserCodeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *FindLatestUserCodeResponse) GetBody() *FindLatestUserCodeResponseBody {
	return s.Body
}

func (s *FindLatestUserCodeResponse) SetHeaders(v map[string]*string) *FindLatestUserCodeResponse {
	s.Headers = v
	return s
}

func (s *FindLatestUserCodeResponse) SetStatusCode(v int32) *FindLatestUserCodeResponse {
	s.StatusCode = &v
	return s
}

func (s *FindLatestUserCodeResponse) SetBody(v *FindLatestUserCodeResponseBody) *FindLatestUserCodeResponse {
	s.Body = v
	return s
}

func (s *FindLatestUserCodeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
