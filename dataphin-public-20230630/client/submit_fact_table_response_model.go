// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitFactTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitFactTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitFactTableResponse
	GetStatusCode() *int32
	SetBody(v *SubmitFactTableResponseBody) *SubmitFactTableResponse
	GetBody() *SubmitFactTableResponseBody
}

type SubmitFactTableResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitFactTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitFactTableResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitFactTableResponse) GoString() string {
	return s.String()
}

func (s *SubmitFactTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitFactTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitFactTableResponse) GetBody() *SubmitFactTableResponseBody {
	return s.Body
}

func (s *SubmitFactTableResponse) SetHeaders(v map[string]*string) *SubmitFactTableResponse {
	s.Headers = v
	return s
}

func (s *SubmitFactTableResponse) SetStatusCode(v int32) *SubmitFactTableResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitFactTableResponse) SetBody(v *SubmitFactTableResponseBody) *SubmitFactTableResponse {
	s.Body = v
	return s
}

func (s *SubmitFactTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
