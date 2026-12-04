// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLivyServerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetLivyServerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetLivyServerResponse
	GetStatusCode() *int32
	SetBody(v *GetLivyServerResponseBody) *GetLivyServerResponse
	GetBody() *GetLivyServerResponseBody
}

type GetLivyServerResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetLivyServerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetLivyServerResponse) String() string {
	return dara.Prettify(s)
}

func (s GetLivyServerResponse) GoString() string {
	return s.String()
}

func (s *GetLivyServerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetLivyServerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetLivyServerResponse) GetBody() *GetLivyServerResponseBody {
	return s.Body
}

func (s *GetLivyServerResponse) SetHeaders(v map[string]*string) *GetLivyServerResponse {
	s.Headers = v
	return s
}

func (s *GetLivyServerResponse) SetStatusCode(v int32) *GetLivyServerResponse {
	s.StatusCode = &v
	return s
}

func (s *GetLivyServerResponse) SetBody(v *GetLivyServerResponseBody) *GetLivyServerResponse {
	s.Body = v
	return s
}

func (s *GetLivyServerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
