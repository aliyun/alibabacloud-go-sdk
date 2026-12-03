// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCommitFailoverResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CommitFailoverResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CommitFailoverResponse
	GetStatusCode() *int32
	SetBody(v *CommitFailoverResponseBody) *CommitFailoverResponse
	GetBody() *CommitFailoverResponseBody
}

type CommitFailoverResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CommitFailoverResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CommitFailoverResponse) String() string {
	return dara.Prettify(s)
}

func (s CommitFailoverResponse) GoString() string {
	return s.String()
}

func (s *CommitFailoverResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CommitFailoverResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CommitFailoverResponse) GetBody() *CommitFailoverResponseBody {
	return s.Body
}

func (s *CommitFailoverResponse) SetHeaders(v map[string]*string) *CommitFailoverResponse {
	s.Headers = v
	return s
}

func (s *CommitFailoverResponse) SetStatusCode(v int32) *CommitFailoverResponse {
	s.StatusCode = &v
	return s
}

func (s *CommitFailoverResponse) SetBody(v *CommitFailoverResponseBody) *CommitFailoverResponse {
	s.Body = v
	return s
}

func (s *CommitFailoverResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
