// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLineageEdgesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetLineageEdgesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetLineageEdgesResponse
	GetStatusCode() *int32
	SetBody(v *GetLineageEdgesResponseBody) *GetLineageEdgesResponse
	GetBody() *GetLineageEdgesResponseBody
}

type GetLineageEdgesResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetLineageEdgesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetLineageEdgesResponse) String() string {
	return dara.Prettify(s)
}

func (s GetLineageEdgesResponse) GoString() string {
	return s.String()
}

func (s *GetLineageEdgesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetLineageEdgesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetLineageEdgesResponse) GetBody() *GetLineageEdgesResponseBody {
	return s.Body
}

func (s *GetLineageEdgesResponse) SetHeaders(v map[string]*string) *GetLineageEdgesResponse {
	s.Headers = v
	return s
}

func (s *GetLineageEdgesResponse) SetStatusCode(v int32) *GetLineageEdgesResponse {
	s.StatusCode = &v
	return s
}

func (s *GetLineageEdgesResponse) SetBody(v *GetLineageEdgesResponseBody) *GetLineageEdgesResponse {
	s.Body = v
	return s
}

func (s *GetLineageEdgesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
