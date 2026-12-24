// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSddpVersionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSddpVersionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSddpVersionResponse
	GetStatusCode() *int32
	SetBody(v *GetSddpVersionResponseBody) *GetSddpVersionResponse
	GetBody() *GetSddpVersionResponseBody
}

type GetSddpVersionResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSddpVersionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSddpVersionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSddpVersionResponse) GoString() string {
	return s.String()
}

func (s *GetSddpVersionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSddpVersionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSddpVersionResponse) GetBody() *GetSddpVersionResponseBody {
	return s.Body
}

func (s *GetSddpVersionResponse) SetHeaders(v map[string]*string) *GetSddpVersionResponse {
	s.Headers = v
	return s
}

func (s *GetSddpVersionResponse) SetStatusCode(v int32) *GetSddpVersionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSddpVersionResponse) SetBody(v *GetSddpVersionResponseBody) *GetSddpVersionResponse {
	s.Body = v
	return s
}

func (s *GetSddpVersionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
