// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitDimTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitDimTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitDimTableResponse
	GetStatusCode() *int32
	SetBody(v *SubmitDimTableResponseBody) *SubmitDimTableResponse
	GetBody() *SubmitDimTableResponseBody
}

type SubmitDimTableResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitDimTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitDimTableResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitDimTableResponse) GoString() string {
	return s.String()
}

func (s *SubmitDimTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitDimTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitDimTableResponse) GetBody() *SubmitDimTableResponseBody {
	return s.Body
}

func (s *SubmitDimTableResponse) SetHeaders(v map[string]*string) *SubmitDimTableResponse {
	s.Headers = v
	return s
}

func (s *SubmitDimTableResponse) SetStatusCode(v int32) *SubmitDimTableResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitDimTableResponse) SetBody(v *SubmitDimTableResponseBody) *SubmitDimTableResponse {
	s.Body = v
	return s
}

func (s *SubmitDimTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
