// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetModelAsyncResultResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetModelAsyncResultResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetModelAsyncResultResponse
	GetStatusCode() *int32
	SetBody(v *GetModelAsyncResultResponseBody) *GetModelAsyncResultResponse
	GetBody() *GetModelAsyncResultResponseBody
}

type GetModelAsyncResultResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetModelAsyncResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetModelAsyncResultResponse) String() string {
	return dara.Prettify(s)
}

func (s GetModelAsyncResultResponse) GoString() string {
	return s.String()
}

func (s *GetModelAsyncResultResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetModelAsyncResultResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetModelAsyncResultResponse) GetBody() *GetModelAsyncResultResponseBody {
	return s.Body
}

func (s *GetModelAsyncResultResponse) SetHeaders(v map[string]*string) *GetModelAsyncResultResponse {
	s.Headers = v
	return s
}

func (s *GetModelAsyncResultResponse) SetStatusCode(v int32) *GetModelAsyncResultResponse {
	s.StatusCode = &v
	return s
}

func (s *GetModelAsyncResultResponse) SetBody(v *GetModelAsyncResultResponseBody) *GetModelAsyncResultResponse {
	s.Body = v
	return s
}

func (s *GetModelAsyncResultResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
