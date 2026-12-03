// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTestObjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetTestObjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetTestObjectResponse
	GetStatusCode() *int32
	SetBody(v *GetTestObjectResponseBody) *GetTestObjectResponse
	GetBody() *GetTestObjectResponseBody
}

type GetTestObjectResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetTestObjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetTestObjectResponse) String() string {
	return dara.Prettify(s)
}

func (s GetTestObjectResponse) GoString() string {
	return s.String()
}

func (s *GetTestObjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetTestObjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetTestObjectResponse) GetBody() *GetTestObjectResponseBody {
	return s.Body
}

func (s *GetTestObjectResponse) SetHeaders(v map[string]*string) *GetTestObjectResponse {
	s.Headers = v
	return s
}

func (s *GetTestObjectResponse) SetStatusCode(v int32) *GetTestObjectResponse {
	s.StatusCode = &v
	return s
}

func (s *GetTestObjectResponse) SetBody(v *GetTestObjectResponseBody) *GetTestObjectResponse {
	s.Body = v
	return s
}

func (s *GetTestObjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
