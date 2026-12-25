// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetChunkMediaUrlResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetChunkMediaUrlResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetChunkMediaUrlResponse
	GetStatusCode() *int32
	SetBody(v *GetChunkMediaUrlResponseBody) *GetChunkMediaUrlResponse
	GetBody() *GetChunkMediaUrlResponseBody
}

type GetChunkMediaUrlResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetChunkMediaUrlResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetChunkMediaUrlResponse) String() string {
	return dara.Prettify(s)
}

func (s GetChunkMediaUrlResponse) GoString() string {
	return s.String()
}

func (s *GetChunkMediaUrlResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetChunkMediaUrlResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetChunkMediaUrlResponse) GetBody() *GetChunkMediaUrlResponseBody {
	return s.Body
}

func (s *GetChunkMediaUrlResponse) SetHeaders(v map[string]*string) *GetChunkMediaUrlResponse {
	s.Headers = v
	return s
}

func (s *GetChunkMediaUrlResponse) SetStatusCode(v int32) *GetChunkMediaUrlResponse {
	s.StatusCode = &v
	return s
}

func (s *GetChunkMediaUrlResponse) SetBody(v *GetChunkMediaUrlResponseBody) *GetChunkMediaUrlResponse {
	s.Body = v
	return s
}

func (s *GetChunkMediaUrlResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
