// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFindingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetFindingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetFindingResponse
	GetStatusCode() *int32
	SetBody(v *GetFindingResponseBody) *GetFindingResponse
	GetBody() *GetFindingResponseBody
}

type GetFindingResponse struct {
	Headers    map[string]*string      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetFindingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetFindingResponse) String() string {
	return dara.Prettify(s)
}

func (s GetFindingResponse) GoString() string {
	return s.String()
}

func (s *GetFindingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetFindingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetFindingResponse) GetBody() *GetFindingResponseBody {
	return s.Body
}

func (s *GetFindingResponse) SetHeaders(v map[string]*string) *GetFindingResponse {
	s.Headers = v
	return s
}

func (s *GetFindingResponse) SetStatusCode(v int32) *GetFindingResponse {
	s.StatusCode = &v
	return s
}

func (s *GetFindingResponse) SetBody(v *GetFindingResponseBody) *GetFindingResponse {
	s.Body = v
	return s
}

func (s *GetFindingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
