// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFetchGitResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *FetchGitResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *FetchGitResponse
	GetStatusCode() *int32
	SetBody(v *FetchGitResponseBody) *FetchGitResponse
	GetBody() *FetchGitResponseBody
}

type FetchGitResponse struct {
	Headers    map[string]*string    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *FetchGitResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s FetchGitResponse) String() string {
	return dara.Prettify(s)
}

func (s FetchGitResponse) GoString() string {
	return s.String()
}

func (s *FetchGitResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *FetchGitResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *FetchGitResponse) GetBody() *FetchGitResponseBody {
	return s.Body
}

func (s *FetchGitResponse) SetHeaders(v map[string]*string) *FetchGitResponse {
	s.Headers = v
	return s
}

func (s *FetchGitResponse) SetStatusCode(v int32) *FetchGitResponse {
	s.StatusCode = &v
	return s
}

func (s *FetchGitResponse) SetBody(v *FetchGitResponseBody) *FetchGitResponse {
	s.Body = v
	return s
}

func (s *FetchGitResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
