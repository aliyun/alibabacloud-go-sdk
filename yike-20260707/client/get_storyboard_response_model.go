// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStoryboardResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetStoryboardResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetStoryboardResponse
	GetStatusCode() *int32
	SetBody(v *GetStoryboardResponseBody) *GetStoryboardResponse
	GetBody() *GetStoryboardResponseBody
}

type GetStoryboardResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetStoryboardResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetStoryboardResponse) String() string {
	return dara.Prettify(s)
}

func (s GetStoryboardResponse) GoString() string {
	return s.String()
}

func (s *GetStoryboardResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetStoryboardResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetStoryboardResponse) GetBody() *GetStoryboardResponseBody {
	return s.Body
}

func (s *GetStoryboardResponse) SetHeaders(v map[string]*string) *GetStoryboardResponse {
	s.Headers = v
	return s
}

func (s *GetStoryboardResponse) SetStatusCode(v int32) *GetStoryboardResponse {
	s.StatusCode = &v
	return s
}

func (s *GetStoryboardResponse) SetBody(v *GetStoryboardResponseBody) *GetStoryboardResponse {
	s.Body = v
	return s
}

func (s *GetStoryboardResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
