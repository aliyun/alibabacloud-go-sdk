// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLoopieThreadDataResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetLoopieThreadDataResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetLoopieThreadDataResponse
	GetStatusCode() *int32
	SetBody(v *GetLoopieThreadDataResponseBody) *GetLoopieThreadDataResponse
	GetBody() *GetLoopieThreadDataResponseBody
}

type GetLoopieThreadDataResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetLoopieThreadDataResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetLoopieThreadDataResponse) String() string {
	return dara.Prettify(s)
}

func (s GetLoopieThreadDataResponse) GoString() string {
	return s.String()
}

func (s *GetLoopieThreadDataResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetLoopieThreadDataResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetLoopieThreadDataResponse) GetBody() *GetLoopieThreadDataResponseBody {
	return s.Body
}

func (s *GetLoopieThreadDataResponse) SetHeaders(v map[string]*string) *GetLoopieThreadDataResponse {
	s.Headers = v
	return s
}

func (s *GetLoopieThreadDataResponse) SetStatusCode(v int32) *GetLoopieThreadDataResponse {
	s.StatusCode = &v
	return s
}

func (s *GetLoopieThreadDataResponse) SetBody(v *GetLoopieThreadDataResponseBody) *GetLoopieThreadDataResponse {
	s.Body = v
	return s
}

func (s *GetLoopieThreadDataResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
