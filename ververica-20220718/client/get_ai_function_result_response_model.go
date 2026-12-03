// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAiFunctionResultResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAiFunctionResultResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAiFunctionResultResponse
	GetStatusCode() *int32
	SetBody(v *GetAiFunctionResultResponseBody) *GetAiFunctionResultResponse
	GetBody() *GetAiFunctionResultResponseBody
}

type GetAiFunctionResultResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAiFunctionResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAiFunctionResultResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAiFunctionResultResponse) GoString() string {
	return s.String()
}

func (s *GetAiFunctionResultResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAiFunctionResultResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAiFunctionResultResponse) GetBody() *GetAiFunctionResultResponseBody {
	return s.Body
}

func (s *GetAiFunctionResultResponse) SetHeaders(v map[string]*string) *GetAiFunctionResultResponse {
	s.Headers = v
	return s
}

func (s *GetAiFunctionResultResponse) SetStatusCode(v int32) *GetAiFunctionResultResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAiFunctionResultResponse) SetBody(v *GetAiFunctionResultResponseBody) *GetAiFunctionResultResponse {
	s.Body = v
	return s
}

func (s *GetAiFunctionResultResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
