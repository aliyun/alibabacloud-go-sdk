// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckUserTagsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CheckUserTagsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CheckUserTagsResponse
	GetStatusCode() *int32
	SetBody(v *CheckUserTagsResponseBody) *CheckUserTagsResponse
	GetBody() *CheckUserTagsResponseBody
}

type CheckUserTagsResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CheckUserTagsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CheckUserTagsResponse) String() string {
	return dara.Prettify(s)
}

func (s CheckUserTagsResponse) GoString() string {
	return s.String()
}

func (s *CheckUserTagsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CheckUserTagsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CheckUserTagsResponse) GetBody() *CheckUserTagsResponseBody {
	return s.Body
}

func (s *CheckUserTagsResponse) SetHeaders(v map[string]*string) *CheckUserTagsResponse {
	s.Headers = v
	return s
}

func (s *CheckUserTagsResponse) SetStatusCode(v int32) *CheckUserTagsResponse {
	s.StatusCode = &v
	return s
}

func (s *CheckUserTagsResponse) SetBody(v *CheckUserTagsResponseBody) *CheckUserTagsResponse {
	s.Body = v
	return s
}

func (s *CheckUserTagsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
