// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMessageTagResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetMessageTagResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetMessageTagResponse
	GetStatusCode() *int32
	SetBody(v *GetMessageTagResponseBody) *GetMessageTagResponse
	GetBody() *GetMessageTagResponseBody
}

type GetMessageTagResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetMessageTagResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetMessageTagResponse) String() string {
	return dara.Prettify(s)
}

func (s GetMessageTagResponse) GoString() string {
	return s.String()
}

func (s *GetMessageTagResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetMessageTagResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetMessageTagResponse) GetBody() *GetMessageTagResponseBody {
	return s.Body
}

func (s *GetMessageTagResponse) SetHeaders(v map[string]*string) *GetMessageTagResponse {
	s.Headers = v
	return s
}

func (s *GetMessageTagResponse) SetStatusCode(v int32) *GetMessageTagResponse {
	s.StatusCode = &v
	return s
}

func (s *GetMessageTagResponse) SetBody(v *GetMessageTagResponseBody) *GetMessageTagResponse {
	s.Body = v
	return s
}

func (s *GetMessageTagResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
