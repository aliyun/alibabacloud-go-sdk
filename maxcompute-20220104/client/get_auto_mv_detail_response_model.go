// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoMvDetailResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAutoMvDetailResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAutoMvDetailResponse
	GetStatusCode() *int32
	SetBody(v *GetAutoMvDetailResponseBody) *GetAutoMvDetailResponse
	GetBody() *GetAutoMvDetailResponseBody
}

type GetAutoMvDetailResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAutoMvDetailResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAutoMvDetailResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvDetailResponse) GoString() string {
	return s.String()
}

func (s *GetAutoMvDetailResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAutoMvDetailResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAutoMvDetailResponse) GetBody() *GetAutoMvDetailResponseBody {
	return s.Body
}

func (s *GetAutoMvDetailResponse) SetHeaders(v map[string]*string) *GetAutoMvDetailResponse {
	s.Headers = v
	return s
}

func (s *GetAutoMvDetailResponse) SetStatusCode(v int32) *GetAutoMvDetailResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAutoMvDetailResponse) SetBody(v *GetAutoMvDetailResponseBody) *GetAutoMvDetailResponse {
	s.Body = v
	return s
}

func (s *GetAutoMvDetailResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
